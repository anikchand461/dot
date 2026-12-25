package document

import (
	"strconv"
	"strings"
	"unicode"
)

// Formatted text boxes. A text box made (or formatted) in dot! is marked
// RichAttr, and its text is read with a few markers, written as people
// write them in chat apps and markdown:
//
//	**bold**   *italic*   ***both***   __underline__
//	~~strikethrough~~   `inline code`   [text](url)
//	- a bullet      (or "* " or "• ")
//	[ ] a task      [x] a task done
//	# a title       ## a subtitle
//
// Stored as plain text, so Xournal++ (and older dot!) show the words with
// their markers and nothing is lost. A text box with WrapAttr wraps its
// lines to that width (pt). Text boxes without RichAttr, from before, are
// shown exactly as written.

const (
	RichAttr       = "inkRich"
	WrapAttr       = "inkWrap"
	UnderlineAttr  = "inkUnderline"
	AlignAttr      = "inkAlign"      // "", "left", "center", "right", "justify"
	LineHeightAttr = "inkLineHeight" // e.g. "1.15", "1.35", "1.5", "1.8"
)

// NormalizeAlign returns one of "left", "center", "right", or "justify".
func NormalizeAlign(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "center", "right", "justify":
		return strings.ToLower(strings.TrimSpace(s))
	default:
		return "left"
	}
}

// IsRich reports whether e is a formatted text box.
func IsRich(e *RawElement) bool { return e != nil && e.Name == "text" && e.Attr(RichAttr) == "1" }

// LineKind is what a line of formatted text starts with.
type LineKind int

const (
	PlainLine LineKind = iota
	BulletLine
	TaskLine     // [ ]
	TaskDoneLine // [x]
	Heading1Line // #
	Heading2Line // ##
	Heading3Line // ###
	QuoteLine    // >
)

// RichSpan is a run of text in one style.
type RichSpan struct {
	Text         string
	Bold, Italic bool
	Underline    bool
	Strike, Code bool
	Link         string
	Color        string  // "#rrggbb" or "#rrggbbaa"; empty inherits box colour
	Font         string  // font family name; empty inherits box font
	Size         float32 // pt; 0 inherits box/line size
}

// RichLine is one line as written (before wrapping): its kind, its text
// in spans, and which line of the source text it is.
type RichLine struct {
	Kind   LineKind
	Indent int
	Spans  []RichSpan
	Src    int
}

// RichSpanPos is a RichSpan and the rune offsets [Start, End) of its
// text in the whole source text.
type RichSpanPos struct {
	RichSpan
	Start, End int
}

// RichLinePos is a RichLine with its span offsets: Start and End are the
// line's rune range (without the newline), Prefix is the rune length of
// its bullet/task marker, and Src is the source line index.
type RichLinePos struct {
	Kind       LineKind
	Indent     int
	Src        int
	Start, End int
	Prefix     int
	Spans      []RichSpanPos
}

// ParseRich reads formatted text into lines.
func ParseRich(text string) []RichLine {
	var out []RichLine
	for i, line := range strings.Split(text, "\n") {
		kind, indent, rest, _ := lineKindIndentPrefix(line)
		out = append(out, RichLine{Kind: kind, Indent: indent, Spans: parseSpans(rest), Src: i})
	}
	return out
}

// ParseRichPos reads formatted text like ParseRich, keeping the rune
// offsets of each line and span so an editor can map carets through the
// hidden markers.
func ParseRichPos(text string) []RichLinePos {
	var out []RichLinePos
	base := 0
	for i, line := range strings.Split(text, "\n") {
		r := []rune(line)
		kind, indent, rest, prefix := lineKindIndentPrefix(line)
		spans := parseSpansPos(rest)
		for j := range spans {
			spans[j].Start += base + prefix
			spans[j].End += base + prefix
		}
		out = append(out, RichLinePos{
			Kind:   kind,
			Indent: indent,
			Src:    i,
			Start:  base,
			End:    base + len(r),
			Prefix: prefix,
			Spans:  spans,
		})
		base += len(r) + 1 // the newline
	}
	return out
}

// ContinueMarker reports the marker a new line inherits when Enter is
// pressed on line: bullets continue as bullets, and tasks (ticked or not)
// start a new open task, and quotes continue as quotes. prefix is the rune
// length of line's own marker.
func ContinueMarker(line string) (marker string, prefix int, ok bool) {
	kind, indent, rest, n := lineKindIndentPrefix(line)
	pad := strings.Repeat("  ", indent)
	switch kind {
	case BulletLine:
		return pad + "- ", n, true
	case TaskLine, TaskDoneLine:
		return pad + "[ ] ", n, true
	case QuoteLine:
		if strings.TrimSpace(rest) == "" {
			return "", n, false
		}
		return "> ", n, true
	}
	return "", 0, false
}

