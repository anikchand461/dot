package export

import (
	"archive/zip"
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"sort"
	"strings"

	"gioui.org/f32"
	"golang.org/x/image/vector"

	"dot/internal/canvas"
	"dot/internal/document"
)

// DOCXOptions configures a Word/Google Docs (.docx) export.
type DOCXOptions struct {
	Quality     Quality
	Header      string
	Date        string
	PageNumbers bool
}

// DOCX writes the notebook as a .docx document (OpenXML) that can be
// opened and edited in Google Docs, Word, and LibreOffice.
func DOCX(w io.Writer, d *document.Document) error {
	return DOCXWithOptions(w, d, DOCXOptions{})
}

// DOCXWithOptions writes the notebook as a .docx document with options.
func DOCXWithOptions(w io.Writer, d *document.Document, opts DOCXOptions) error {
	if d == nil || len(d.Pages) == 0 {
		return fmt.Errorf("nothing to export")
	}

	b := &docxBuilder{
		opts:   opts,
		relMap: make(map[string]string),
	}
	b.build(d)

	zw := zip.NewWriter(w)
	writeFile := func(name string, data []byte) error {
		fw, err := zw.Create(name)
		if err != nil {
			return err
		}
		_, err = fw.Write(data)
		return err
	}

	files := []struct {
		name string
		data []byte
	}{
		{"[Content_Types].xml", b.contentTypesXML()},
		{"_rels/.rels", []byte(docxRootRels)},
		{"word/styles.xml", []byte(docxStylesXML)},
		{"word/numbering.xml", []byte(docxNumberingXML)},
		{"word/settings.xml", b.settingsXML()},
		{"word/_rels/document.xml.rels", b.documentRelsXML()},
		{"word/document.xml", b.docBuf.Bytes()},
	}
	if b.hasHeader() {
		files = append(files, struct {
			name string
			data []byte
		}{"word/header1.xml", b.headerXML()})
	}
	if opts.PageNumbers {
		files = append(files, struct {
			name string
			data []byte
		}{"word/footer1.xml", []byte(docxFooterXML)})
	}
	for _, m := range b.media {
		files = append(files, struct {
			name string
			data []byte
		}{"word/" + m.target, m.data})
	}

	for _, f := range files {
		if err := writeFile(f.name, f.data); err != nil {
			_ = zw.Close()
			return err
		}
	}
	return zw.Close()
}

type docxRel struct {
	id       string
	typ      string
	target   string
	external bool
}

type docxMedia struct {
	relID  string
	target string // e.g. "media/image1.png"
	data   []byte
	ext    string
}

type docxBuilder struct {
	opts   DOCXOptions
	docBuf bytes.Buffer
	rels   []docxRel
	relMap map[string]string
	media  []docxMedia
	nextID int
	docPr  int
	darkBg string // hex color if first page has dark solid background
}

func (b *docxBuilder) hasHeader() bool {
	return b.opts.Header != "" || b.opts.Date != ""
}

func (b *docxBuilder) addRel(typ, target string, external bool) string {
	key := typ + "|" + target
	if id, ok := b.relMap[key]; ok {
		return id
	}
	b.nextID++
	id := fmt.Sprintf("rId%d", b.nextID)
	b.relMap[key] = id
	b.rels = append(b.rels, docxRel{id: id, typ: typ, target: target, external: external})
	return id
}

func (b *docxBuilder) addImage(data []byte, ext string) string {
	idx := len(b.media) + 1
	target := fmt.Sprintf("media/image%d.%s", idx, ext)
	relID := b.addRel("http://schemas.openxmlformats.org/officeDocument/2006/relationships/image", target, false)
	b.media = append(b.media, docxMedia{relID: relID, target: target, data: data, ext: ext})
	return relID
}

