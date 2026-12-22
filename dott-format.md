# The `.dott` File Format Specification

`dot!` (`anikchand461/dot`) stores notebooks in the **`.dott`** format (MIME type `application/x-dott`; legacy files from before the rename use `.ink` with the identical layout).

A `.dott` file is a self-contained **ZIP archive** containing Xournal++-compatible XML (`content.xml`), a JSON manifest (`meta.json`), an optional first-page thumbnail (`preview.png`), and any embedded background PDFs or images (`assets/`).

---

## 1. ZIP Archive Layout

```text
notebook.dott (ZIP archive)
├── content.xml          # Required. Uncompressed Xournal++ v4 XML with dot! extensions
├── meta.json            # Manifest for fast preview & page count without parsing XML
├── preview.png          # Optional. First-page PNG thumbnail (stored with zip.Store)
└── assets/              # Optional. Embedded background PDFs and pixmap images
    ├── 1-slides.pdf
    └── 2-diagram.png
```

- **Compression**: `content.xml`, `meta.json`, and `assets/*` are written with standard ZIP `Deflate` (`flate.BestSpeed`). `preview.png` is written uncompressed (`zip.Store`) so home screens and file previews can read it immediately.
- **Asset deduplication & resolution**: Each unique background PDF or `pixmap` image is stored once as `assets/<n>-<basename>` (1-indexed). Inside `content.xml`, the `<background>` `filename` attribute is rewritten to that relative `assets/...` path. On load, `assets/` entries are extracted to a local cache directory (ignoring any path containing `..`) and resolved back to local file paths.

---

## 2. Manifest (`meta.json`)

`meta.json` provides lightweight metadata without decoding `content.xml`:

```json
{
  "app": "dot!",
  "format": 1,
  "pages": 3
}
```

| Field | Type | Description |
| --- | --- | --- |
| `app` | `string` | Always `"dot!"`. |
| `format` | `int` | Container format version (currently `1`). |
| `pages` | `int` | Total number of `<page>` elements in `content.xml`. |

---

## 3. Coordinates, Units & Colors

- **Units**: PostScript points (`pt`, `1/72` inch; `1 mm = 72 / 25.4 pt`), matching Xournal++ for 1:1 round-tripping.
- **Coordinate system**: Page-local origin `(0, 0)` at the top-left corner; `+X` points right, `+Y` points down.
- **Standard paper sizes** (`pt`, portrait):
  - **A4**: `595.27559` × `841.88976`
  - **A5**: `419.52756` × `595.27559`
  - **Letter**: `612` × `792`
  - **Legal**: `612` × `1008`
  - **Tabloid**: `792` × `1224`
- **Unlimited (infinite) pages**: Marked with `inkInfinite="1"`. Initial dimensions are `12000` × `12000` pt, growing as content nears an edge, and cropped to content bounds plus margin on export.
- **Colors**: Written as 8-digit lowercase hex `#rrggbbaa` (e.g., `#000000ff`, `#ffffffff`). Readers also accept `#rrggbb` (opaque) and Xournal++ named colors (`black`, `blue`, `red`, `green`, `gray`, `lightblue`, `lightgreen`, `magenta`, `orange`, `yellow`, `white`).

---

## 4. `content.xml` Structure

`content.xml` uses Xournal++ `fileversion="4"` XML:

```xml
<?xml version="1.0" standalone="no"?>
<xournal creator="dot! 0.3" fileversion="4">
  <title>Xournal++ document - see https://xournalpp.github.io/</title>
  <page width="595.27559" height="841.88976">
    <background type="solid" color="#ffffffff" style="lined"/>
    <layer>
      <!-- <stroke>, <text>, <image>, <teximage> -->
    </layer>
  </page>
</xournal>
```

### `<page>`

| Attribute | Type | Description |
| --- | --- | --- |
| `width` | `float32` | Page width in `pt`. |
| `height` | `float32` | Page height in `pt`. |
| `inkInfinite` | `"1"` | Optional. Marks an unlimited canvas page. |
| `inkId` | `string` | Optional. 12-char hex page ID (6 random bytes) used as the target of `page:<inkId>` links. |

### `<background>`

