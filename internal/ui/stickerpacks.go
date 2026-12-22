package ui

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
	_ "image/gif"
	_ "image/jpeg"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"dot/internal/document"
	"dot/internal/settings"
)

// Downloadable sticker packs: curated .xopp stickers published as zip files,
// described by a packs.json manifest. Everything happens only when the user
// asks for it — nothing is fetched on its own, so dot! stays offline-first.
// Desktop only: the button is hidden on Android (touchUI).

const (
	// packsURL is the manifest of published packs. It lives in the dot
	// repository itself (sticker-packs/packs.json), so there's no separate
	// server: the sticker pictures are loaded straight from their CDNs.
	packsURL = "https://raw.githubusercontent.com/anikchand461/dot/main/sticker-packs/packs.json"

	maxPackBytes    = 50 << 20 // a whole pack zip
	maxStickerBytes = 20 << 20 // one sticker file inside it
	maxImageBytes   = 4 << 20  // one picture from a CDN
)

var packHTTP = &http.Client{Timeout: 30 * time.Second}

// previewGate keeps at most a few thumbnail downloads going at once, so
// opening the dialog doesn't fire off dozens of requests.
var previewGate = make(chan struct{}, 4)

const previewCount = 6 // sample stickers shown per pack

// packSticker is one picture in a pack, fetched straight from its CDN and
// turned into a sticker (.xopp) when the pack is installed.
type packSticker struct {
	Name string   `json:"name"`
	URL  string   `json:"url"`
	Tags []string `json:"tags,omitempty"`
}

type stickerPack struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Tags        []string      `json:"tags,omitempty"`
	Count       int           `json:"count"`
	Version     int           `json:"version"`
	URL         string        `json:"url"`
	SHA256      string        `json:"sha256"`
	License     string        `json:"license"`
	Stickers    []packSticker `json:"stickers"`
}

type packInstall struct {
	btn     widget.Clickable
	busy    bool
	done    int // pictures downloaded so far, for the progress bar
	total   int
	problem string
}

type packState struct {
	on          bool
	fetching    bool
	fetched     bool
	problem     string
	packs       []stickerPack
	installs    map[string]*packInstall
	installed   map[string]int             // pack id -> installed version
	previews    map[string][]paint.ImageOp // pack id -> first few stickers, as thumbnails
	previewBusy map[string]bool
	close       widget.Clickable
	retry       widget.Clickable
	scroll      widget.List
}

// ---- installed-pack tracking (a small packs.json in the sticker folder) ----

func installedPackVersions() map[string]int {
	out := map[string]int{}
	dir, err := settings.StickerDir()
	if err != nil {
		return out
	}
	data, err := os.ReadFile(filepath.Join(dir, "packs.json"))
	if err == nil {
		_ = json.Unmarshal(data, &out)
	}
	return out
}