func (b *docxBuilder) build(d *document.Document) {
	// Pre-register standard relationships in deterministic order.
	b.addRel("http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles", "styles.xml", false)
	b.addRel("http://schemas.openxmlformats.org/officeDocument/2006/relationships/numbering", "numbering.xml", false)
	b.addRel("http://schemas.openxmlformats.org/officeDocument/2006/relationships/settings", "settings.xml", false)
	var headerRelID, footerRelID string
	if b.hasHeader() {
		headerRelID = b.addRel("http://schemas.openxmlformats.org/officeDocument/2006/relationships/header", "header1.xml", false)
	}
	if b.opts.PageNumbers {
		footerRelID = b.addRel("http://schemas.openxmlformats.org/officeDocument/2006/relationships/footer", "footer1.xml", false)
	}

	first := d.Pages[0]
	if first.Background.Type == "solid" && document.IsDark(first.Background.Color) {
		b.darkBg = hexRGB(first.Background.Color)
	}

	b.docBuf.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n")
	b.docBuf.WriteString(`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" xmlns:wp="http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture">`)
	if b.darkBg != "" {
		fmt.Fprintf(&b.docBuf, `<w:background w:color="%s"/>`, b.darkBg)
	}
	b.docBuf.WriteString(`<w:body>`)

	for pi, p := range d.Pages {
		if pi > 0 {
			b.docBuf.WriteString(`<w:p><w:r><w:br w:type="page"/></w:r></w:p>`)
		}
		b.writePage(p)
	}

	// Section properties: page dimensions from the first page (1 pt = 20 twips).
	pw := max(1, int(math.Round(float64(first.Width)*20)))
	ph := max(1, int(math.Round(float64(first.Height)*20)))
	b.docBuf.WriteString(`<w:sectPr>`)
	if headerRelID != "" {
		fmt.Fprintf(&b.docBuf, `<w:headerReference w:type="default" r:id="%s"/>`, headerRelID)
	}
	if footerRelID != "" {
		fmt.Fprintf(&b.docBuf, `<w:footerReference w:type="default" r:id="%s"/>`, footerRelID)
	}
	if first.Width > first.Height {
		fmt.Fprintf(&b.docBuf, `<w:pgSz w:w="%d" w:h="%d" w:orient="landscape"/>`, pw, ph)
	} else {
		fmt.Fprintf(&b.docBuf, `<w:pgSz w:w="%d" w:h="%d"/>`, pw, ph)
	}
	b.docBuf.WriteString(`<w:pgMar w:top="720" w:right="720" w:bottom="720" w:left="720" w:header="360" w:footer="360" w:gutter="0"/>`)
	b.docBuf.WriteString(`</w:sectPr>`)
	b.docBuf.WriteString(`</w:body></w:document>`)
}

type docxBlock struct {
	y, x   float32
	kind   int // 0: text, 1: image, 2: strokes
	elem   *document.RawElement
	stroke []*document.Stroke
	bounds document.Rect
}

