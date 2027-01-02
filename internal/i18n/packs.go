package i18n

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// PackInfo describes an on-demand downloadable language pack.
type PackInfo struct {
	Lang      Language
	SizeLabel string
	DictURL   string
	FontURL   string
}

var packCatalog = map[Language]PackInfo{
	English: {Lang: English, SizeLabel: "Built-in"},
	Spanish: {
		Lang:      Spanish,
		SizeLabel: "~8 KB",
		DictURL:   "https://raw.githubusercontent.com/anikchand461/dot/main/assets/languages/es.json",
	},
	French: {
		Lang:      French,
		SizeLabel: "~8 KB",
		DictURL:   "https://raw.githubusercontent.com/anikchand461/dot/main/assets/languages/fr.json",
	},
	German: {
		Lang:      German,
		SizeLabel: "~8 KB",
		DictURL:   "https://raw.githubusercontent.com/anikchand461/dot/main/assets/languages/de.json",
	},
	Bengali: {
		Lang:      Bengali,
		SizeLabel: "~460 KB",
		DictURL:   "https://raw.githubusercontent.com/anikchand461/dot/main/assets/languages/bn.json",
		FontURL:   "https://raw.githubusercontent.com/google/fonts/main/ofl/notosansbengali/NotoSansBengali%5Bwdth%2Cwght%5D.ttf",
	},
	Hindi: {
		Lang:      Hindi,
		SizeLabel: "~635 KB",
		DictURL:   "https://raw.githubusercontent.com/anikchand461/dot/main/assets/languages/hi.json",
		FontURL:   "https://raw.githubusercontent.com/google/fonts/main/ofl/notosansdevanagari/NotoSansDevanagari%5Bwdth%2Cwght%5D.ttf",
	},
	Chinese: {
		Lang:      Chinese,
		SizeLabel: "~17.8 MB",
		DictURL:   "https://raw.githubusercontent.com/anikchand461/dot/main/assets/languages/zh.json",
		FontURL:   "https://raw.githubusercontent.com/google/fonts/main/ofl/notosanssc/NotoSansSC%5Bwght%5D.ttf",
	},
	Japanese: {
		Lang:      Japanese,
		SizeLabel: "~9.6 MB",
		DictURL:   "https://raw.githubusercontent.com/anikchand461/dot/main/assets/languages/ja.json",
		FontURL:   "https://raw.githubusercontent.com/google/fonts/main/ofl/notosansjp/NotoSansJP%5Bwght%5D.ttf",
	},
	Korean: {
		Lang:      Korean,
		SizeLabel: "~10.4 MB",
		DictURL:   "https://raw.githubusercontent.com/anikchand461/dot/main/assets/languages/ko.json",
		FontURL:   "https://raw.githubusercontent.com/google/fonts/main/ofl/notosanskr/NotoSansKR%5Bwght%5D.ttf",
	},
}

// Pack returns metadata (including approximate download size) for lang.
func Pack(lang Language) PackInfo {
	if p, ok := packCatalog[lang]; ok {
		return p
	}
	return packCatalog[English]
}

var (
	dirMu     sync.RWMutex
	customDir string
)

// SetDir overrides where language packs are stored on disk (useful in tests).
func SetDir(dir string) {
	dirMu.Lock()
	customDir = dir
	dirMu.Unlock()
}

// Dir returns the directory where downloaded language packs are stored.
func Dir() string {
	dirMu.RLock()
	d := customDir
	dirMu.RUnlock()
	if d != "" {
		return d
	}
	cfg, err := os.UserConfigDir()
	if err != nil || cfg == "" {
		return filepath.Join(os.TempDir(), "dot-languages")
	}
	return filepath.Join(cfg, "dot", "languages")
}

func packDir(lang Language) string {
	return filepath.Join(Dir(), string(lang))
}

// Installed reports whether lang can currently be used. English is always
// available; other languages require their downloaded pack on disk.
func Installed(lang Language) bool {
	if lang == English {
		return true
	}
	info, ok := packCatalog[lang]
	if !ok {
		return false
	}
	pdir := packDir(lang)
	if _, err := os.Stat(filepath.Join(pdir, "dict.json")); err != nil {
		return false
	}
	if info.FontURL != "" {
		if _, err := os.Stat(filepath.Join(pdir, "font.ttf")); err != nil {
			return false
		}
	}
	return true
}

