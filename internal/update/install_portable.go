//go:build (windows || linux) && !android

package update

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// Installing an update on Windows and Linux, where dot! is one program
// file (dot.exe; ~/.local/bin/dot from install.sh):
//
//  1. Download downloads the release's file for this system and processor
//     and checks it against GitHub's SHA-256 (on Linux, dot is taken out of
//     the .tar.gz) into a hidden folder beside the program, ".dot-update".
//  2. It's swapped in at once: both systems let a running program's file
//     be renamed, so the old one moves into that folder and the new one
//     takes its name. This run carries on as the old version; the next
//     start is the new one. "Restart to update" closes the windows (they
//     save as usual) and starts it.
//  3. The next start deletes the folder, and the old program with it.
//
// The app downloads the file itself, so Windows doesn't mark it as coming
// from the internet and SmartScreen doesn't stop it. It's only done when
// dot! can write to its own folder (not, say, in Program Files or
// /usr/bin); otherwise the button opens the release page.

const stageName = ".dot-update"

var exeName = map[bool]string{true: "dot.exe", false: "dot"}[runtime.GOOS == "windows"]

// installed is the program's path, found before any swap (afterwards the
// running program's own path is the old copy's).
var installed struct {
	sync.Mutex
	path     string
	relaunch bool
}

// program is the running dot!'s file, if it can be replaced.
func program() (string, error) {
	installed.Lock()
	defer installed.Unlock()
	if installed.path != "" {
		return installed.path, nil
	}
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if e, err := filepath.EvalSymlinks(exe); err == nil {
		exe = e
	}
	if strings.Contains(exe, string(filepath.Separator)+"go-build") {
		return "", errors.New("not an installed dot!") // go run
	}
	f, err := os.CreateTemp(filepath.Dir(exe), ".dot-write-test-*")
	if err != nil {
		return "", errors.New("can't write next to dot!")
	}
	f.Close()
	os.Remove(f.Name())
	installed.path = exe
	return exe, nil
}

func stageDir(exe string) string { return filepath.Join(filepath.Dir(exe), stageName) }

// CanInstall reports whether updates can be installed in place.
func CanInstall() bool {
	_, err := program()
	return err == nil
}

// assetName is the release file for this system and processor.
func assetName() string {
	if runtime.GOOS == "windows" {
		if runtime.GOARCH == "arm64" {
			return "dot-arm64.exe"
		}
		return "dot.exe"
	}
	return "dot-linux-" + runtime.GOARCH + ".tar.gz"
}

// Download fetches rel and puts it in place of the running program, which
// carries on as it is until it quits.
func Download(ctx context.Context, rel Release, progress func(done, total int64)) error {
	exe, err := program()
	if err != nil {
		return err
	}
	var a Asset
	for _, x := range rel.Assets {
		if x.Name == assetName() {
			a = x
		}
	}
	if a.URL == "" {
		return errors.New("no download for this computer in " + rel.Version)
	}
	stage := stageDir(exe)
	os.RemoveAll(stage)
	if err := os.MkdirAll(stage, 0o755); err != nil {
		return err
	}
	dl := filepath.Join(stage, "download")
	if err := fetch(ctx, a, dl, progress); err != nil {
		os.RemoveAll(stage)
		return err
	}
	fresh := filepath.Join(stage, "new-"+exeName)
	if strings.HasSuffix(a.Name, ".tar.gz") {
		err = untarOne(dl, strings.TrimSuffix(a.Name, ".tar.gz")+"/dot", fresh)
		os.Remove(dl)
	} else {
		err = os.Rename(dl, fresh)
	}
	if err == nil {
		err = os.Chmod(fresh, 0o755)
	}
	if fi, e := os.Stat(fresh); err == nil && (e != nil || fi.Size() < 1<<20) {
		err = errors.New("the download has no dot! in it")
	}
	if err != nil {
		os.RemoveAll(stage)
		return err
	}
	old := filepath.Join(stage, "old-"+exeName)
	if err := os.Rename(exe, old); err != nil {
		os.RemoveAll(stage)
		return err
	}
	if err := os.Rename(fresh, exe); err != nil {
		os.Rename(old, exe)
		return err
	}
	return os.WriteFile(filepath.Join(stage, "version"), []byte(rel.Version), 0o644)
}

// untarOne copies the file name out of the .tar.gz at src to dst.
func untarOne(src, name, dst string) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return errors.New("the download has no dot! in it")
		}
		if err != nil {
			return err
		}
		if h.Typeflag != tar.TypeReg || strings.TrimPrefix(h.Name, "./") != name {
			continue
		}
		out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o755)
		if err != nil {
			return err
		}
		if _, err := io.Copy(out, io.LimitReader(tr, 512<<20)); err != nil {
			out.Close()
			return err
		}
		return out.Close()
	}
}

// Staged is the version put in place, waiting for dot! to start again.
func Staged() (string, bool) {
	exe, err := program()
	if err != nil {
		return "", false
	}
	v, err := os.ReadFile(filepath.Join(stageDir(exe), "version"))
	if err != nil {
		return "", false
	}
	return strings.TrimSpace(string(v)), true
}

// RestartWhenQuit has Relaunch start the new version once dot! has quit,
// for "Restart to update"; the caller then closes the windows.
func RestartWhenQuit() error {
	if _, ok := Staged(); !ok {
		return errors.New("no update is ready")
	}
	installed.Lock()
	installed.relaunch = true
	installed.Unlock()
	return nil
}

// Relaunch is for when the last window has closed: it starts the new
// version if "Restart to update" asked for it.
func Relaunch() {
	installed.Lock()
	again, exe := installed.relaunch, installed.path
	installed.Unlock()
	if !again || exe == "" {
		return
	}
	cmd := exec.Command(exe)
	detach(cmd)
	if cmd.Start() == nil {
		cmd.Process.Release()
	}
}

// ApplyStaged is for the start of the app: the new version is already in
// place, so this only deletes what the last update left (the old program).
// An unfinished download more than a day old goes too.
func ApplyStaged() bool {
	exe, err := program()
	if err != nil {
		return false
	}
	stage := stageDir(exe)
	fi, err := os.Stat(stage)
	if err != nil {
		return false
	}
	if _, err := os.Stat(filepath.Join(stage, "version")); err == nil || time.Since(fi.ModTime()) > 24*time.Hour {
		os.RemoveAll(stage)
	}
	return false
}

// skipClean is the running program: started from Downloads, it mustn't be
// cleared away with the old downloads.
func skipClean() string {
	exe, _ := program()
	return exe
}

// DownloadSize is how big rel's download for this computer is, or 0.
func DownloadSize(rel Release) int64 {
	for _, a := range rel.Assets {
		if a.Name == assetName() {
			return a.Size
		}
	}
	return 0
}

// NeedsRestart: an update downloaded here is used once dot! restarts.
const NeedsRestart = true

// Install is for systems where the user confirms an install (Android).
func Install() error { return errors.ErrUnsupported }