func (b *docxBuilder) writePage(p *document.Page) {
	maxContentW := max(float32(120), p.Width-72) // inside 36pt left/right margins

	var blocks []docxBlock
	var strokes []*document.Stroke

	for _, l := range p.Layers {
		if l.Hidden {
			continue
		}
		for _, it := range l.Items {
			switch it := it.(type) {
			case *document.RawElement:
				box, ok := document.ItemBounds(it)
				if !ok {
					box = document.RawBox(it)
				}
				switch it.Name {
				case "text":
					blocks = append(blocks, docxBlock{y: box.Min.Y, x: box.Min.X, kind: 0, elem: it, bounds: box})
				case "image", "teximage":
					if it.Image() != nil {
						blocks = append(blocks, docxBlock{y: box.Min.Y, x: box.Min.X, kind: 1, elem: it, bounds: box})
					}
				}
			case *document.Stroke:
				if len(it.Points) > 0 {
					strokes = append(strokes, it)
				}
			}
		}
	}

	// Cluster strokes vertically so separate drawings appear in reading order
	// between text blocks instead of all lumped together.
	for _, grp := range clusterStrokes(strokes, 24) {
		blocks = append(blocks, docxBlock{
			y:      grp.bounds.Min.Y,
			x:      grp.bounds.Min.X,
			kind:   2,
			stroke: grp.strokes,
			bounds: grp.bounds,
		})
	}

	sort.SliceStable(blocks, func(i, j int) bool {
		if math.Abs(float64(blocks[i].y-blocks[j].y)) > 6 {
			return blocks[i].y < blocks[j].y
		}
		return blocks[i].x < blocks[j].x
	})

	if len(blocks) == 0 {
		b.docBuf.WriteString(`<w:p/>`)
		return
	}

	for _, blk := range blocks {
		switch blk.kind {
		case 0:
			b.writeTextElement(blk.elem)
		case 1:
			b.writeImageElement(blk.elem, maxContentW)
		case 2:
			b.writeStrokeGroup(blk.stroke, blk.bounds, maxContentW)
		}
	}
}

func (b *docxBuilder) writeTextElement(e *document.RawElement) {
	fam, bold, italic := canvas.ParseFont(e.Attr("font"))
	docFont := mapDOCXFont(fam)
	size := e.Float("size")
	if size <= 0 {
		size = 12
	}
	halfPts := max(2, int(math.Round(float64(size)*2)))
	colHex := hexRGB(e.Color())
	underline := e.Attr(document.UnderlineAttr) == "1"

	if document.IsRich(e) {
		for _, line := range document.ParseRich(e.Text()) {
			b.writeRichLine(line, docFont, halfPts, colHex, bold, italic, underline)
		}
		return
	}

	for _, line := range strings.Split(e.Text(), "\n") {
		b.docBuf.WriteString(`<w:p>`)
		b.writeRun(line, docFont, halfPts, colHex, bold, italic, underline, false, false)
		b.docBuf.WriteString(`</w:p>`)
	}
}

func (b *docxBuilder) writeRichLine(line document.RichLine, font string, halfPts int, colHex string, bold, italic, underline bool) {
	b.docBuf.WriteString(`<w:p>`)
	switch line.Kind {
	case document.Heading1Line:
		b.docBuf.WriteString(`<w:pPr><w:pStyle w:val="Heading1"/></w:pPr>`)
	case document.Heading2Line:
		b.docBuf.WriteString(`<w:pPr><w:pStyle w:val="Heading2"/></w:pPr>`)
	case document.Heading3Line:
		b.docBuf.WriteString(`<w:pPr><w:pStyle w:val="Heading3"/></w:pPr>`)
	case document.BulletLine:
		fmt.Fprintf(&b.docBuf, `<w:pPr><w:numPr><w:ilvl w:val="%d"/><w:numId w:val="1"/></w:numPr></w:pPr>`, line.Indent)
	case document.QuoteLine:
		b.docBuf.WriteString(`<w:pPr><w:ind w:left="360"/><w:pBdr><w:left w:val="single" w:sz="18" w:space="12" w:color="4A86E8"/></w:pBdr></w:pPr>`)
	case document.TaskLine:
		b.writeRun("☐ ", font, halfPts, colHex, bold, italic, false, false, false)
	case document.TaskDoneLine:
		b.writeRun("☑ ", font, halfPts, colHex, bold, italic, false, false, false)
	}

	// Headings in Google Docs use the Heading1/Heading2 style size unless overridden;
	// omit explicit size on headings so Google Docs heading hierarchy works naturally.
	runHalfPts := halfPts
	if line.Kind == document.Heading1Line || line.Kind == document.Heading2Line || line.Kind == document.Heading3Line {
		runHalfPts = 0
	}

	for _, sp := range line.Spans {
		if sp.Text == "" {
			continue
		}
		if sp.Link != "" {
			relID := b.addRel("http://schemas.openxmlformats.org/officeDocument/2006/relationships/hyperlink", sp.Link, true)
			fmt.Fprintf(&b.docBuf, `<w:hyperlink r:id="%s">`, xmlEscape(relID))
			b.writeRun(sp.Text, font, runHalfPts, "1155CC", bold || sp.Bold, italic || sp.Italic, true, sp.Strike, sp.Code)
			b.docBuf.WriteString(`</w:hyperlink>`)
			continue
		}
		b.writeRun(sp.Text, font, runHalfPts, colHex, bold || sp.Bold, italic || sp.Italic, underline || sp.Underline, sp.Strike, sp.Code)
	}
	b.docBuf.WriteString(`</w:p>`)
}

