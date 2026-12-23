package document

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"path/filepath"
	"strconv"
	"strings"

	"gioui.org/f32"
)

// IsDOCX reports whether path is a Word / Google Docs .docx file.
func IsDOCX(path string) bool {
	return strings.EqualFold(filepath.Ext(path), ".docx")
}

// LoadDOCX parses a .docx zip archive into an editable Document.
func LoadDOCX(data []byte) (*Document, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("open docx: %w", err)
	}
	files := make(map[string]*zip.File, len(zr.File))
	for _, f := range zr.File {
		files[f.Name] = f
	}
	docFile, ok := files["word/document.xml"]
	if !ok {
		return nil, fmt.Errorf("invalid docx: missing word/document.xml")
	}

	readEntry := func(f *zip.File) ([]byte, error) {
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer rc.Close()
		return io.ReadAll(rc)
	}

	docBytes, err := readEntry(docFile)
	if err != nil {
		return nil, err
	}

	rels := map[string]docxRelEntry{}
	if rf, ok := files["word/_rels/document.xml.rels"]; ok {
		if rb, err := readEntry(rf); err == nil {
			rels = parseDOCXRels(rb)
		}
	}

	loader := &docxLoader{
		files:  files,
		rels:   rels,
		pageW:  595.28,
		pageH:  841.89,
		margL:  36,
		margR:  36,
		margT:  36,
		margB:  36,
		bgCol:  White,
		readFn: readEntry,
	}
	return loader.parse(docBytes)
}

type docxRelEntry struct {
	typ    string
	target string
}

func parseDOCXRels(data []byte) map[string]docxRelEntry {
	out := map[string]docxRelEntry{}
	dec := xml.NewDecoder(bytes.NewReader(data))
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		if se, ok := tok.(xml.StartElement); ok && se.Name.Local == "Relationship" {
			id := attrVal(se, "Id")
			if id != "" {
				out[id] = docxRelEntry{
					typ:    attrVal(se, "Type"),
					target: attrVal(se, "Target"),
				}
			}
		}
	}
	return out
}

type docxLoader struct {
	files  map[string]*zip.File
	rels   map[string]docxRelEntry
	readFn func(*zip.File) ([]byte, error)

	pageW, pageH               float32
	margL, margR, margT, margB float32
	bgCol                      color.NRGBA
	pages                      []*Page
	curY                       float32
}

func (l *docxLoader) newPage() *Page {
	p := &Page{
		Width:  l.pageW,
		Height: l.pageH,
		Background: Background{
			Type:  "solid",
			Color: l.bgCol,
			Style: StylePlain,
		},
		Layers: []*Layer{{Name: "Layer 1"}},
	}
	l.pages = append(l.pages, p)
	l.curY = l.margT
	return p
}

func (l *docxLoader) currentPage() *Page {
	if len(l.pages) == 0 {
		return l.newPage()
	}
	return l.pages[len(l.pages)-1]
}

func (l *docxLoader) contentWidth() float32 {
	return max(120, l.pageW-l.margL-l.margR)
}

func (l *docxLoader) parse(docBytes []byte) (*Document, error) {
	root, err := parseXMLTree(docBytes)
	if err != nil {
		return nil, fmt.Errorf("parse document.xml: %w", err)
	}

	// Read document-level background and section page size/margins first.
	if bg := root.find("background"); bg != nil {
		if c, ok := parseHexColor(bg.attr("color")); ok {
			l.bgCol = c
		}
	}
	body := root.find("body")
	if body == nil {
		return nil, fmt.Errorf("invalid docx: missing body")
	}
	if sect := body.find("sectPr"); sect != nil {
		l.applySectPr(sect)
	}

	l.newPage()
	for _, ch := range body.children {
		switch ch.name {
		case "p":
			l.processParagraph(ch)
		case "tbl":
			l.processTable(ch)
		}
	}

	if len(l.pages) == 0 {
		l.newPage()
	}
	return &Document{Pages: l.pages}, nil
}