// IndentLine adjusts a list/task line's indentation by delta levels (+1 or -1),
// returning the updated line and the rune-count change.
func IndentLine(line string, delta int) (string, int) {
	kind, indent, _, _ := lineKindIndentPrefix(line)
	if kind != BulletLine && kind != TaskLine && kind != TaskDoneLine {
		return line, 0
	}
	next := indent + delta
	if next < 0 {
		next = 0
	}
	if next > 4 {
		next = 4
	}
	if next == indent {
		return line, 0
	}
	if next > indent {
		add := strings.Repeat("  ", next-indent)
		return add + line, len([]rune(add))
	}
	rem := (indent - next) * 2
	return line[rem:], -rem
}

// HiddenPrefix is the rune length of the marker a line starts with that
// the rich layout hides (a bullet, task or heading marker), or 0 for a
// plain line. An editor uses it to remove a whole marker in one step.
func HiddenPrefix(line string) int {
	_, _, _, n := lineKindIndentPrefix(line)
	return n
}

// lineKind is a line's kind and the text after its marker.
func lineKind(line string) (LineKind, string) {
	kind, _, rest, _ := lineKindIndentPrefix(line)
	return kind, rest
}

// lineKindPrefix is lineKind and the rune length of the marker it took off.
func lineKindPrefix(line string) (LineKind, string, int) {
	kind, _, rest, n := lineKindIndentPrefix(line)
	return kind, rest, n
}

// lineKindIndentPrefix parses optional leading 2-space indentation for list/task
// lines along with the line's kind, remaining text, and hidden marker rune length.
func lineKindIndentPrefix(line string) (LineKind, int, string, int) {
	spaces := 0
	for spaces < len(line) && line[spaces] == ' ' {
		spaces++
	}
	indent := min(4, spaces/2)
	if indent > 0 {
		trimmed := line[indent*2:]
		for _, m := range []struct {
			prefix string
			kind   LineKind
		}{{"[ ] ", TaskLine}, {"[x] ", TaskDoneLine}, {"[X] ", TaskDoneLine}, {"- ", BulletLine}, {"* ", BulletLine}, {"• ", BulletLine}} {
			if strings.HasPrefix(trimmed, m.prefix) {
				return m.kind, indent, trimmed[len(m.prefix):], indent*2 + len([]rune(m.prefix))
			}
		}
		if trimmed == "[ ]" {
			return TaskLine, indent, "", indent*2 + 3
		}
		if trimmed == "[x]" || trimmed == "[X]" {
			return TaskDoneLine, indent, "", indent*2 + 3
		}
	}
	for _, m := range []struct {
		prefix string
		kind   LineKind
	}{{"### ", Heading3Line}, {"## ", Heading2Line}, {"# ", Heading1Line}, {"> ", QuoteLine}, {"[ ] ", TaskLine}, {"[x] ", TaskDoneLine}, {"[X] ", TaskDoneLine}, {"- ", BulletLine}, {"* ", BulletLine}, {"• ", BulletLine}} {
		if strings.HasPrefix(line, m.prefix) {
			return m.kind, 0, line[len(m.prefix):], len([]rune(m.prefix))
		}
	}
	if line == "[ ]" {
		return TaskLine, 0, "", 3
	}
	if line == "[x]" || line == "[X]" {
		return TaskDoneLine, 0, "", 3
	}
	if line == ">" {
		return QuoteLine, 0, "", 1
	}
	return PlainLine, 0, line, 0
}

// parseSpans splits a line at its * and ** markers. A marker opens only
// at the start of a word and closes only at the end of one, so 2*3*4 and
// a lone * stay as they are.
func parseSpans(s string) []RichSpan {
	pos := parseSpansPos(s)
	if len(pos) == 0 {
		return nil
	}
	out := make([]RichSpan, len(pos))
	for i, p := range pos {
		out[i] = p.RichSpan
	}
	return out
}

// parseSpansPos is parseSpans recording the rune offsets of each span in s.
func parseSpansPos(s string) []RichSpanPos {
	r := []rune(s)
	var out []RichSpanPos
	parseRange(r, 0, len(r), richState{}, "", &out)
	return out
}

// richState is the inline style open at a point while parsing.
type richState struct {
	bold, italic, underline, strike bool
	color, font                     string
	size                            float32
}