func (b *docxBuilder) writeRun(text, font string, halfPts int, colHex string, bold, italic, underline, strike, code bool) {
	b.docBuf.WriteString(`<w:r><w:rPr>`)
	f := font
	if code {
		f = "Courier New"
	}
	if f != "" {
		esc := xmlEscape(f)
		fmt.Fprintf(&b.docBuf, `<w:rFonts w:ascii="%s" w:hAnsi="%s" w:cs="%s"/>`, esc, esc, esc)
	}
	if bold {
		b.docBuf.WriteString(`<w:b/>`)
	}
	if italic {
		b.docBuf.WriteString(`<w:i/>`)
	}
	if underline {
		b.docBuf.WriteString(`<w:u w:val="single"/>`)
	}
	if strike {
		b.docBuf.WriteString(`<w:strike/>`)
	}
	if colHex != "" {
		fmt.Fprintf(&b.docBuf, `<w:color w:val="%s"/>`, colHex)
	}
	if halfPts > 0 {
		fmt.Fprintf(&b.docBuf, `<w:sz w:val="%d"/><w:szCs w:val="%d"/>`, halfPts, halfPts)
	}
	if code {
		b.docBuf.WriteString(`<w:shd w:val="clear" w:color="auto" w:fill="F1F3F4"/>`)
	}
	b.docBuf.WriteString(`</w:rPr>`)
	fmt.Fprintf(&b.docBuf, `<w:t xml:space="preserve">%s</w:t>`, xmlEscape(text))
	b.docBuf.WriteString(`</w:r>`)
}

func (b *docxBuilder) writeImageElement(e *document.RawElement, maxW float32) {
	img := e.Image()
	if img == nil {
		return
	}
	w := e.Float("right") - e.Float("left")
	h := e.Float("bottom") - e.Float("top")
	if w <= 0 || h <= 0 {
		sz := img.Bounds().Size()
		w, h = float32(sz.X), float32(sz.Y)
	}
	if w > maxW {
		h = h * (maxW / w)
		w = maxW
	}

	fitted := b.opts.Quality.fit(img, w, h)
	var data []byte
	var ext string
	if b.opts.Quality != Original && isOpaque(fitted) {
		data = opaqueJPEG(fitted, b.opts.Quality.jpegQuality())
		ext = "jpg"
	} else {
		var buf bytes.Buffer
		if err := png.Encode(&buf, fitted); err != nil {
			return
		}
		data = buf.Bytes()
		ext = "png"
	}

	relID := b.addImage(data, ext)
	b.writeDrawingParagraph(relID, w, h, "Image")
}