func (l *docxLoader) applySectPr(sect *xmlNode) {
	if sz := sect.find("pgSz"); sz != nil {
		if w, ok := parseTwips(sz.attr("w")); ok && w > 50 {
			l.pageW = w
		}
		if h, ok := parseTwips(sz.attr("h")); ok && h > 50 {
			l.pageH = h
		}
	}
	if mar := sect.find("pgMar"); mar != nil {
		if v, ok := parseTwips(mar.attr("left")); ok && v >= 0 {
			l.margL = v
		}
		if v, ok := parseTwips(mar.attr("right")); ok && v >= 0 {
			l.margR = v
		}
		if v, ok := parseTwips(mar.attr("top")); ok && v >= 0 {
			l.margT = v
		}
		if v, ok := parseTwips(mar.attr("bottom")); ok && v >= 0 {
			l.margB = v
		}
	}
}

func (l *docxLoader) processParagraph(p *xmlNode) {
	var prefix string
	var defaultSize float32 = 12
	if pPr := p.find("pPr"); pPr != nil {
		if st := pPr.find("pStyle"); st != nil {
			switch strings.ToLower(st.attr("val")) {
			case "heading1", "title":
				prefix = "# "
				defaultSize = 18
			case "heading2", "subtitle":
				prefix = "## "
				defaultSize = 15
			}
		}
		if prefix == "" && pPr.find("numPr") != nil {
			prefix = "- "
		}
	}

	var sb strings.Builder
	sb.WriteString(prefix)
	hasText := false
	hasPageBreak := false
	fontFam := "Sans"
	textSize := defaultSize
	textColor := Black
	if IsDark(l.bgCol) {
		textColor = White
	}
	gotStyle := false

	appendRun := func(r *xmlNode, linkURL string) {
		var rBuf strings.Builder
		bold, italic, underline, strike, code := false, false, false, false, false
		rSize := defaultSize
		rCol := textColor
		rFont := fontFam

		if rPr := r.find("rPr"); rPr != nil {
			bold = rPrBool(rPr, "b")
			italic = rPrBool(rPr, "i")
			if u := rPr.find("u"); u != nil {
				v := strings.ToLower(u.attr("val"))
				underline = v != "none" && v != "0" && v != "false"
			}
			strike = rPrBool(rPr, "strike") || rPrBool(rPr, "dstrike")
			if rf := rPr.find("rFonts"); rf != nil {
				f := rf.attr("ascii")
				if f == "" {
					f = rf.attr("hAnsi")
				}
				if f != "" {
					rFont = mapFromDOCXFont(f)
					if rFont == "Mono" {
						code = true
					}
				}
			}
			if rPr.find("shd") != nil {
				code = true
			}
			if sz := rPr.find("sz"); sz != nil {
				if v, err := strconv.ParseFloat(sz.attr("val"), 32); err == nil && v > 0 {
					rSize = float32(v) / 2
				}
			}
			if col := rPr.find("color"); col != nil {
				if c, ok := parseHexColor(col.attr("val")); ok {
					rCol = c
				}
			}
		}

		for _, ch := range r.children {
			switch ch.name {
			case "t":
				rBuf.WriteString(ch.text)
			case "tab":
				rBuf.WriteString("    ")
			case "br":
				if ch.attr("type") == "page" {
					hasPageBreak = true
				} else {
					rBuf.WriteByte('\n')
				}
			case "drawing", "pict":
				l.flushTextParagraph(&sb, hasText, fontFam, textSize, textColor)
				sb.Reset()
				hasText = false
				l.processDrawing(ch)
			}
		}

		txt := rBuf.String()
		if txt == "" {
			return
		}
		if !gotStyle {
			fontFam, textSize, textColor = rFont, rSize, rCol
			gotStyle = true
		}
		hasText = true

		if linkURL != "" {
			sb.WriteByte('[')
			sb.WriteString(txt)
			sb.WriteString("](")
			sb.WriteString(linkURL)
			sb.WriteByte(')')
			return
		}

		if code && !strings.Contains(txt, "`") {
			sb.WriteByte('`')
			sb.WriteString(txt)
			sb.WriteByte('`')
			return
		}
		sb.WriteString(wrapRichMarkers(txt, bold, italic, underline, strike))
	}

	for _, ch := range p.children {
		switch ch.name {
		case "r":
			appendRun(ch, "")
		case "hyperlink":
			url := ""
			if rid := ch.attr("id"); rid != "" {
				if rel, ok := l.rels[rid]; ok {
					url = rel.target
				}
			}
			for _, sub := range ch.children {
				if sub.name == "r" {
					appendRun(sub, url)
				}
			}
		}
	}

	if hasText {
		l.flushTextParagraph(&sb, true, fontFam, textSize, textColor)
	} else if !hasPageBreak {
		// Empty paragraph: small vertical spacing.
		l.curY += textSize * 0.75
	}

	if hasPageBreak {
		l.newPage()
	}
}