- **Solid paper**:
  ```xml
  <background type="solid" color="#ffffffff" style="lined"/>
  ```
  `style` is one of: `plain`, `ruled`, `lined`, `graph`, `dotted`.
- **PDF page**:
  ```xml
  <background type="pdf" domain="absolute" filename="assets/1-slides.pdf" pageno="1" inkRot="90"/>
  ```
  `pageno` is 1-based. `domain` and `filename` are emitted on the first page of each contiguous run using that PDF. `inkRot` (optional) is extra clockwise rotation in degrees (`0`, `90`, `180`, `270`).
- **Image (`pixmap`)**:
  ```xml
  <background type="pixmap" domain="absolute" filename="assets/2-photo.png" soften="0.4" inkRot="90"/>
  ```
  `soften` (optional, `0`–`0.9`) overlays the paper color for ink readability. `inkRot` (optional) is clockwise rotation in degrees (`0`, `90`, `180`, `270`).

### `<layer>`

- `name` (optional `string`): Layer name. Every `<page>` contains at least one `<layer/>`.

---

## 5. Layer Item Schemas

### `<stroke>` (Ink, Shapes, Arrows, Tables, Graphs)

The element body contains space-separated `x0 y0 x1 y1 ...` coordinates in `pt`:

```xml
<stroke tool="pen" color="#000000ff" width="2.26 0.70 0.72" capStyle="round">100 200 104.5 202.1 110 205</stroke>
```

#### Core Attributes

| Attribute | Values / Format | Description |
| --- | --- | --- |
| `tool` | `"pen"` \| `"highlighter"` | Stroke tool. |
| `color` | `#rrggbbaa` | Stroke (outline) color and alpha. |
| `width` | `w` or `w seg0 seg1 ...` | Nominal width in `pt`. For pressure-sensitive strokes, followed by `len(points)-1` per-segment widths in `pt`. |
| `style` | `""` \| `"dash"` \| `"dot"` \| `"dashdot"` | Line pattern (omitted when solid). |
| `fill` | `0`–`255` | Xournal++-compatible fill alpha in stroke color (capped at `48` when `fillColor` differs from `color`). |
| `fillColor` | `#rrggbbaa` | `dot!` exact fill color (overrides `fill` when present). |
| `capStyle` | `"round"` | Stroke cap style (defaults to `"round"`). |

#### `dot!` Extension Attributes on `<stroke>`

| Attribute | Values / Format | Description |
| --- | --- | --- |
| `inkGroup` | `string` | Group identifier tying items that select and move together. |
| `inkSketch` | `"1"` | Renders the stroke with a wobbly, hand-drawn look. |
| `inkRainbow` | `"1"` | Cycles ink color through the spectrum along the stroke. |
| `inkGlitter` | `"1"` | Sprinkles glitter sparkles over the stroke. |
| `inkLocked` | `"1"` | Locks the item against selection, moving, erasing, or editing. |
| `inkLink` | `string` | Clickable target: an `https://...` URL or `"page:<inkId>"`. |
| `inkShape` | `string` | Diagram shape name (see Section 6). |
| `inkCorner` | `float32` | Corner radius in `pt` for rectangles or polygonal shapes. |
| `inkVerts` | `x0 y0 x1 y1 ...` | Polygon corner vertices (3+ points) before corner rounding. |
| `inkCtrl` | `ax ay cx cy bx by` | Three control points for bendable lines/arrows (see Section 6). |
| `inkBind` | `1` \| `2` \| `3` | Bitmask of shape-bound connector ends (`1` = `BindStart`, `2` = `BindEnd`, `3` = both). |
| `inkTable` | JSON string | Embedded on a table's frame stroke: `{"c":[...],"r":[...],"t":[[...]],"s":12,"h":true}` (`c` = col widths, `r` = min row heights, `t` = `[row][col]` cells, `s` = font size, `h` = header row flag). |
| `inkGraph` | JSON string | Embedded on a graph's x-axis stroke: `{"f":[...],"dim":2,"XMin":...,"XMax":...,"auto":true,...}` (`plot.Spec`). |

---

## 6. Shape & Arrow Schemas

Recognized `inkShape` values:

- **Open / bendable connectors**: `"Line"`, `"Arrow"`, `"Double arrow"`
- **Closed / fillable shapes**: `"Rectangle"`, `"Rounded rectangle"`, `"Ellipse"`, `"Triangle"`, `"Polygon"`, `"Diamond"`, `"Pentagon"`, `"Hexagon"`, `"Star"`

### Bendable Lines & Arrows (`Line`, `Arrow`, `Double arrow`)

Stored as a `<stroke>` with `inkShape`, `inkCtrl`, and optional `inkBind`:

```xml
<stroke tool="pen" color="#000000ff" width="2" inkShape="Arrow" inkCtrl="100 100 180 60 260 100" inkBind="3" capStyle="round">...</stroke>
```

- `inkCtrl` encodes **6 floats**: `ax ay cx cy bx by`:
  - `a = (ax, ay)`: start point
  - `c = (cx, cy)`: quadratic Bézier control point (at the midpoint `(a + b) / 2` when straight)
  - `b = (bx, by)`: end point
- `inkBind` is a bitmask:
  - `1` (`BindStart`): start point `a` is attached to a shape and moves with it
  - `2` (`BindEnd`): end point `b` is attached to a shape and moves with it
  - `3` (`BindStart | BindEnd`): both ends are attached
- The `<stroke>` body holds the pre-tessellated polyline:
  - 33-point quadratic Bézier body (`t = 0/32 .. 32/32`)
  - For `Arrow`: followed by 3-point arrowhead barb at `b` (`h1`, `b`, `h2`)
  - For `Double arrow`: preceded by 4-point arrowhead at `a` (`t1`, `a`, `t2`, `a`) and followed by 3-point arrowhead at `b`

### Rectangles & Polygons

- **Axis-aligned rectangle**: `inkShape="Rectangle"` and `inkCorner="<radius_pt>"`, with the closed polyline in the `<stroke>` body.
- **Rotated rectangle or polygon** (`Triangle`, `Diamond`, `Pentagon`, `Hexagon`, `Star`, `Polygon`): `inkVerts="x0 y0 x1 y1 ..."` (unclosed list of polygon vertices) and `inkCorner="<radius_pt>"`, with the rounded closed polyline in the `<stroke>` body.
- **Ellipse**: Stored as a 73-point closed polyline (`72` segments + closing point) in the `<stroke>` body.

---

## 7. `<text>` Elements

```xml
<text font="Sans" size="14" x="120" y="180" color="#000000ff" inkRich="1">**Hello** world</text>
```

| Attribute | Type | Description |
| --- | --- | --- |
| `font` | `string` | Font family (e.g., `"Sans"`). |
| `size` | `float32` | Font size in `pt`. |
| `x`, `y` | `float32` | Top-left origin of the text box in `pt`. |
| `color` | `#rrggbbaa` | Text color and alpha. |
| `inkRich` | `"1"` | Enables lightweight markdown formatting (`**bold**`, `*italic*`, `***both***`, `__underline__`, `~~strike~~`, `` `code` ``, `[text](url)`, `- ` / `* ` / `• ` bullets, `[ ] ` / `[x] ` tasks, `# ` / `## ` headings). |
| `inkWrap` | `float32` | Rich-text wrap width in `pt`. |
| `inkWidth` | `float32` | Wrapped/centered label width in `pt` (e.g., labels inside shapes or on arrows). |
| `inkBg` | `#rrggbbaa` | Background fill behind arrow labels to mask the underlying line. |
| `inkRot` | `float32` | Clockwise rotation in **radians** about the center of the text box. |
| `inkGroup`, `inkLocked`, `inkLink` | `string` | Same semantics as on `<stroke>`. |

---

## 8. `<image>` and `<teximage>` Elements

```xml
<image left="100" top="120" right="300" bottom="260" inkOpacity="0.85">iVBORw0KGgo...</image>
```

- **Bounds**: `left`, `top`, `right`, `bottom` in `pt`.
- **Payload**: Base64-encoded PNG or JPEG image data in the element body.
- **`dot!` attributes**:
  - `inkRot`: Clockwise rotation in **radians** about the box center.
  - `inkOpacity`: Float in `[0, 1]` (`1` when omitted).
  - `inkGroup`, `inkLocked`, `inkLink`: Same semantics as on `<stroke>`.
  - Sticker metadata: `inkName`, `inkPack`, `inkTags` (space-separated tags).