func (b *docxBuilder) writeStrokeGroup(strokes []*document.Stroke, bounds document.Rect, maxW float32) {
	if len(strokes) == 0 {
		return
	}
	const pad = float32(4)
	wPt := bounds.Max.X - bounds.Min.X + 2*pad
	hPt := bounds.Max.Y - bounds.Min.Y + 2*pad
	if wPt <= 0 || hPt <= 0 {
		return
	}

	dpi := b.opts.Quality.dpi()
	if dpi == 0 {
		dpi = 216 // 3x scale for crisp handwriting
	}
	scale := dpi / 72
	// Cap pixel dimensions so large drawings stay reasonable.
	scale = min(scale, 2400/max(wPt, hPt))
	pxW := max(1, int(math.Ceil(float64(wPt*scale))))
	pxH := max(1, int(math.Ceil(float64(hPt*scale))))

	rgba := image.NewNRGBA(image.Rect(0, 0, pxW, pxH))
	ox, oy := bounds.Min.X-pad, bounds.Min.Y-pad
	for _, s := range strokes {
		rasterizeStroke(rgba, s, ox, oy, scale)
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, rgba); err != nil {
		return
	}
	dispW, dispH := wPt, hPt
	if dispW > maxW {
		dispH = dispH * (maxW / dispW)
		dispW = maxW
	}
	relID := b.addImage(buf.Bytes(), "png")
	b.writeDrawingParagraph(relID, dispW, dispH, "Drawing")
}

func (b *docxBuilder) writeDrawingParagraph(relID string, wPt, hPt float32, name string) {
	b.docPr++
	id := b.docPr
	cx := max(1, int64(math.Round(float64(wPt)*12700)))
	cy := max(1, int64(math.Round(float64(hPt)*12700)))
	fmt.Fprintf(&b.docBuf, `<w:p><w:r><w:drawing><wp:inline distT="0" distB="0" distL="0" distR="0">`+
		`<wp:extent cx="%d" cy="%d"/>`+
		`<wp:docPr id="%d" name="%s %d"/>`+
		`<a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/picture">`+
		`<pic:pic><pic:nvPicPr><pic:cNvPr id="%d" name="%s %d"/><pic:cNvPicPr/></pic:nvPicPr>`+
		`<pic:blipFill><a:blip r:embed="%s"/><a:stretch><a:fillRect/></a:stretch></pic:blipFill>`+
		`<pic:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="%d" cy="%d"/></a:xfrm>`+
		`<a:prstGeom prst="rect"><a:avLst/></a:prstGeom></pic:spPr>`+
		`</pic:pic></a:graphicData></a:graphic></wp:inline></w:drawing></w:r></w:p>`,
		cx, cy, id, name, id, id, name, id, relID, cx, cy)
}

type strokeGroup struct {
	strokes []*document.Stroke
	bounds  document.Rect
}

func clusterStrokes(strokes []*document.Stroke, gap float32) []strokeGroup {
	if len(strokes) == 0 {
		return nil
	}
	type item struct {
		s *document.Stroke
		r document.Rect
	}
	items := make([]item, 0, len(strokes))
	for _, s := range strokes {
		items = append(items, item{s: s, r: s.Bounds()})
	}
	sort.SliceStable(items, func(i, j int) bool {
		return items[i].r.Min.Y < items[j].r.Min.Y
	})
	var groups []strokeGroup
	cur := strokeGroup{strokes: []*document.Stroke{items[0].s}, bounds: items[0].r}
	for _, it := range items[1:] {
		if it.r.Min.Y <= cur.bounds.Max.Y+gap {
			cur.strokes = append(cur.strokes, it.s)
			cur.bounds = unionRect(cur.bounds, it.r)
		} else {
			groups = append(groups, cur)
			cur = strokeGroup{strokes: []*document.Stroke{it.s}, bounds: it.r}
		}
	}
	groups = append(groups, cur)
	return groups
}

func unionRect(a, b document.Rect) document.Rect {
	return document.Rect{
		Min: f32.Pt(min(a.Min.X, b.Min.X), min(a.Min.Y, b.Min.Y)),
		Max: f32.Pt(max(a.Max.X, b.Max.X), max(a.Max.Y, b.Max.Y)),
	}
}