// parseRange parses r[start:end] into spans, appending them to out. link is
// non-empty when the range is a link's label.
func parseRange(r []rune, start, end int, st richState, link string, out *[]RichSpanPos) {
	var cur strings.Builder
	curStart := start
	flush := func(at int) {
		if cur.Len() > 0 {
			*out = append(*out, RichSpanPos{
				RichSpan: RichSpan{
					Text: cur.String(), Bold: st.bold, Italic: st.italic,
					Underline: st.underline, Strike: st.strike, Link: link,
					Color: st.color, Font: st.font, Size: st.size,
				},
				Start: curStart, End: at,
			})
			cur.Reset()
		}
	}
	write := func(i int) {
		if cur.Len() == 0 {
			curStart = i
		}
		cur.WriteRune(r[i])
	}
	wordChar := func(i int) bool { // a letter or digit, as in 2*3*4 and x*y*z
		if i < start || i >= end {
			return false
		}
		c := r[i]
		return unicode.IsLetter(c) || unicode.IsDigit(c) || unicode.IsMark(c)
	}
	runLen := func(i int, c rune) int {
		n := 0
		for i+n < end && r[i+n] == c {
			n++
		}
		return n
	}
	// canOpen reports whether n markers at pos may open emphasis: after a
	// word boundary and before a non-space (punctuation and markers are fine).
	canOpen := func(pos, n int) bool {
		if pos < start || pos+n >= end || wordChar(pos-1) || unicode.IsSpace(r[pos+n]) {
			return false
		}
		return true
	}
	// hasClose reports whether a run of at least n c markers that can close
	// follows the opening markers at pos.
	hasClose := func(pos, n int, c rune) bool {
		j := pos + n
		for j < end && r[j] == c { // the rest of this marker run isn't content
			j++
		}
		for j < end {
			if r[j] == c {
				run := runLen(j, c)
				if run >= n && j > start && !unicode.IsSpace(r[j-1]) {
					return true
				}
				j += run
				continue
			}
			j++
		}
		return false
	}
	canClose := func(pos int) bool {
		return pos > start && !unicode.IsSpace(r[pos-1])
	}

	for i := start; i < end; {
		switch r[i] {
		case '`':
			n := runLen(i, '`')
			close := -1
			for j := i + n; j < end; {
				if r[j] == '`' {
					run := runLen(j, '`')
					if run == n {
						close = j
						break
					}
					j += run
					continue
				}
				j++
			}
			if close >= 0 {
				cs, ce := i+n, close
				if ce-cs >= 2 && r[cs] == ' ' && r[ce-1] == ' ' && !allSpace(r[cs:ce]) {
					cs, ce = cs+1, ce-1 // CommonMark's padding spaces
				}
				if ce > cs {
					flush(i)
					*out = append(*out, RichSpanPos{
						RichSpan: RichSpan{
							Text: string(r[cs:ce]), Bold: st.bold, Italic: st.italic,
							Underline: st.underline, Strike: st.strike, Code: true, Link: link,
							Color: st.color, Font: st.font, Size: st.size,
						},
						Start: cs, End: ce,
					})
					i = close + n
					continue
				}
			}
			for k := 0; k < n; k++ {
				write(i + k)
			}
			i += n
		case '{':
			if innerStart, innerEnd, nextIdx, nextSt, ok := parseStyleTag(r, i, end, st); ok {
				flush(i)
				parseRange(r, innerStart, innerEnd, nextSt, link, out)
				i = nextIdx
				continue
			}
			write(i)
			i++
		case '[':
			if link == "" {
				if labelEnd, url, close, ok := linkAt(r, i, end); ok && strings.TrimSpace(string(r[i+1:labelEnd])) != "" {
					var temp []RichSpanPos
					parseRange(r, i+1, labelEnd, st, url, &temp)
					if len(temp) > 0 {
						flush(i)
						*out = append(*out, temp...)
						i = close + 1
						continue
					}
				}
			}
			write(i)
			i++
		case '_':
			L := runLen(i, '_')
			consumed := 0
			for consumed < L {
				pos, rem := i+consumed, L-consumed
				closeOK := canClose(pos)
				switch {
				case st.underline && rem >= 2 && closeOK:
					flush(pos)
					st.underline = false
					consumed += 2
				case !st.underline && rem >= 2 && canOpen(pos, 2) && hasClose(pos, 2, '_'):
					flush(pos)
					st.underline = true
					consumed += 2
				default:
					write(pos)
					consumed++
				}
			}
			i += L
		case '*':
			L := runLen(i, '*')
			consumed := 0
			for consumed < L {
				pos, rem := i+consumed, L-consumed
				closeOK := canClose(pos)
				switch {
				case st.bold && st.italic && rem >= 3 && closeOK:
					flush(pos)
					st.bold, st.italic = false, false
					consumed += 3
				case st.bold && rem >= 2 && closeOK:
					flush(pos)
					st.bold = false
					consumed += 2
				case st.italic && rem >= 1 && closeOK:
					flush(pos)
					st.italic = false
					consumed++
				case !st.bold && !st.italic && rem >= 3 && canOpen(pos, 3) && hasClose(pos, 3, '*'):
					flush(pos)
					st.bold, st.italic = true, true
					consumed += 3
				case !st.bold && rem >= 2 && canOpen(pos, 2) && hasClose(pos, 2, '*'):
					flush(pos)
					st.bold = true
					consumed += 2
				case !st.italic && rem >= 1 && canOpen(pos, 1) && hasClose(pos, 1, '*'):
					flush(pos)
					st.italic = true
					consumed++
				default:
					write(pos)
					consumed++
				}
			}
			i += L
		case '~':
			L := runLen(i, '~')
			consumed := 0
			for consumed < L {
				pos, rem := i+consumed, L-consumed
				closeOK := canClose(pos)
				switch {
				case st.strike && rem >= 2 && closeOK:
					flush(pos)
					st.strike = false
					consumed += 2
				case !st.strike && rem >= 2 && canOpen(pos, 2) && hasClose(pos, 2, '~'):
					flush(pos)
					st.strike = true
					consumed += 2
				default:
					write(pos)
					consumed++
				}
			}
			i += L
		default:
			write(i)
			i++
		}
	}
	flush(end)
}