func (l *docxLoader) flushTextParagraph(sb *strings.Builder, hasText bool, fontFam string, size float32, col color.NRGBA) {
	if !hasText {
		return
	}
	txt := sb.String()
	if txt == "" {
		return
	}
	wrapW := l.contentWidth()
	estH := estimateRichHeight(txt, size, wrapW)
	if l.curY > l.margT && l.curY+estH > l.pageH-l.margB {
		l.newPage()
	}

	el := NewText(f32.Pt(l.margL, l.curY), size, col, txt)
	el.SetAttr("font", fontFam)
	el.SetAttr(RichAttr, "1")
	el.SetAttr(WrapAttr, FormatNum(wrapW))
	l.currentPage().TopLayer().Items = append(l.currentPage().TopLayer().Items, el)
	l.curY += estH + size*0.45
}

func (l *docxLoader) processDrawing(node *xmlNode) {
	blip := node.find("blip")
	if blip == nil {
		return
	}
	rid := blip.attr("embed")
	if rid == "" {
		return
	}
	rel, ok := l.rels[rid]
	if !ok || rel.target == "" {
		return
	}
	zipPath := "word/" + strings.TrimPrefix(rel.target, "/")
	zf, ok := l.files[zipPath]
	if !ok {
		return
	}
	raw, err := l.readFn(zf)
	if err != nil {
		return
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return
	}

	w, h := float32(cfg.Width), float32(cfg.Height)
	if ext := node.find("extent"); ext != nil {
		if cx, err := strconv.ParseFloat(ext.attr("cx"), 64); err == nil && cx > 0 {
			w = float32(cx / 12700.0)
		}
		if cy, err := strconv.ParseFloat(ext.attr("cy"), 64); err == nil && cy > 0 {
			h = float32(cy / 12700.0)
		}
	}
	maxW := l.contentWidth()
	if w > maxW {
		h = h * (maxW / w)
		w = maxW
	}
	if l.curY > l.margT && l.curY+h > l.pageH-l.margB {
		l.newPage()
	}

	el := &RawElement{Name: "image", Inner: base64.StdEncoding.EncodeToString(raw)}
	el.SetAttr("left", FormatNum(l.margL))
	el.SetAttr("top", FormatNum(l.curY))
	el.SetAttr("right", FormatNum(l.margL+w))
	el.SetAttr("bottom", FormatNum(l.curY+h))
	l.currentPage().TopLayer().Items = append(l.currentPage().TopLayer().Items, el)
	l.curY += h + 10
}

func (l *docxLoader) processTable(tbl *xmlNode) {
	for _, tr := range tbl.children {
		if tr.name != "tr" {
			continue
		}
		var cells []string
		for _, tc := range tr.children {
			if tc.name != "tc" {
				continue
			}
			var cellParts []string
			for _, p := range tc.children {
				if p.name == "p" {
					if t := collectPlainText(p); t != "" {
						cellParts = append(cellParts, t)
					}
				}
			}
			cells = append(cells, strings.Join(cellParts, " "))
		}
		line := strings.TrimSpace(strings.Join(cells, "  |  "))
		if line != "" {
			var sb strings.Builder
			sb.WriteString(line)
			col := Black
			if IsDark(l.bgCol) {
				col = White
			}
			l.flushTextParagraph(&sb, true, "Sans", 11, col)
		}
	}
}

