<p align="center">
  <img src="docs/public/images/logo.png" alt="dot! logo" width="128" height="128">
</p>

<h1 align="center">dot!</h1>

<p align="center">
  <b>A fast, modern handwriting notebook. Offline, private, and friendly with Xournal++.</b><br>
  Write with a pen, sketch diagrams, annotate PDFs, and keep everything as files you own.
</p>

<p align="center">
  <img alt="macOS" src="https://img.shields.io/badge/macOS-Apple%20Silicon%20%7C%20Intel-8b6cff">
  <img alt="Windows" src="https://img.shields.io/badge/Windows-x64%20%7C%20ARM64-8b6cff">
  <img alt="Linux" src="https://img.shields.io/badge/Linux-x64%20%7C%20ARM64-8b6cff">
  <img alt="Go" src="https://img.shields.io/badge/Go-1.26-00ADD8">
  <img alt="Offline" src="https://img.shields.io/badge/works-100%25%20offline-2ea043">
  <a href="LICENSE"><img alt="License: Apache 2.0" src="https://img.shields.io/badge/license-Apache%202.0-blue"></a>
</p>

<p align="center">
  <a href="https://www.producthunt.com/posts/dot-22d0e82e-f6ef-4a08-a2f2-3d18724cb9c3?embed=true&utm_source=badge-featured&utm_medium=badge&utm_campaign=badge-dot" target="_blank"><img src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1337431&theme=neutral" alt="dot! on Product Hunt" width="250" height="54"></a>
</p>

<p align="center">
  <a href="https://dot-docs-brown.vercel.app/"><b>🌐 Website</b></a> &nbsp;·&nbsp;
  <a href="https://github.com/anikchand461/dot/releases/latest"><b>⬇️ Download</b></a> &nbsp;·&nbsp;
  <a href="#dot-vs-xournal">⚖️ vs Xournal++</a> &nbsp;·&nbsp;
  <a href="https://dev.to/anikchand461/my-notes-app-idles-at-0-cpu-34kc">📝 How it's built (DEV post)</a>
</p>

<p align="center">
  <img src="docs/public/images/editor.png" alt="dot!: rainbow handwriting, the main menu and page setup" width="860">
</p>

---

## Why dot!?

I take my notes in **Xournal++**. It's a great, honest, open-source app: it handles a pen well, annotates PDFs, and its `.xopp` files are open. But day to day it felt dated:

- a toolbar full of small icons and menus, where simple things take several clicks;
- no way to fill a shape, bend an arrow, or type inside a box the way Excalidraw and tldraw allow;
- no cropping a pasted screenshot on the page, and no handwriting fonts built in;
- no home page: you find notes through a file dialog or the recent-files menu.

**dot! keeps what makes Xournal++ good** (offline, pen pressure, PDF annotation, open files) **and rebuilds the experience** around a clean full-screen page, a single floating tool dock, and a Home page that shows all your notebooks.

It reads and writes Xournal++ files, so you can switch back and forth: nothing is locked in.

## Highlights

