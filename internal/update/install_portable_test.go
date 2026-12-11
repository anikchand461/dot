//go:build (windows || linux) && !android

package update

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// releaseFile is what the release holds for this system: the program, or
// on Linux the archive with it in.
func releaseFile(t *testing.T, prog []byte) []byte {
	if !strings.HasSuffix(assetName(), ".tar.gz") {
		return prog
	}
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	dir := strings.TrimSuffix(assetName(), ".tar.gz")
	for _, f := range []struct {
		name string
		data []byte
	}{{dir + "/install.sh", []byte("#!/bin/sh\n")}, {dir + "/dot", prog}} {
		if err := tw.WriteHeader(&tar.Header{Name: f.name, Mode: 0o755, Size: int64(len(f.data)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		tw.Write(f.data)
	}
	tw.Close()
	gz.Close()
	return buf.Bytes()
}

func TestDownloadSwapsTheProgram(t *testing.T) {
	newProg := bytes.Repeat([]byte("new dot "), 300_000) // over the 1 MB sanity check
	file := releaseFile(t, newProg)
	sum := sha256.Sum256(file)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(file) }))
	defer srv.Close()

	dir := t.TempDir()
	exe := filepath.Join(dir, exeName)
	os.WriteFile(exe, []byte("old dot"), 0o755)
	installed.Lock()
	installed.path, installed.relaunch = exe, false
	installed.Unlock()
	t.Cleanup(func() { installed.path = "" })

	// A damaged download changes nothing.
	bad := Release{Version: "9.9.9", Assets: []Asset{{Name: assetName(), URL: srv.URL, Digest: "sha256:" + strings.Repeat("0", 64)}}}
	if err := Download(context.Background(), bad, nil); err == nil {
		t.Fatal("a download with the wrong checksum was installed")
	}
	if b, _ := os.ReadFile(exe); string(b) != "old dot" {
		t.Fatal("the program changed after a failed download")
	}

	rel := Release{Version: "9.9.9", Assets: []Asset{{Name: assetName(), URL: srv.URL, Digest: "sha256:" + hex.EncodeToString(sum[:])}}}
	var got int64
	if err := Download(context.Background(), rel, func(done, total int64) { got = done }); err != nil {
		t.Fatal(err)
	}
	if got != int64(len(file)) {
		t.Errorf("progress ended at %d of %d", got, len(file))
	}
	if b, _ := os.ReadFile(exe); !bytes.Equal(b, newProg) {
		t.Fatal("the new program isn't in place")
	}
	if b, _ := os.ReadFile(filepath.Join(stageDir(exe), "old-"+exeName)); string(b) != "old dot" {
		t.Fatal("the old program wasn't kept aside")
	}
	if v, ok := Staged(); !ok || v != "9.9.9" {
		t.Fatalf("Staged() = %q, %v", v, ok)
	}
	if err := RestartWhenQuit(); err != nil {
		t.Fatal(err)
	}

	// The next start clears the old program away.
	ApplyStaged()
	if _, err := os.Stat(stageDir(exe)); !os.IsNotExist(err) {
		t.Fatal("the old program is still there after the next start")
	}
}

func TestInstallerNames(t *testing.T) {
	for name, want := range map[string]bool{
		"dot.exe": true, "dot (1).exe": true, "dot-arm64.exe": true, "dot-linux-amd64.tar.gz": true,
		"dot-linux-arm64 (2).tar.gz": true, "dot-macos-intel-1.dmg": true,
		"dotty.exe": false, "dot-linux-amd64": false, "notes.dot.exe": false,
	} {
		if installerName.MatchString(name) != want {
			t.Errorf("%q: matched %v", name, !want)
		}
	}
}