func rasterizeStroke(dst *image.NRGBA, s *document.Stroke, ox, oy, scale float32) {
	b := dst.Bounds()
	if s.Fill.A > 0 && len(s.Points) > 2 {
		r := vector.NewRasterizer(b.Dx(), b.Dy())
		p0 := s.Points[0]
		r.MoveTo((p0.X-ox)*scale, (p0.Y-oy)*scale)
		for _, p := range s.Points[1:] {
			r.LineTo((p.X-ox)*scale, (p.Y-oy)*scale)
		}
		r.ClosePath()
		r.Draw(dst, b, image.NewUniform(s.Fill), image.Point{})
	}
	if s.Color.A > 0 {
		r := vector.NewRasterizer(b.Dx(), b.Dy())
		vr := &vecOutliner{r: r, ox: ox, oy: oy, scale: scale}
		canvas.StrokeOutline(vr, s)
		r.Draw(dst, b, image.NewUniform(s.Color), image.Point{})
	}
}

type vecOutliner struct {
	r     *vector.Rasterizer
	ox    float32
	oy    float32
	scale float32
}

func (v *vecOutliner) pt(p f32.Point) (float32, float32) {
	return (p.X - v.ox) * v.scale, (p.Y - v.oy) * v.scale
}

func (v *vecOutliner) MoveTo(to f32.Point) {
	x, y := v.pt(to)
	v.r.MoveTo(x, y)
}

func (v *vecOutliner) LineTo(to f32.Point) {
	x, y := v.pt(to)
	v.r.LineTo(x, y)
}

func (v *vecOutliner) CubeTo(c0, c1, to f32.Point) {
	x0, y0 := v.pt(c0)
	x1, y1 := v.pt(c1)
	x2, y2 := v.pt(to)
	v.r.CubeTo(x0, y0, x1, y1, x2, y2)
}

func (v *vecOutliner) Close() {
	v.r.ClosePath()
}

func isOpaque(img image.Image) bool {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			_, _, _, a := img.At(x, y).RGBA()
			if a < 0xffff {
				return false
			}
		}
	}
	return true
}

func mapDOCXFont(fam string) string {
	switch fam {
	case "", "Sans":
		return "Arial"
	case "Serif":
		return "Georgia"
	case "Mono":
		return "Courier New"
	default:
		return fam
	}
}

func hexRGB(c color.NRGBA) string {
	return fmt.Sprintf("%02X%02X%02X", c.R, c.G, c.B)
}

func (b *docxBuilder) contentTypesXML() []byte {
	var buf strings.Builder
	buf.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n")
	buf.WriteString(`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">`)
	buf.WriteString(`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>`)
	buf.WriteString(`<Default Extension="xml" ContentType="application/xml"/>`)
	buf.WriteString(`<Default Extension="png" ContentType="image/png"/>`)
	buf.WriteString(`<Default Extension="jpg" ContentType="image/jpeg"/>`)
	buf.WriteString(`<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>`)
	buf.WriteString(`<Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/>`)
	buf.WriteString(`<Override PartName="/word/numbering.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.numbering+xml"/>`)
	buf.WriteString(`<Override PartName="/word/settings.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.settings+xml"/>`)
	if b.hasHeader() {
		buf.WriteString(`<Override PartName="/word/header1.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.header+xml"/>`)
	}
	if b.opts.PageNumbers {
		buf.WriteString(`<Override PartName="/word/footer1.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.footer+xml"/>`)
	}
	buf.WriteString(`</Types>`)
	return []byte(buf.String())
}

func (b *docxBuilder) settingsXML() []byte {
	var buf strings.Builder
	buf.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n")
	buf.WriteString(`<w:settings xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">`)
	if b.darkBg != "" {
		buf.WriteString(`<w:displayBackgroundShape/>`)
	}
	buf.WriteString(`</w:settings>`)
	return []byte(buf.String())
}