|  |  |
|---|---|
| ✍️ **Ink that feels like a pen** | Real stylus pressure (macOS, Windows) and **nine pen types**: fountain, ballpoint, brush, calligraphy, fineliner, marker, a speed-sensitive *signature* pen, **rainbow** and **glitter**. Adjustable sensitivity, stabiliser and tapered ends; strokes are smoothed into curves *while* you write. Save **favourite pens** in the toolbar (keys 1–8), pick any colour off the page with the **eyedropper**, and write big in the **zoom window** for neat small handwriting. |
| 🔷 **Diagrams, Excalidraw-style** | 11 shapes, fills, dashed/dotted lines, bendable arrows and text typed *inside* boxes. **Connectors stick to boxes** and follow them; drag a box's **+** to connect it, or ⌘+arrow to grow a flowchart. Label arrows, snap to guides, group, rotate, lock, change opacity, round corners, and switch on a **hand-drawn look**. Draw a rough shape and hold still: it snaps to a clean one. |
| ♾️ **Unlimited canvas & templates** | Any page can become an **unlimited whiteboard** that grows as you draw. Start notebooks from **templates**: colourful papers (legal pad, pinboard, botanical, starry night, blueprint, neon…), Cornell notes, daily and weekly planners, to-do lists, meeting notes, whiteboard. |
| 🔗 **Links & stickers** | Link any shape, text or picture to a website or another page (⌘K). The links stay **clickable in exported PDFs**. Keep anything you draw in a **sticker library** to drop into any notebook. |
| 🪟 **Split view** | Two notebooks side by side in one window (a PDF on one side, your notes on the other), with a draggable divider. |
| 📤 **Export your way** | PDF with **Original / Balanced / Small** quality (see the file size before you save), page numbers, header and date. PNG of a page, or **copy a selection as a picture**, or save it as **SVG**. |
| 🔤 **Handwriting fonts** | Shantell Sans (tldraw's font), Caveat, Kalam, Patrick Hand and Indie Flower, plus Sans/Serif/Mono, chosen from a live-preview dropdown. Embedded in exported PDFs. |
| 📄 **Annotate any PDF** | Write on lecture slides or papers. **Find text in the PDF** with ⌘F: every match is highlighted, ↵ / ⌘G step through them. The export keeps the original pages untouched, so text stays selectable, with your ink drawn on top. |
| 🖼️ **Paste & crop** | ⌘V a screenshot or image, then resize and crop it on the page. Use any picture as a page background. |
| 🏠 **Home** | All your notebooks as cards with live previews, plus search (⌘F), rename in place, and move to Trash. **⌘H** saves and brings you back from any notebook. **Keyboard shortcuts** lists every key, and you can change any of them (clashes are caught, with a one-click swap). Home shows which **folder** you're in; click it to switch to another. |
| 🔎 **Search everything (⌘P)** | One box for the whole app, on Home or in a notebook: any notebook by name, a page like Analytics or the Leaderboard, any setting (it scrolls to it and lights it up), or anything a shortcut does. Typos are fine, and other words work too: “dark mode” finds Theme. Ctrl+P on Windows and Linux. The Keyboard shortcuts page has its own search box. |
| 🪟 **Many windows** | Each window has its own notebook, undo history and tools (Shift ⌘N). |
| 🔒 **Offline & private** | No account, no cloud, no telemetry. One app file, notebooks saved where you choose, autosave every 20 s. |

<p align="center">
  <img src="docs/public/images/notes.png" alt="Handwritten notes in dot!: tables, highlights and working" width="425">
  &nbsp;
  <img src="docs/public/images/split.png" alt="Split view: notes on one side, the pen panel on the other" width="425">
</p>

<p align="center">
  <img src="docs/public/images/home.png" alt="Home: all your notebooks, templates and the notebook folder" width="860">
</p>

<p align="center">
  <img src="docs/public/images/pens.png" alt="The pen panel: nine pen types with real nib previews, colours, line styles and feel" width="400">
  &nbsp;
  <img src="docs/public/images/fonts.png" alt="Font dropdown with handwriting fonts" width="300">
</p>

## dot! vs Xournal++

### Performance (measured)

Both apps were run through the **same automated workload** on the same Mac (Apple Silicon): a **58-page notebook with 17,464 handwritten strokes**, with continuous drawing, fast scrolling through every page, zooming, and erasing, plus idle periods before and after.

| | Xournal++ 1.3 | **dot!** | |
|---|---:|---:|---|
| Open the 17 MB notebook | 3.5 s | **1.1 s** | 3× faster |
| CPU when idle | 3.0 % | **0.0 %** | |
| CPU while scrolling | 75 % | **40 %** | |
| CPU while zooming | 84 % | **65 %** | while zooming *further* (10–800 %) |
| CPU while erasing | 43 % | **17 %** | |
| CPU while drawing | **19 %** | 27 % | dot! smooths every stroke live |
| **Average CPU under load** | 54 % | **37 %** | ~30 % less |
| Memory, idle | **147 MB** | 202 MB | |
| Memory, peak | **335 MB** | 549 MB | |

**In short:** dot! uses noticeably **less CPU**, which matters for battery and heat, and opens large notebooks much faster. Xournal++ uses **less RAM**, because dot! keeps visible pages ready on the GPU so scrolling and zooming stay cheap. Typical frame times in dot! are ~4–7 ms (60–120 fps headroom).

<sub>Method: synthetic mouse input drove both apps; CPU and memory were sampled with <code>ps</code> twice a second. Results vary a little between runs, and Windows/Linux have not been benchmarked yet. This comparison was measured before the memory fixes below and hasn't been rerun yet.</sub>

### Memory (latest build)

Measured on an Apple M1 with 8 GB, after the memory fixes of 30 November 2026.

| What | Before | **Now** |
|---|---:|---:|
| Scrolling through a 65-page PDF notebook | 1.2 GB, still climbing | **~490 MB, steady** |
| Home with 14 notebooks (after the first launch) | peak 730 MB, then 440 MB | **peak 310 MB, then 233 MB** |
| A second window on Home | +230 MB, reading every notebook again | **+200 MB** (previews are shared) |
| 4 minutes of mixed use: a whiteboard and a PDF in full-screen split view | peaks up to **4.5 GB** | **0.7–1.1 GB**, peak 1.2 GB |

GPU memory for one side of a full-screen split view (2100×2500 px):

| Page on screen | Before | **Now** | Frame time |
|---|---:|---:|---:|
| Whiteboard with 119 rectangles | 228 MB | **72 MB** | 7.7 → 6.4 ms |
| 65-page PDF notebook | 141 MB | **79 MB** | 2.7 → 1.2 ms |
| 34-page notebook with photos | 260 MB | **78 MB** | 10.6 → 7.2 ms |

What changed:
- **PDF pages** share a 128 MB budget instead of keeping the last 10 (a page at full quality is about 30 MB). Pages pushed out keep a small copy, so scrolling back shows them at once while the sharp version renders. Pages you scroll past aren't rendered at all.
- **Pages are drawn as true rectangles**, and lined, grid and dotted paper is drawn a line or a row at a time. Before, the paper, its clip and its ruling each needed a screen-sized scratch texture on the GPU every frame. Two fixes in Gio, the drawing library, make zoomed rectangles cheap and free its upload buffer when it's no longer needed (see `third_party/gioui.org/PATCHED.md`).
- **Home's previews** of `.xopp` notebooks are kept on disk and shared by every window, so Home doesn't read every notebook again.

The drawing looks the same; the only visible change is that a faint grey line along the edge of PDF pages is gone.

### Stress test (v0.5.0)

dot! 0.5 on an Apple M1 (8 GB) with a deliberately heavy notebook: **50 pages, 20,000 handwritten strokes (2.4 million points) and five 3000×2000 photos**, a 60 MB file.

**The running app**, sampled once a second for 30 s:

| Phase | CPU | Memory |
|---|---:|---:|
| Opening (first ~3 s) | ~1 core | peak 532 MB |
| Idle, notebook open | **0.0 %** | **72–132 MB** |
| Typical frame | 1.5–7 ms | |
| First paint of a dense page (once) | ~220 ms | |

**Benchmarks** (`go test -bench`):

| What | Time |
|---|---:|
| One pen sample while writing | **0.6 µs** |
| Redraw, nothing changed (heavy notebook) | **0.03 ms** |
| Redraw just after a new stroke | **0.9 ms** |
| Dragging a box with 6 stuck arrows (30 boxes, 60 arrows) | **0.04 ms** |
| Full frame including the GPU, dense page | 9.9 ms |
| Record 100 strokes: normal / rainbow / glitter / dashed / dotted | 2.1 / 3.9 / 7.4 / 1.8 / 0.9 ms |

| File task (runs in the background) | Time | Size |
|---|---:|---:|
| Save / open `.xopp` | 1.3 s / 2.0 s | 60 MB |
| Export PDF · Original | 7.3 s | 73 MB |
| Export PDF · Balanced (photos at 150 DPI) | 4.9 s | **18 MB** |
| PNG of a page (3×) | 0.6 s | 1.7 MB |
| Selection → SVG / PNG (100 strokes) | 0.015 s / 0.14 s | |

The heavy notebook's data plus its drawing caches take about **58 MB** of memory; most of the opening peak is decoding the photos.

### Writing stays smooth

Every pen kind, 120 strokes written in a row through the real canvas and GPU (Apple M1). A frame under 16 ms keeps up with a 60 Hz screen.

| Pen | Frame after 120 strokes | CPU while writing |
|---|---:|---:|
| Normal | 3.5 ms | 12 % |
| Rainbow | 5.6 ms | 11 % |
| Glitter | 8.4 ms | 17 % |
| Dashed | 5.5 ms | 5 % |
| Dotted | 3.6 ms | 6 % |

The pen is read at its full rate (every sample, ~240 a second, instead of one per frame), so fast handwriting stays round. CPU is the share of one core, at 240 samples a second.

Earlier, rainbow, glitter, dashed and dotted ink were drawn as hundreds of tiny shapes, so frames slowed as ink piled up (rainbow reached 45 ms after 200 strokes). Each colour is now one shape per group of strokes, so the cost stays flat. Recording that ink also got faster: rainbow 15 %, glitter 25–30 %, dashed 20 % and dotted 45 % less time than in 0.5.0.

<sub>Rerun with <code>go test ./internal/canvas -run '^$' -bench .</code> and <code>PERF=1 go test ./internal/canvas -run PerfWriting -v</code>. Memory when opening and scrolling a real 34-page notebook is unchanged from 0.5.0.</sub>

### Features

| | Xournal++ | dot! |
|---|:---:|:---:|
| Pen pressure | ✅ | ✅ (with pressure-curve, stabiliser and taper settings) |
| PDF annotation & export | ✅ | ✅ (original pages kept, text stays selectable) |
| Opens/saves `.xopp` | ✅ | ✅ |
| Self-contained notebook file (images, PDF and preview inside) | – | ✅ `.dott` |
| Filled shapes in any color | Outline color only | ✅ |
| Bendable arrows, text inside shapes | – | ✅ |
| Shape snapping (draw & hold) | ✅ ruler/recognizer | ✅ |
| Handwriting fonts | System fonts only | ✅ 5 bundled |
| Paste screenshots, crop images | Paste & insert | ✅ paste & crop |
| Home page with previews, search, rename, Trash | – | ✅ |
| Picture as page background | Image backgrounds | ✅ with soften & default |
| Connectors that stick to shapes, flowchart + handles | – | ✅ |
| Unlimited canvas | – | ✅ |
| Templates (Cornell, planners, to-do, meeting notes) | Paper styles | ✅ |
| Links to web pages or pages, clickable in PDF | – | ✅ |
| Rotate, group, lock, opacity, front/back | Partial | ✅ |
| Zoom writing window | – | ✅ |
| Split view (two notebooks in one window) | – | ✅ |
| Sticker library, pen favourites, eyedropper | – | ✅ |
| PDF export quality, page numbers, header & date | – | ✅ |
| Export a selection as PNG / SVG | – | ✅ |
| Layers panel | ✅ | not yet |
| LaTeX formulas, audio recording, Lua plugins | ✅ | – |

Xournal++ is still the better choice if you rely on layers, LaTeX, audio notes or plugins.

## dot! and the alternatives

The best-known handwriting and whiteboard apps, paid and free, compared from the makers' own listings and public user reports (November 2026). Prices change, so check before you buy.

### Platforms, price and features

✅ yes · ➖ no · 🟡 partly

| App | Windows | Mac | Linux | iPad · Android | Price | Offline, no account | PDF notes | Diagrams | Handwriting → text |
|---|:-:|:-:|:-:|:-:|---|:-:|:-:|:-:|:-:|
| **dot!** | ✅ | ✅ | 🟡 0.4 | ➖ | **Free**, no ads, no account | ✅ | ✅ | ✅ Excalidraw-style | ➖ |
| ***Paid, iPad-first*** | | | | | | | | | |
| Goodnotes | ✅ | ✅ | ➖ | ✅ ✅ | Free tier · $11.99/yr · Pro $35.99/yr | 🟡 | ✅ | 🟡 basic | ✅ |
| Notability | ➖ | ✅ | ➖ | ✅ ➖ | Free tier · paid plans | 🟡 | ✅ | 🟡 basic | ✅ paid |
| Noteshelf 3 | ✅ | ✅ | ➖ | ✅ ✅ | Bought per system · ~$15 lifetime on Apple | 🟡 | ✅ | 🟡 basic | ✅ |
| MyScript Notes (Nebo) | 🟡 no new features | ❓ | ➖ | ✅ ✅ | Paid | 🟡 | ✅ | 🟡 recognised | ✅ best |
| Concepts | ✅ | ➖ | ➖ | ✅ ✅ | Free · Pro ~$30/yr | ✅ | 🟡 | ✅ precise | ➖ |
| Drawboard PDF | ✅ | ➖ | ➖ | ➖ | Free basic · Pro subscription | ✅ | ✅ its focus | 🟡 markup | ➖ |
| ***Free, from Microsoft and Apple*** | | | | | | | | | |
| OneNote | ✅ | ✅ | 🟡 web | ✅ ✅ | Free | ➖ account | 🟡 printouts | 🟡 basic | ✅ Windows |
| Microsoft Journal | ✅ | ➖ | ➖ | ➖ | Free · last update Oct 2025 | ✅ | ✅ | ➖ | 🟡 |
| Microsoft Whiteboard | ➖ retired | ➖ | ➖ | ➖ retired | App retired Oct 2026; Teams & web only | ➖ | ➖ | ✅ | ➖ |
| Apple Freeform | ➖ | 🟡 mouse | ➖ | ✅ ➖ | Free | ➖ account | ➖ | ✅ | 🟡 iPad |
| ***Free and open source*** | | | | | | | | | |
| Xournal++ | ✅ | ✅ | ✅ | ➖ | Free | ✅ | ✅ | 🟡 basic | ➖ |
| Rnote | ✅ | 🟡 unofficial | ✅ | ➖ | Free | ✅ | 🟡 import | ✅ | ➖ |
| Saber | ✅ | ✅ | ✅ | ✅ ✅ | Free | ✅ | ✅ | ➖ | ➖ |
| Stylus Labs Write | ✅ | ✅ | ✅ | ✅ ✅ | Free · iOS full $8.99 | ✅ | 🟡 basic | ➖ | ➖ |
| ***Whiteboards*** | | | | | | | | | |
| Excalidraw | 🟡 web | 🟡 web | 🟡 web | 🟡 web | Free · Plus $6–7/month | 🟡 mostly | ➖ | ✅ its focus | ➖ |

### How heavy is each app?

| App | Size | Official minimum |
|---|---:|---|
| **dot!** | **24–26 MB** installed (12–14 MB Mac download) | — (measured: 0.0 % CPU idle, 72–132 MB with a heavy notebook open) |
| Xournal++ | ~243 MB installed (Windows) | — |
| Noteshelf 3 | ~416 MB (App Store) | macOS 14 |
| Notability | ~417 MB (App Store) | macOS 14 |
| Goodnotes | ~759 MB (App Store) | Windows: 4 GB RAM, Windows 10; internet recommended |
| Microsoft Journal | — | 4 GB RAM (8 GB recommended), pen-and-touch device |
| OneNote | inside Microsoft 365: 4 GB disk (Windows), 10 GB (Mac) | 4 GB RAM |

dot! is **15–30× smaller** than the popular paid apps.

### Memory in everyday use

No maker publishes memory figures, so this is what users report. Reports come mostly from people with problems, on different machines, so they show the worst cases rather than the typical one.

| App | What's reported |
|---|---|
| **dot!** | Measured: **0.0 %** CPU at rest, ~230 MB on Home, ~490 MB scrolling a 65-page PDF, peak 1.2 GB in a busy split view. Notebooks are plain files, the size of what's in them. |
| Xournal++ | Measured alongside dot!: 147 MB idle, 335 MB peak on a 58-page notebook, 3.0 % CPU at rest. |
| Goodnotes | Several GB of memory with a few documents open, slowdowns over long sessions, and storage far larger than the notes (a 6 GB library taking 27 GB). |
| OneNote | Typically 100–400 MB; much more with large PDF printouts or sync problems, and big local caches on Mac. |
| Notability | High CPU on Mac while it indexes notes, then settling down. |
| Apple Freeform | Boards taking up tens of GB of disk. |
| Rnote | Open reports of memory climbing to 3.5–4 GB when zooming out over big documents, and of large PDF imports running out of memory. |
| Saber | Large notes taking around 30 seconds to open; pauses of 10–60 seconds with PDFs. |
| Excalidraw | Slows down with thousands of shapes in one drawing. |

### The honest summary

**Where dot! leads**
- ✅ **The only app here that's free** and combines pen pressure, PDF annotation and Excalidraw-style diagrams on both Windows and Mac, offline, with no account.
- ✅ **Opens Xournal++ notebooks as they are**, and saves them back, so switching costs nothing.
- ✅ **15–30× smaller** than the popular paid apps, and **0 % CPU** when you aren't writing.
- ✅ **PDF export keeps the original pages**: selectable text, clickable links, your choice of quality.
- ✅ **Your notes are files you own**, in a folder you choose; no hidden storage that keeps growing.
- ✅ Nine pens including rainbow and glitter, handwriting fonts, stickers, split view and templates: a set none of the other desktop apps here has together.

**Where others lead, for now**
- ➡️ **iPad and Android:** Goodnotes, Notability and Noteshelf live there; dot! is for computers with a pen or tablet.
- ➡️ **Sync across devices:** built into Goodnotes, OneNote and Saber. With dot!, keep your notebook folder in iCloud Drive or Dropbox.
- ➡️ **Handwriting search and conversion to text:** MyScript is the best at it; Goodnotes and Notability do it too.
- ➡️ **Layers, LaTeX and audio recording:** in Xournal++, not in dot! yet.
- ➡️ **Real-time collaboration:** Excalidraw, Freeform and Goodnotes Pro.

## Install & run

### Download

Get the latest version from the **[website](https://dot-docs-brown.vercel.app/#download)** or the **[Releases page](https://github.com/anikchand461/dot/releases/latest)**:

| System | File |
|---|---|
| macOS · Apple Silicon (M1–M4) | [`dot-macos-apple-silicon.dmg`](https://github.com/anikchand461/dot/releases/latest/download/dot-macos-apple-silicon.dmg) |
| macOS · Intel | [`dot-macos-intel.dmg`](https://github.com/anikchand461/dot/releases/latest/download/dot-macos-intel.dmg) |
| Windows · x64 | [`dot.exe`](https://github.com/anikchand461/dot/releases/latest/download/dot.exe) |
| Windows · ARM64 | [`dot-arm64.exe`](https://github.com/anikchand461/dot/releases/latest/download/dot-arm64.exe) |
| Linux · x64 | [`dot-linux-amd64.tar.gz`](https://github.com/anikchand461/dot/releases/latest/download/dot-linux-amd64.tar.gz) |
| Linux · ARM64 | [`dot-linux-arm64.tar.gz`](https://github.com/anikchand461/dot/releases/latest/download/dot-linux-arm64.tar.gz) |
| Android tablets | [`dot-android-tab.apk`](https://github.com/anikchand461/dot/releases/latest/download/dot-android-tab.apk) (arm64, Android 9+) |
| Android phones | [`dot-android-mobile.apk`](https://github.com/anikchand461/dot/releases/latest/download/dot-android-mobile.apk) (arm64, Android 9+) |

Once installed, dot! updates itself: click **Update** when a new version is out.

- **macOS:** open the `.dmg` and drag dot! to Applications. The app isn't notarized by Apple yet, so if macOS says it can't be opened, run `xattr -dr com.apple.quarantine /Applications/dot.app` once.
- **Windows:** just run the `.exe`. If SmartScreen appears, click *More info → Run anyway*.
- **Linux:** unpack the tarball and run `./install.sh`. Needs Ubuntu 22.04, Debian 12 or newer.

### Build it yourself

dot! runs on **macOS, Windows and Linux**.

| Platform | Command | Result |
|---|---|---|
| macOS · Apple Silicon | `./scripts/package-macos.sh arm64` | `build/macos-apple-silicon/dot.app` + `build/dot-macos-apple-silicon.dmg` |
| macOS · Intel | `./scripts/package-macos.sh amd64` | `build/macos-intel/dot.app` + `build/dot-macos-intel.dmg` |
| Windows · x64 / ARM64 | `./scripts/build-windows.sh` | `build/dot.exe`, `build/dot-arm64.exe` |
| Linux · x64 / ARM64 (on Linux) | `./scripts/build-linux.sh` | `build/dot-linux-<arch>.tar.gz` |
| Linux, from macOS/Windows | `./scripts/build-linux-docker.sh` | same, built in Docker |

Requirements:
- [Go 1.26+](https://go.dev/dl/).
- **macOS 12+:** Xcode Command Line Tools (`xcode-select --install`).
- **Windows:** nothing else; it cross-compiles from any OS.
- **Linux:** a C compiler and the window-system headers listed at the top of `scripts/build-linux.sh`.

On Linux, unpack the tarball and run `./install.sh`. It installs for the current user (no root): the `dot` command, an app-menu entry, icons, and the `.dott`/`.xopp` file types. Pasting images uses `wl-paste` (Wayland) or `xclip` (X11).

### Run from source

```sh
go run ./cmd/dot                        # opens Home
go run ./cmd/dot ~/notes/lecture.xopp   # opens a notebook (also .dott or .pdf)
```

## Using dot!

| Key | Action |
|---|---|
| **V P H E S B T L G** | Select · Pen · Highlighter · Eraser · Shapes · Fill · Text · Laser · Pan |
| **A** | Select objects: click one, or drag a box around several |
| **Space** (hold) | Pan with any tool |
| **[ ]** | Thinner / thicker |
| **⌘Z / ⇧⌘Z** | Undo / redo |
| **⌘C ⌘X ⌘V ⌘D** | Copy · cut · paste (ink, images or text) · duplicate |
| **⌘← ⌘↑ ⌘→ ⌘↓** | Add a connected box next to the selected box (flowcharts) |
| **⌘G ⇧⌘G** | Group the selection · ungroup |
| **⌘] ⌘[** | Bring the selection to front · send it to back |
| **⇧⌘L** | Lock the selection in place (unlock from the Select panel) |
| **Z** | Zoom writing window |
| **I** | Eyedropper: pick a colour from the page |
| **⌘K** | Link the selection to a web page or a page of the notebook (clickable in exported PDFs) |
| **1 … 8** | Switch to a favourite pen |
| **⌘S / ⇧⌘S / ⌘O / ⌘N** | Save · save as · open · new notebook |
| **⇧⌘N** | New window |
| **⌘E** | Export PDF |
| **⌘ + scroll, pinch** | Zoom; two-finger double-tap = smart zoom |
| **F** | Focus mode |
| **?** | All shortcuts |

On Windows and Linux use **Ctrl** instead of ⌘.

A few habits that help:
- **Draw and hold** at the end of a stroke to snap it into a clean line, rectangle, triangle or circle.
- **Select a box** and drag one of its **+** handles to another box to connect them; click a **+** for a connected copy.
- **Double-click an arrow** to write a label on it. Drag the round knob at a selection's bottom-right to **rotate** it.
- The menu has **Take the tour** to see the guided tour again.
- **Double-click a shape** to type a label inside it.
- **Select an arrow** and drag its middle dot to bend it.
- **Scroll past the last page** to add a new one.
- **Page setup** (top-right, on hover) lets you choose paper, colors, size and a background image, and **"Use this page as default"** for new notebooks.

### Files

| Format | What it is |
|---|---|
| **`.dott`** | dot!'s own notebook: one self-contained file (zip) with the notes, background images, the annotated PDF and a preview. The default for new notebooks. |
| **`.xopp`** | The Xournal++ format, read and written compatibly. Choose it on Home if you go back and forth with Xournal++. |
| `.pdf` | Open to annotate; ⌘E exports an annotated PDF. |

Notebooks are saved in your **save folder** (`~/Documents/dot` by default). Change it from the folder button on Home, or the logo menu → Save folder. Older `.ink` files from before the rename still open.

## How it's built

dot! is written in **Go** with **[Gio](https://gioui.org)**, an immediate-mode GUI toolkit that draws everything on the GPU. There's no web view and no Electron; each platform gets one native executable.

```
cmd/dot/             entry point (one window per notebook)
internal/ink/        stroke engine: pressure curve, pen styles, smoothing, taper, shape recognition
internal/input/      stylus pressure (macOS NSEvent, Windows Ink) and trackpad gestures, with a speed-based fallback
internal/document/   notebook model, .xopp / .dott read & write, undo/redo
internal/canvas/     pages, zoom/pan, tools, GPU rendering (chunked, culled, cached page pictures)
internal/export/     vector PDF writer (embedded fonts), annotated-PDF export, PNG
internal/pdf/        PDFium (Chrome's PDF engine) via WebAssembly: no C libraries needed
internal/ui/         Home, tool dock, panels, menus, shortcuts
internal/clipboard/  system clipboard images/text (macOS, Windows, Linux)
internal/trash/      move to Trash / Recycle Bin
assets/              logo.png (source) + generated icons  ·  ./scripts/make-icons.sh
packaging/linux/     .desktop entry, MIME types, install.sh
```

Design notes:
- **Smooth ink:**
  - The live stroke goes through the same spline smoothing as the final stroke, so nothing jumps when you lift the pen.
  - Pressure comes from native OS events, matched to Gio's pointer events by timestamp.
- **Fast rendering:**
  - Each page's ink is recorded in small chunks: an edit re-records only its chunk, and chunks off screen aren't drawn.
  - When zoomed far out, pages are drawn from cached pictures.
  - Pages, paper and ruling are drawn as rectangles and thin strips, so the GPU never needs screen-sized scratch textures for them.
  - Rendered PDF pages stay within a memory budget; older ones keep a small stand-in.
  - Home previews of `.xopp` notebooks are cached on disk (in the user cache folder) and shared between windows.
- **Never blocks:** saving, opening and PDF rendering run in the background. Autosave writes a snapshot, so drawing never pauses.
- **Fonts:** the handwriting fonts are bundled under the SIL Open Font License (see `internal/canvas/fonts/`).

Run the tests with `go test ./...`. They cover ink, shape recognition, file round trips (including real Xournal++ notebooks), PDF export and UI snapshots.

## Roadmap

- Layers panel
- Opening a notebook by double-clicking it in Finder while dot! is running
- Lower memory when opening big notebooks: decode photos only when first shown
- Faster glitter ink (keep its sparkles instead of recomputing them)
- Faster PDF export of big notebooks (build pages in parallel)
- Smaller "Small" PDFs for ink-heavy notebooks (simplify strokes)
- Benchmarks on Windows and Linux

## License

dot! is open source under the [Apache License 2.0](LICENSE). You can use, change and share it, including commercially, as long as you keep the license and copyright notices and say what you changed.

Copyright 2026 Anik Chand.

Bundled third-party parts keep their own licenses:
- **Gio** (the UI toolkit, patched under `third_party/gioui.org/`): Unlicense or MIT, see `third_party/gioui.org/LICENSE`.
- **Handwriting fonts** (Shantell Sans, Caveat, Kalam, Patrick Hand, Indie Flower): SIL Open Font License, see `internal/canvas/fonts/`.
- **Go libraries** listed in `go.mod`, including PDFium through go-pdfium: their own licenses.

---

<p align="center"><sub>Made with a pen, a lot of ink, and Go.</sub></p>