func saveInstalledPackVersions(v map[string]int) {
	dir, err := settings.StickerDir()
	if err != nil {
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(filepath.Join(dir, "packs.json"), data, 0o644)
}

// ---- catalogue ----

func (a *App) fetchPacks() {
	u := &a.packUI
	if u.fetching {
		return
	}
	u.fetching, u.problem = true, ""
	a.async(func() func() {
		packs, err := getPackCatalogue()
		return func() {
			u.fetching = false
			if err != nil {
				u.problem = "Couldn't reach the sticker library: " + err.Error()
				return
			}
			u.packs, u.fetched = packs, true
			a.loadPreviews()
		}
	})
}

func getPackCatalogue() ([]stickerPack, error) {
	resp, err := packHTTP.Get(packsURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var m struct {
		Packs []stickerPack `json:"packs"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&m); err != nil {
		return nil, err
	}
	packs := m.Packs[:0]
	for _, p := range m.Packs {
		if p.ID == "" {
			continue
		}
		if len(p.Stickers) > 0 {
			// A pack of direct pictures: every one must be https.
			ok := true
			for _, s := range p.Stickers {
				if !strings.HasPrefix(s.URL, "https://") {
					ok = false
					break
				}
			}
			if !ok {
				continue
			}
		} else if !strings.HasPrefix(p.URL, "https://") {
			continue // a zip pack without a usable address
		}
		packs = append(packs, p)
	}
	return packs, nil
}

// loadPreviews fetches the first few stickers of every pack as sample
// thumbnails, in the background. Each pack loads in its own goroutine, a
// few at a time; the pictures are decoded once into cached image ops.
func (a *App) loadPreviews() {
	u := &a.packUI
	if u.previews == nil {
		u.previews = map[string][]paint.ImageOp{}
	}
	if u.previewBusy == nil {
		u.previewBusy = map[string]bool{}
	}
	for _, p := range u.packs {
		if u.previewBusy[p.ID] {
			continue
		}
		u.previewBusy[p.ID] = true
		p := p
		go func() {
			var ops []paint.ImageOp
			for _, s := range p.Stickers {
				if len(ops) >= previewCount {
					break
				}
				previewGate <- struct{}{}
				data, err := fetchImage(s.URL)
				<-previewGate
				if err != nil {
					continue
				}
				png, err := stickerPNG(data)
				if err != nil {
					continue
				}
				img, _, err := image.Decode(bytes.NewReader(png))
				if err != nil {
					continue
				}
				ops = append(ops, paint.NewImageOp(img))
				a.redraw()
			}
			a.results <- func() { u.previews[p.ID] = ops }
			a.redraw()
		}()
	}
}

// ---- installing ----

func (a *App) installPack(p stickerPack) {
	u := &a.packUI
	if u.installed == nil {
		u.installed = map[string]int{}
	}
	if u.installed[p.ID] >= p.Version {
		return
	}
	st, ok := u.installs[p.ID]
	if !ok {
		st = &packInstall{}
		if u.installs == nil {
			u.installs = map[string]*packInstall{}
		}
		u.installs[p.ID] = st
	}
	if st.busy {
		return
	}
	st.busy, st.problem, st.done = true, "", 0
	st.total = len(p.Stickers)
	if len(p.Stickers) == 0 {
		st.total = 1 // a zip pack: one step
	}
	dir, err := settings.StickerDir()
	if err == nil {
		err = os.MkdirAll(dir, 0o755)
	}
	if err != nil {
		st.busy = false
		st.problem = err.Error()
		return
	}
	go func() {
		// Download in the background, updating the progress bar as each
		// picture lands; a.redraw() asks the UI for a new frame.
		old := scanStickerFiles(dir)
		var problems []string
		n := 0
		for i, s := range p.Stickers {
			tags := packStickerTags(p, s)
			path, key, err := fetchImageSticker(dir, p.Name, s.Name, tags, s.URL)
			if err != nil {
				problems = append(problems, err.Error())
			} else {
				n++
				// An update replaces the old copies: same pack and name or
				// picture, plus legacy pack stickers saved before metadata.
				for j := range old {
					o := &old[j]
					if o.path == "" || o.path == path {
						continue
					}
					sameSticker := o.pack == p.Name && (o.name == s.Name || (o.image != "" && o.image == key))
					legacyImage := o.pack == "" && o.name == "" && o.image != "" && o.image == key
					if sameSticker || legacyImage {
						if os.Remove(o.path) == nil {
							o.path = ""
						}
					}
				}
			}
			st.done = i + 1
			a.redraw()
		}
		if len(p.Stickers) == 0 { // a zip of .xopp files
			if err := downloadPack(p); err != nil {
				problems = append(problems, err.Error())
			} else {
				n++
			}
			st.done = 1
			a.redraw()
		}
		a.results <- func() {
			st.busy = false
			if n == 0 {
				st.problem = strings.Join(problems, "; ")
				return
			}
			u.installed[p.ID] = p.Version
			saveInstalledPackVersions(u.installed)
			a.stickerUI.loaded = false // the panel reloads with the new stickers
			if len(problems) > 0 {
				a.notifyRaw(fmt.Sprintf("Installed %d of %s's stickers (%d couldn't be downloaded)", n, p.Name, len(problems)))
			} else {
				a.notifyRaw(fmt.Sprintf("Installed %s: %d new stickers are in your Stickers panel", p.Name, n))
			}
		}
		a.redraw()
	}()
}

// packStickerTags combines a sticker's own tags with its pack's tags and
// description, so searching finds it by category or friendly name too.
func packStickerTags(p stickerPack, s packSticker) []string {
	raw := make([]string, 0, len(p.Tags)+len(s.Tags)+3)
	raw = append(raw, p.Tags...)
	raw = append(raw, s.Tags...)
	if p.Name != "" {
		raw = append(raw, p.Name)
	}
	if p.Description != "" {
		raw = append(raw, p.Description)
	}
	if s.Name != "" {
		raw = append(raw, s.Name)
	}
	return cleanStickerTags(raw)
}

func cleanStickerTags(tags []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(tags))
	for _, t := range tags {
		t = strings.ToLower(strings.TrimSpace(t))
		if t == "" || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	return out
}

// stickerImageKey identifies a sticker picture by its embedded image data,
// so an updating pack can replace a legacy copy that had no metadata.
func stickerImageKey(inner string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(inner)))
	return hex.EncodeToString(sum[:])
}

type stickerFileMeta struct {
	path  string
	pack  string
	name  string
	image string
}

func scanStickerFiles(dir string) []stickerFileMeta {
	files, _ := filepath.Glob(filepath.Join(dir, "*.xopp"))
	out := make([]stickerFileMeta, 0, len(files))
	for _, f := range files {
		d, err := document.OpenFile(f)
		if err != nil || len(d.Pages) == 0 {
			continue
		}
		m := stickerFileMeta{path: f}
		for _, l := range d.Pages[0].Layers {
			for _, it := range l.Items {
				el, ok := it.(*document.RawElement)
				if !ok {
					continue
				}
				if m.name == "" {
					m.name = el.Attr("inkName")
				}
				if m.pack == "" {
					m.pack = el.Attr("inkPack")
				}
				if m.image == "" && el.Name == "image" && strings.TrimSpace(el.Inner) != "" {
					m.image = stickerImageKey(el.Inner)
				}
			}
		}
		out = append(out, m)
	}
	return out
}

// fetchImageSticker downloads one picture (PNG, JPEG, GIF or SVG), turns it
// into a sticker notebook file in the sticker folder, and returns its path
// and image key.
func fetchImageSticker(dir, pack, name string, tags []string, url string) (string, string, error) {
	data, err := fetchImage(url)
	if err != nil && strings.HasSuffix(url, "-original.svg") {
		// Devicon keeps some icons only as the -plain variant.
		data, err = fetchImage(strings.Replace(url, "-original.svg", "-plain.svg", 1))
	}
	if err != nil {
		return "", "", fmt.Errorf("%s: %v", name, err)
	}
	png, err := stickerPNG(data)
	if err != nil {
		return "", "", fmt.Errorf("%s: %v", name, err)
	}
	path, key, err := writeImageSticker(dir, pack, name, tags, png)
	if err != nil {
		return "", "", fmt.Errorf("%s: %v", name, err)
	}
	return path, key, nil
}

func fetchImage(url string) ([]byte, error) {
	resp, err := packHTTP.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxImageBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxImageBytes {
		return nil, errors.New("picture too big")
	}
	return data, nil
}

// stickerPNG decodes a picture and returns it as PNG bytes. SVGs are
// rasterised (a square that fits the drawing, or 512 px if it has none).
func stickerPNG(data []byte) ([]byte, error) {
	if bytes.HasPrefix(bytes.TrimSpace(data), []byte("<")) || bytes.HasPrefix(bytes.TrimSpace(data), []byte("<?")) {
		icon, err := oksvg.ReadIconStream(bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
		const max = 512.0
		w, h := icon.ViewBox.W, icon.ViewBox.H
		if w <= 0 || h <= 0 {
			w, h = max, max
		}
		k := min(1, max/w, max/h)
		iw, ih := int(w*k+0.5), int(h*k+0.5)
		if iw < 1 || ih < 1 {
			return nil, errors.New("empty picture")
		}
		icon.SetTarget(0, 0, float64(iw), float64(ih))
		rgba := image.NewRGBA(image.Rect(0, 0, iw, ih))
		icon.Draw(rasterx.NewDasher(iw, ih, rasterx.NewScannerGV(iw, ih, rgba, rgba.Bounds())), 1.0)
		var buf bytes.Buffer
		if err := png.Encode(&buf, rgba); err != nil {
			return nil, err
		}
		return buf.Bytes(), nil
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer // Xournal++ embeds PNG
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// writeImageSticker wraps a PNG in a one-page notebook file (a Xournal++
// <image> element, the same thing pasting a picture makes) in the sticker
// folder. The picture is drawn 72 pt tall, whatever its pixel size.
func writeImageSticker(dir, pack, name string, tags []string, png []byte) (string, string, error) {
	const side, pad = 88.0, 8.0
	inner := base64.StdEncoding.EncodeToString(png)
	el := &document.RawElement{Name: "image", Inner: inner}
	el.SetAttr("left", document.FormatNum(pad))
	el.SetAttr("top", document.FormatNum(pad))
	el.SetAttr("right", document.FormatNum(side-pad))
	el.SetAttr("bottom", document.FormatNum(side-pad))
	if name != "" {
		el.SetAttr("inkName", name)
	}
	if pack != "" {
		el.SetAttr("inkPack", pack)
	}
	if cleaned := cleanStickerTags(tags); len(cleaned) > 0 {
		el.SetAttr("inkTags", strings.Join(cleaned, " "))
	}
	page := document.NewPage(side, side, document.StylePlain, document.White)
	page.TopLayer().Items = []document.Item{el}
	f, err := os.CreateTemp(dir, "pack-*.xopp")
	if err != nil {
		return "", "", err
	}
	path := f.Name()
	err = document.Save(f, &document.Document{Pages: []*document.Page{page}})
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(path)
		return "", "", err
	}
	// Sticker names are timestamps (newest first in the panel); give each
	// file a unique, ordered name like saveSticker does.
	dst := filepath.Join(dir, fmt.Sprintf("%d.xopp", time.Now().UnixNano()))
	if err := os.Rename(path, dst); err != nil {
		os.Remove(path)
		return "", "", err
	}
	return dst, stickerImageKey(inner), nil
}

// downloadPack fetches a pack zip and copies its .xopp stickers into the
// sticker folder. Only plain .xopp entries are taken: anything else in the
// zip (folders, odd paths, other files) is ignored, and sizes are capped.
func downloadPack(p stickerPack) error {
	dir, err := settings.StickerDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	resp, err := packHTTP.Get(p.URL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxPackBytes+1))
	if err != nil {
		return err
	}
	if len(data) > maxPackBytes {
		return errors.New("the pack is too big to install")
	}
	if p.SHA256 != "" {
		if sum := hex.EncodeToString(sha256.New().Sum(data)); sum != strings.ToLower(p.SHA256) {
			return errors.New("the downloaded pack didn't match its checksum")
		}
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return errors.New("the pack isn't a readable zip file")
	}
	n := 0
	for _, f := range zr.File {
		if f.UncompressedSize64 > maxStickerBytes {
			continue
		}
		name := filepath.Base(f.Name) // flattens folders; rejects "../" tricks
		if !strings.EqualFold(filepath.Ext(name), ".xopp") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			continue
		}
		body, err := io.ReadAll(io.LimitReader(rc, maxStickerBytes+1))
		rc.Close()
		if err != nil || len(body) == 0 || len(body) > maxStickerBytes {
			continue
		}
		// Reject anything that isn't a readable sticker notebook.
		if d, err := document.Load(bytes.NewReader(body)); err != nil || d == nil || len(d.Pages) == 0 {
			continue
		}
		dst := filepath.Join(dir, fmt.Sprintf("%d.xopp", time.Now().UnixNano()+int64(n)))
		if err := os.WriteFile(dst, body, 0o644); err != nil {
			return err
		}
		n++
	}
	if n == 0 {
		return errors.New("the pack had no stickers in it")
	}
	return nil
}

// ---- UI ----

func (a *App) openPackDialog() {
	u := &a.packUI
	if u.installed == nil {
		u.installed = installedPackVersions()
	}
	u.scroll.Axis = layout.Vertical
	u.on = true
	a.fetchPacks()
}

func (a *App) packClicks(gtx C) {
	u := &a.packUI
	if !u.on { // closed (it may still be fading): its buttons do nothing
		return
	}
	if u.close.Clicked(gtx) {
		u.on = false
	}
	if u.retry.Clicked(gtx) {
		a.fetchPacks()
	}
	for _, p := range u.packs {
		if st, ok := u.installs[p.ID]; ok && st.btn.Clicked(gtx) {
			a.installPack(p)
		}
	}
}

func (a *App) packDialog(gtx C) {
	a.packClicks(gtx)
	a.pop(gtx, &a.packUI, popOpen(&a.packUI.on), popDialog(gtx), a.packBody)
}

func (a *App) packBody(gtx C) {
	u := &a.packUI
	paint.FillShape(gtx.Ops, color.NRGBA{0, 0, 0, 0x70}, clip.Rect{Max: gtx.Constraints.Max}.Op())
	block(gtx, image.Rectangle{Max: gtx.Constraints.Max}, 0)
	at(gtx, layout.Center, layout.Inset{}, func(gtx C) D {
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X-gtx.Dp(32), gtx.Dp(680))
		gtx.Constraints.Max.Y = gtx.Constraints.Max.Y - gtx.Dp(64)
		gtx.Constraints.Min = image.Point{}
		return card(gtx, func(gtx C) D {
			head := func(gtx C) D {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx C) D {
						l := material.H6(a.th, trText("Sticker packs"))
						l.Color = cText
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx C) D { return a.iconBtn(gtx, &u.close, gClose, false, "Close") }),
				)
			}
			return layout.Inset{Top: 8, Left: 16, Right: 12, Bottom: 14}.Layout(gtx, func(gtx C) D {
				gtx.Constraints.Min = image.Point{}
				return material.List(a.th, &u.scroll).Layout(gtx, 3, func(gtx C, i int) D {
					switch i {
					case 0:
						return head(gtx)
					case 1:
						return layout.Inset{Top: 4, Bottom: 10}.Layout(gtx, func(gtx C) D {
							return a.text(gtx, "Free packs of stickers to add to your library. You need an internet connection just for this.", cMuted, 12)
						})
					}
					return a.packList(gtx)
				})
			})
		})
	})
}

func (a *App) packList(gtx C) D {
	u := &a.packUI
	switch {
	case u.fetching && !u.fetched:
		return layout.Inset{Top: 8, Bottom: 8}.Layout(gtx, func(gtx C) D {
			return a.text(gtx, "Loading the sticker library…", cMuted, 13)
		})
	case u.problem != "" && !u.fetched:
		return layout.Inset{Top: 4, Bottom: 8}.Layout(gtx, func(gtx C) D {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx C) D { return a.rawText(gtx, u.problem, cDanger, 13) }),
				layout.Rigid(func(gtx C) D { return a.chip(gtx, &u.retry, "Try again", false) }),
			)
		})
	case u.fetched && len(u.packs) == 0:
		return layout.Inset{Top: 8, Bottom: 8}.Layout(gtx, func(gtx C) D {
			return a.text(gtx, "No packs are published yet — check back soon.", cMuted, 13)
		})
	}
	var ch []layout.FlexChild
	for i := range u.packs {
		p := u.packs[i]
		if i > 0 {
			ch = append(ch, layout.Rigid(func(gtx C) D { return layout.Inset{Top: 10}.Layout(gtx, func(gtx C) D { return D{} }) }))
		}
		ch = append(ch, layout.Rigid(func(gtx C) D { return a.packRow(gtx, p) }))
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, ch...)
}

func (a *App) packRow(gtx C, p stickerPack) D {
	u := &a.packUI
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx C) D {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Flexed(1, func(gtx C) D {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx C) D {
							name := p.Name
							if name == "" {
								name = p.ID
							}
							if p.Count > 0 {
								name += fmt.Sprintf("  ·  %d stickers", p.Count)
							}
							return a.rawText(gtx, name, cText, 15)
						}),
						layout.Rigid(func(gtx C) D {
							if p.Description == "" && p.License == "" {
								return D{}
							}
							return layout.Inset{Top: 2}.Layout(gtx, func(gtx C) D {
								s := p.Description
								if p.License != "" {
									if s != "" {
										s += " · "
									}
									s += p.License
								}
								return a.rawText(gtx, s, cMuted, 12)
							})
						}),
						layout.Rigid(func(gtx C) D {
							st, ok := u.installs[p.ID]
							if !ok || st.problem == "" {
								return D{}
							}
							return layout.Inset{Top: 2}.Layout(gtx, func(gtx C) D { return a.rawText(gtx, st.problem, cDanger, 12) })
						}),
					)
				}),
				layout.Rigid(func(gtx C) D {
					if u.installed[p.ID] >= p.Version {
						return layout.Inset{Left: 10}.Layout(gtx, func(gtx C) D { return a.text(gtx, "Installed ✓", cMuted, 13) })
					}
					st, ok := u.installs[p.ID]
					if ok && st.busy {
						return layout.Inset{Left: 10}.Layout(gtx, func(gtx C) D {
							if st.total <= 0 || st.done == 0 {
								return a.text(gtx, "Downloading…", cMuted, 13)
							}
							return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
								layout.Rigid(func(gtx C) D { return a.rawText(gtx, fmt.Sprintf("%d of %d…", st.done, st.total), cMuted, 13) }),
								layout.Rigid(func(gtx C) D {
									w := gtx.Dp(72)
									return layout.Inset{Top: 4}.Layout(gtx, func(gtx C) D {
										r := image.Rectangle{Max: image.Pt(w, gtx.Dp(4))}
										paint.FillShape(gtx.Ops, cBorder, clip.UniformRRect(r, gtx.Dp(2)).Op(gtx.Ops))
										done := r
										done.Max.X = max(gtx.Dp(4), w*st.done/st.total)
										paint.FillShape(gtx.Ops, cAccent, clip.UniformRRect(done, gtx.Dp(2)).Op(gtx.Ops))
										return D{Size: r.Max}
									})
								}),
							)
						})
					}
					if !ok {
						st = &packInstall{}
						if u.installs == nil {
							u.installs = map[string]*packInstall{}
						}
						u.installs[p.ID] = st
					}
					label := "Install"
					if u.installed[p.ID] > 0 && u.installed[p.ID] < p.Version {
						label = "Update"
					}
					return layout.Inset{Left: 10}.Layout(gtx, func(gtx C) D { return a.rawChip(gtx, &st.btn, label, false) })
				}),
			)
		}),
		layout.Rigid(func(gtx C) D { return a.packThumbs(gtx, p) }),
	)
}

// packThumbs draws a strip of sample stickers from the pack, on white
// tiles so dark logos read against the dark dialog. They fade in as the
// background loader decodes them.
func (a *App) packThumbs(gtx C, p stickerPack) D {
	u := &a.packUI
	pv := u.previews[p.ID]
	if !u.previewBusy[p.ID] && pv == nil && !u.fetching {
		return D{} // nothing to show (no previews requested)
	}
	size, gap := gtx.Dp(40), gtx.Dp(6)
	var ch []layout.FlexChild
	for i := 0; i < previewCount; i++ {
		if i > 0 {
			ch = append(ch, layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gap, 0)} }))
		}
		i := i
		ch = append(ch, layout.Rigid(func(gtx C) D { return a.packThumb(gtx, pv, i, size) }))
	}
	return layout.Inset{Top: 8}.Layout(gtx, func(gtx C) D { return layout.Flex{}.Layout(gtx, ch...) })
}

func (a *App) packThumb(gtx C, pv []paint.ImageOp, i, size int) D {
	r := image.Rectangle{Max: image.Pt(size, size)}
	// Tile: white rounded square, muted until its picture lands.
	paint.FillShape(gtx.Ops, cSurface2, clip.UniformRRect(r, gtx.Dp(9)).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, cBorder, clip.UniformRRect(r, gtx.Dp(9)).Op(gtx.Ops))
	if i < len(pv) {
		paint.FillShape(gtx.Ops, color.NRGBA{255, 255, 255, 255}, clip.UniformRRect(r, gtx.Dp(9)).Op(gtx.Ops))
		img := pv[i]
		sz := img.Size()
		if sz.X > 0 && sz.Y > 0 {
			k := float32(size-gtx.Dp(8)) / float32(max(sz.X, sz.Y))
			off := f32.Pt((float32(size)-float32(sz.X)*k)/2, (float32(size)-float32(sz.Y)*k)/2)
			t := op.Affine(f32.AffineId().Offset(off).Scale(f32.Point{}, f32.Pt(k, k))).Push(gtx.Ops)
			img.Filter = paint.FilterLinear
			img.Add(gtx.Ops)
			paint.PaintOp{}.Add(gtx.Ops)
			t.Pop()
		}
	}
	return D{Size: r.Max}
}