func (b *docxBuilder) documentRelsXML() []byte {
	var buf strings.Builder
	buf.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n")
	buf.WriteString(`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`)
	for _, r := range b.rels {
		mode := ""
		if r.external {
			mode = ` TargetMode="External"`
		}
		fmt.Fprintf(&buf, `<Relationship Id="%s" Type="%s" Target="%s"%s/>`,
			xmlEscape(r.id), xmlEscape(r.typ), xmlEscape(r.target), mode)
	}
	buf.WriteString(`</Relationships>`)
	return []byte(buf.String())
}

func (b *docxBuilder) headerXML() []byte {
	var buf strings.Builder
	buf.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n")
	buf.WriteString(`<w:hdr xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">`)
	buf.WriteString(`<w:p><w:pPr><w:tabs><w:tab w:val="right" w:pos="9360"/></w:tabs></w:pPr>`)
	if b.opts.Header != "" {
		fmt.Fprintf(&buf, `<w:r><w:rPr><w:color w:val="80848C"/><w:sz w:val="18"/></w:rPr><w:t xml:space="preserve">%s</w:t></w:r>`, xmlEscape(b.opts.Header))
	}
	if b.opts.Date != "" {
		buf.WriteString(`<w:r><w:tab/></w:r>`)
		fmt.Fprintf(&buf, `<w:r><w:rPr><w:color w:val="80848C"/><w:sz w:val="18"/></w:rPr><w:t xml:space="preserve">%s</w:t></w:r>`, xmlEscape(b.opts.Date))
	}
	buf.WriteString(`</w:p></w:hdr>`)
	return []byte(buf.String())
}

const docxRootRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>
</Relationships>`

const docxStylesXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
  <w:docDefaults>
    <w:rPrDefault><w:rPr><w:rFonts w:ascii="Arial" w:hAnsi="Arial" w:cs="Arial"/><w:sz w:val="22"/><w:szCs w:val="22"/></w:rPr></w:rPrDefault>
    <w:pPrDefault><w:pPr><w:spacing w:after="120" w:line="276" w:lineRule="auto"/></w:pPr></w:pPrDefault>
  </w:docDefaults>
  <w:style w:type="paragraph" w:default="1" w:styleId="Normal">
    <w:name w:val="Normal"/>
  </w:style>
  <w:style w:type="paragraph" w:styleId="Heading1">
    <w:name w:val="heading 1"/>
    <w:basedOn w:val="Normal"/>
    <w:next w:val="Normal"/>
    <w:pPr><w:keepNext/><w:spacing w:before="240" w:after="120"/></w:pPr>
    <w:rPr><w:b/><w:sz w:val="40"/><w:szCs w:val="40"/></w:rPr>
  </w:style>
  <w:style w:type="paragraph" w:styleId="Heading2">
    <w:name w:val="heading 2"/>
    <w:basedOn w:val="Normal"/>
    <w:next w:val="Normal"/>
    <w:pPr><w:keepNext/><w:spacing w:before="200" w:after="80"/></w:pPr>
    <w:rPr><w:b/><w:sz w:val="30"/><w:szCs w:val="30"/></w:rPr>
  </w:style>
</w:styles>`

const docxNumberingXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:numbering xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
  <w:abstractNum w:abstractNumId="0">
    <w:lvl w:ilvl="0">
      <w:start w:val="1"/>
      <w:numFmt w:val="bullet"/>
      <w:lvlText w:val="•"/>
      <w:lvlJc w:val="left"/>
      <w:pPr><w:ind w:left="720" w:hanging="360"/></w:pPr>
      <w:rPr><w:rFonts w:ascii="Arial" w:hAnsi="Arial" w:hint="default"/></w:rPr>
    </w:lvl>
  </w:abstractNum>
  <w:num w:numId="1">
    <w:abstractNumId w:val="0"/>
  </w:num>
</w:numbering>`

const docxFooterXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:ftr xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
  <w:p><w:pPr><w:jc w:val="center"/></w:pPr>
    <w:fldSimple w:instr="PAGE"/>
  </w:p>
</w:ftr>`