func collectPlainText(n *xmlNode) string {
	var sb strings.Builder
	var walk func(*xmlNode)
	walk = func(cur *xmlNode) {
		switch cur.name {
		case "t":
			sb.WriteString(cur.text)
		case "tab":
			sb.WriteByte(' ')
		}
		for _, ch := range cur.children {
			walk(ch)
		}
	}
	walk(n)
	return strings.TrimSpace(sb.String())
}

func wrapRichMarkers(txt string, bold, italic, underline, strike bool) string {
	// Keep leading/trailing whitespace outside markers so ParseRich recognizes them.
	trimmed := strings.TrimSpace(txt)
	if trimmed == "" || (!bold && !italic && !underline && !strike) {
		return txt
	}
	lead := txt[:strings.Index(txt, trimmed)]
	trail := txt[strings.Index(txt, trimmed)+len(trimmed):]
	out := trimmed
	if bold && italic {
		out = "***" + out + "***"
	} else if bold {
		out = "**" + out + "**"
	} else if italic {
		out = "*" + out + "*"
	}
	if underline {
		out = "__" + out + "__"
	}
	if strike {
		out = "~~" + out + "~~"
	}
	return lead + out + trail
}

func estimateRichHeight(txt string, size, wrapW float32) float32 {
	lines := strings.Split(txt, "\n")
	total := 0
	charsPerLine := max(10, int(wrapW/(size*0.55)))
	for _, ln := range lines {
		n := len([]rune(ln))
		total += max(1, (n+charsPerLine-1)/charsPerLine)
	}
	return float32(total) * size * 1.35
}

func mapFromDOCXFont(f string) string {
	fl := strings.ToLower(strings.TrimSpace(f))
	switch {
	case fl == "arial" || fl == "calibri" || fl == "helvetica" || fl == "sans" || strings.Contains(fl, "sans"):
		return "Sans"
	case fl == "georgia" || fl == "times new roman" || fl == "times" || strings.Contains(fl, "serif"):
		return "Serif"
	case strings.Contains(fl, "courier") || strings.Contains(fl, "consolas") || strings.Contains(fl, "mono"):
		return "Mono"
	default:
		return f
	}
}

func parseTwips(s string) (float32, bool) {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return 0, false
	}
	return float32(v / 20.0), true
}

func parseHexColor(s string) (color.NRGBA, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) != 6 || strings.EqualFold(s, "auto") {
		return color.NRGBA{}, false
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return color.NRGBA{}, false
	}
	return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 255}, true
}

func rPrBool(rPr *xmlNode, tag string) bool {
	n := rPr.find(tag)
	if n == nil {
		return false
	}
	v := strings.ToLower(n.attr("val"))
	return v != "0" && v != "false"
}

func attrVal(se xml.StartElement, local string) string {
	for _, a := range se.Attr {
		if a.Name.Local == local {
			return a.Value
		}
	}
	return ""
}

type xmlNode struct {
	name     string
	attrs    []xml.Attr
	text     string
	children []*xmlNode
}

func (n *xmlNode) attr(local string) string {
	for _, a := range n.attrs {
		if a.Name.Local == local {
			return a.Value
		}
	}
	return ""
}

func (n *xmlNode) find(local string) *xmlNode {
	for _, ch := range n.children {
		if ch.name == local {
			return ch
		}
		if sub := ch.find(local); sub != nil {
			return sub
		}
	}
	return nil
}

func parseXMLTree(data []byte) (*xmlNode, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	var stack []*xmlNode
	var root *xmlNode
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			node := &xmlNode{name: t.Name.Local, attrs: t.Attr}
			if len(stack) > 0 {
				parent := stack[len(stack)-1]
				parent.children = append(parent.children, node)
			} else {
				root = node
			}
			stack = append(stack, node)
		case xml.EndElement:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		case xml.CharData:
			if len(stack) > 0 {
				stack[len(stack)-1].text += string(t)
			}
		}
	}
	if root == nil {
		return nil, fmt.Errorf("empty xml")
	}
	return root, nil
}