// LoadInstalled loads all downloaded language dictionaries from disk and
// returns the paths of any downloaded script fonts.
func LoadInstalled() []string {
	var fonts []string
	for _, lang := range Supported() {
		if lang == English || !Installed(lang) {
			continue
		}
		if err := loadDictFile(lang, filepath.Join(packDir(lang), "dict.json")); err != nil {
			continue
		}
		if info := Pack(lang); info.FontURL != "" {
			fonts = append(fonts, filepath.Join(packDir(lang), "font.ttf"))
		}
	}
	return fonts
}

// InstalledFontPaths returns the font.ttf paths of all currently installed packs.
func InstalledFontPaths() []string {
	var fonts []string
	for _, lang := range Supported() {
		if lang == English || !Installed(lang) {
			continue
		}
		if info := Pack(lang); info.FontURL != "" {
			fonts = append(fonts, filepath.Join(packDir(lang), "font.ttf"))
		}
	}
	return fonts
}

func loadDictFile(lang Language, path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var m map[string]string
	if err := json.Unmarshal(raw, &m); err != nil {
		return err
	}
	dictMu.Lock()
	dictionaries[lang] = m
	dictMu.Unlock()
	return nil
}

// DownloadPack downloads lang's dictionary (and script font, if required) into
// Dir() and loads it into memory so it is ready to use immediately.
func DownloadPack(ctx context.Context, lang Language) error {
	return DownloadPackProgress(ctx, lang, nil)
}

// DownloadPackProgress downloads lang's pack and reports progress in [0, 1].
func DownloadPackProgress(ctx context.Context, lang Language, onProgress func(float32)) error {
	if lang == English {
		return nil
	}
	info, ok := packCatalog[lang]
	if !ok {
		return fmt.Errorf("unknown language %q", lang)
	}
	if err := os.MkdirAll(Dir(), 0o755); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(Dir(), string(lang)+"-tmp-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)

	dictPath := filepath.Join(tmp, "dict.json")
	if err := fetchDict(ctx, lang, info.DictURL, dictPath); err != nil {
		return err
	}
	if onProgress != nil && info.FontURL == "" {
		onProgress(1)
	}
	if info.FontURL != "" {
		if onProgress != nil {
			onProgress(0.05)
		}
		fontPath := filepath.Join(tmp, "font.ttf")
		if err := fetchURLProgress(ctx, info.FontURL, fontPath, func(p float32) {
			if onProgress != nil {
				onProgress(0.05 + 0.95*p)
			}
		}); err != nil {
			return err
		}
	}
	dest := packDir(lang)
	_ = os.RemoveAll(dest)
	if err := os.Rename(tmp, dest); err != nil {
		return err
	}
	return loadDictFile(lang, filepath.Join(dest, "dict.json"))
}

// DeletePack removes a downloaded language pack from disk and unloads it.
// If it was active, the active language resets to English.
func DeletePack(lang Language) error {
	if lang == English {
		return errors.New("English cannot be deleted")
	}
	if err := os.RemoveAll(packDir(lang)); err != nil {
		return err
	}
	dictMu.Lock()
	delete(dictionaries, lang)
	dictMu.Unlock()
	if Current() == lang {
		Set(English)
	}
	return nil
}

func fetchDict(ctx context.Context, lang Language, url, dest string) error {
	if err := fetchURL(ctx, url, dest); err == nil {
		return nil
	}
	// Fallback to local repo assets/languages/<lang>.json when running from source
	// before a new dictionary has been pushed to GitHub.
	for _, rel := range []string{
		filepath.Join("assets", "languages", string(lang)+".json"),
		filepath.Join("..", "..", "assets", "languages", string(lang)+".json"),
	} {
		if data, err := os.ReadFile(rel); err == nil {
			return os.WriteFile(dest, data, 0o644)
		}
	}
	return fmt.Errorf("failed to download %s dictionary", lang)
}

func fetchURL(ctx context.Context, url, dest string) error {
	return fetchURLProgress(ctx, url, dest, nil)
}

func fetchURLProgress(ctx context.Context, url, dest string, onProgress func(float32)) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d for %s", resp.StatusCode, url)
	}
	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	var copyErr error
	if onProgress == nil || resp.ContentLength <= 0 {
		_, copyErr = io.Copy(f, resp.Body)
	} else {
		buf := make([]byte, 32*1024)
		var written int64
		for {
			n, rerr := resp.Body.Read(buf)
			if n > 0 {
				if _, werr := f.Write(buf[:n]); werr != nil {
					copyErr = werr
					break
				}
				written += int64(n)
				p := float32(written) / float32(resp.ContentLength)
				if p > 1 {
					p = 1
				}
				onProgress(p)
			}
			if rerr == io.EOF {
				break
			}
			if rerr != nil {
				copyErr = rerr
				break
			}
		}
	}
	closeErr := f.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}