// allSpace reports whether rs are all spaces.
func allSpace(rs []rune) bool {
	for _, r := range rs {
		if r != ' ' {
			return false
		}
	}
	return true
}

// linkAt finds a [label](url) link starting at i: the index of its ], its
// URL and the index of its closing ). Destinations may contain balanced
// parentheses.
func linkAt(r []rune, i, end int) (labelEnd int, url string, close int, ok bool) {
	depth := 0
	j := i + 1
	for ; j < end; j++ {
		switch r[j] {
		case '[':
			depth++
		case ']':
			if depth == 0 {
				goto labelFound
			}
			depth--
		}
	}
	return 0, "", 0, false
labelFound:
	if j+1 >= end || r[j+1] != '(' {
		return 0, "", 0, false
	}
	paren := 1
	for k := j + 2; k < end; k++ {
		switch r[k] {
		case '(':
			paren++
		case ')':
			paren--
			if paren == 0 {
				u := strings.TrimSpace(string(r[j+2 : k]))
				if u == "" {
					return 0, "", 0, false
				}
				return j, u, k, true
			}
		}
	}
	return 0, "", 0, false
}

// ToggleTask ticks the task on source line i of text, or unticks it.
func ToggleTask(text string, i int) string {
	lines := strings.Split(text, "\n")
	if i < 0 || i >= len(lines) {
		return text
	}
	switch kind, rest := lineKind(lines[i]); kind {
	case TaskLine:
		lines[i] = "[x] " + rest
	case TaskDoneLine:
		lines[i] = "[ ] " + rest
	}
	return strings.Join(lines, "\n")
}

// RichSize, set by the canvas, measures a formatted text box (wrapping
// needs the fonts, which this package doesn't have).
var RichSize func(e *RawElement) (w, h float32)

// parseStyleTag parses an inline style tag at r[i]: {c:#hex}...{/c},
// {f:Family}...{/f}, or {s:Size}...{/s}.
func parseStyleTag(r []rune, i, end int, st richState) (innerStart, innerEnd, nextIdx int, nextSt richState, ok bool) {
	if i+4 >= end || r[i] != '{' || r[i+2] != ':' {
		return 0, 0, 0, st, false
	}
	tag := r[i+1]
	if tag != 'c' && tag != 'f' && tag != 's' {
		return 0, 0, 0, st, false
	}
	closeBrace := -1
	for j := i + 3; j < end; j++ {
		if r[j] == '}' {
			closeBrace = j
			break
		}
		if r[j] == '{' || r[j] == '\n' {
			return 0, 0, 0, st, false
		}
	}
	if closeBrace < 0 {
		return 0, 0, 0, st, false
	}
	val := strings.TrimSpace(string(r[i+3 : closeBrace]))
	if val == "" {
		return 0, 0, 0, st, false
	}
	nextSt = st
	switch tag {
	case 'c':
		if _, ok := ParseColor(val); !ok {
			return 0, 0, 0, st, false
		}
		nextSt.color = val
	case 'f':
		nextSt.font = val
	case 's':
		v, err := strconv.ParseFloat(val, 32)
		if err != nil || v <= 0 {
			return 0, 0, 0, st, false
		}
		nextSt.size = float32(v)
	}
	closeTag := "{/" + string(tag) + "}"
	openPrefix := "{" + string(tag) + ":"
	depth := 1
	for j := closeBrace + 1; j+4 <= end; j++ {
		if r[j] == '{' {
			if j+4 <= end && string(r[j:j+4]) == closeTag {
				depth--
				if depth == 0 {
					return closeBrace + 1, j, j + 4, nextSt, true
				}
				j += 3
				continue
			}
			if j+3 <= end && string(r[j:j+3]) == openPrefix {
				depth++
			}
		}
	}
	return 0, 0, 0, st, false
}
