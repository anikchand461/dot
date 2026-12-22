package ui

import (
	"fmt"
	"image"
	"image/color"
	"io"
	"math"
	"strconv"
	"strings"
	"time"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/io/clipboard"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"dot/internal/canvas"
	"dot/internal/plot"
	"dot/internal/stats"
)

// ---- floating TI / Casio-style scientific calculator ----

type calcTab int

const (
	calcTabSci calcTab = iota
	calcTabSolve
	calcTabStats
	calcTabUnits
	calcTabBaseN
	calcTabConst
)

type calcNumFmt int

const (
	fmtNorm calcNumFmt = iota
	fmtSci
	fmtEng
)

func (f calcNumFmt) String() string {
	switch f {
	case fmtSci:
		return "SCI"
	case fmtEng:
		return "ENG"
	default:
		return "NORM"
	}
}

type calcHistItem struct {
	expr   string
	result string
	val    float64
	click  widget.Clickable
}

type calcKeyKind int

const (
	ckNum calcKeyKind = iota
	ckOp
	ckSci
	ckEq
	ckDanger
	ckClear
	ckGold
)

type calcKeyDef struct {
	label, altLabel string
	ins, altIns     string
	kind            calcKeyKind
}

type physConst struct {
	sym, name, val string
}

var physConstants = []physConst{
	{"c", "Speed of light (m/s)", "299792458"},
	{"g", "Standard gravity (m/s²)", "9.80665"},
	{"G", "Gravitational (N·m²/kg²)", "6.6743e-11"},
	{"h", "Planck constant (J·s)", "6.62607015e-34"},
	{"Nₐ", "Avogadro (mol⁻¹)", "6.02214076e23"},
	{"k_B", "Boltzmann (J/K)", "1.380649e-23"},
	{"R", "Gas constant (J/(mol·K))", "8.314462618"},
	{"qₑ", "Elementary charge (C)", "1.602176634e-19"},
	{"mₑ", "Electron mass (kg)", "9.1093837e-31"},
	{"ε₀", "Vacuum permittivity", "8.854187817e-12"},
	{"φ", "Golden ratio", "1.6180339887"},
}

type calcState struct {
	on        bool
	minimized bool
	tab       calcTab

	// Scientific Calc tab
	ed         widget.Editor
	angle      plot.AngleMode
	second     bool
	fracMode   bool
	numFmt     calcNumFmt
	ans        float64
	hasAns     bool
	mem        float64
	hasMem     bool
	result     string
	lastVal    float64
	hasVal     bool
	errMsg     string
	justEvaled bool
	history    []*calcHistItem
	copiedAt   time.Time

	// Solve tab: 0 = Quadratic, 1 = 2x2 Linear, 2 = General f(x)=0
	solveMode  int
	solveTab   [3]widget.Clickable
	solveA     widget.Editor
	solveB     widget.Editor
	solveC     widget.Editor
	solveA2    widget.Editor
	solveB2    widget.Editor
	solveC2    widget.Editor
	solveEq    widget.Editor
	solveGuess widget.Editor
	solveOut   string
	solveErr   string
	solveRun   widget.Clickable

	// Stats tab
	statsEd  widget.Editor
	statsRes plot.StatsResult
	statsHas bool
	statsErr string

	// Units tab
	unitCatIdx int
	unitFrom   int
	unitTo     int
	unitEd     widget.Editor
	unitOut    string
	unitCatClk [11]widget.Clickable
	unitFrClk  [12]widget.Clickable
	unitToClk  [12]widget.Clickable
	unitSwap   widget.Clickable

	// Base-N tab
	baseMode   int // 16, 10, 8, 2
	baseEd     widget.Editor
	baseVal    int64
	baseHasVal bool
	baseErr    string
	baseTabClk [4]widget.Clickable
	baseRowClk [4]widget.Clickable
	baseBtnClk [31]widget.Clickable

	// Constants tab
	constClk [11]widget.Clickable

	// Floating window position, size step, animations, and drag state
	sizeStep        int // 0=0.86x, 1=1.00x (default), 2=1.15x, 3=1.30x
	sizeInited      bool
	scaleCur        float32
	scaleAt         time.Time
	evalPulse       bool
	evalAt          time.Time
	lastSize        image.Point
	pos, laidOutPos image.Point
	positioned      bool
	dragging        bool
	dragStart       f32.Point
	dragOrig        image.Point
	dragTag         int

	dockBtn     widget.Clickable
	sizeDownBtn widget.Clickable
	sizeUpBtn   widget.Clickable
	minBtn      widget.Clickable
	closeBtn    widget.Clickable
	tabClicks   [6]widget.Clickable
	angleBtn    widget.Clickable
	secondBtn   widget.Clickable
	fracBtn     widget.Clickable
	fmtBtn      widget.Clickable
	mcBtn       widget.Clickable
	mrBtn       widget.Clickable
	mPlusBtn    widget.Clickable
	copyBtn     widget.Clickable
	resultCopy  widget.Clickable
	insertBtn   widget.Clickable
	clearHist   widget.Clickable
	sciClicks   [30]widget.Clickable
	mainClicks  [20]widget.Clickable
}

func (s *calcState) editors() []*widget.Editor {
	return []*widget.Editor{
		&s.ed, &s.solveA, &s.solveB, &s.solveC, &s.solveA2, &s.solveB2, &s.solveC2,
		&s.solveEq, &s.solveGuess, &s.statsEd, &s.unitEd, &s.baseEd,
	}
}

func (s *calcState) focusedEditor(gtx C) *widget.Editor {
	if !s.on || s.minimized {
		return nil
	}
	for _, e := range s.editors() {
		if gtx.Source.Focused(e) {
			return e
		}
	}
	return nil
}

var calcSciKeys = [30]calcKeyDef{
	// Row 1: powers, roots, logs
	{"x²", "x³", "@sq", "@cb", ckSci},
	{"√", "∛", "√(", "∛(", ckSci},
	{"xʸ", "ʸ√x", "^", " nroot ", ckSci},
	{"10ˣ", "2ˣ", "10^", "2^", ckSci},
	{"log", "log₂", "log(", "log2(", ckSci},
	{"ln", "eˣ", "ln(", "exp(", ckSci},
	// Row 2: trig & hyperbolic
	{"sin", "sin⁻¹", "sin(", "asin(", ckSci},
	{"cos", "cos⁻¹", "cos(", "acos(", ckSci},
	{"tan", "tan⁻¹", "tan(", "atan(", ckSci},
	{"sinh", "sinh⁻¹", "sinh(", "asinh(", ckSci},
	{"cosh", "cosh⁻¹", "cosh(", "acosh(", ckSci},
	{"tanh", "tanh⁻¹", "tanh(", "atanh(", ckSci},
	// Row 3: calculus, combinatorics, discrete math
	{"d/dx", "Σ", "deriv(", "sum(", ckSci},
	{"∫", "Π", "integ(", "prod(", ckSci},
	{"nCr", "nPr", " nCr ", " nPr ", ckSci},
	{"n!", "|x|", "!", "abs(", ckSci},
	{"gcd", "lcm", "gcd(", "lcm(", ckSci},
	{"mod", "logb", " mod ", "logb(", ckSci},
	// Row 4: rounding, variables, reciprocal
	{"1/x", "rand", "@inv", "rand()", ckSci},
	{"floor", "ceil", "floor(", "ceil(", ckSci},
	{"round", "hypot", "round(", "hypot(", ckSci},
	{"x", "k", "x", "k", ckSci},
	{",", "min", ", ", "min(", ckSci},
	{"◀", "▶", "@left", "@right", ckSci},
	// Row 5: grouping, constants, scientific notation
	{"(", "|", "(", "|", ckSci},
	{")", "%", ")", "%", ckSci},
	{"π", "τ", "π", "tau", ckSci},
	{"e", "M", "e", "M", ckSci},
	{"EE", "max", "e", "max(", ckSci},
	{"Home", "End", "@home", "@end", ckSci},
}

var calcMainKeys = [20]calcKeyDef{
	{"7", "7", "7", "7", ckNum},
	{"8", "8", "8", "8", ckNum},
	{"9", "9", "9", "9", ckNum},
	{"DEL", "DEL", "@del", "@del", ckClear},
	{"AC", "AC", "@ac", "@ac", ckDanger},
	{"4", "4", "4", "4", ckNum},
	{"5", "5", "5", "5", ckNum},
	{"6", "6", "6", "6", ckNum},
	{"×", "×", "×", "×", ckOp},
	{"÷", "÷", "÷", "÷", ckOp},
	{"1", "1", "1", "1", ckNum},
	{"2", "2", "2", "2", ckNum},
	{"3", "3", "3", "3", ckNum},
	{"+", "+", "+", "+", ckOp},
	{"−", "−", "−", "−", ckOp},
	{"0", "0", "0", "0", ckNum},
	{".", ".", ".", ".", ckNum},
	{"(-)", "%", "@neg", "%", ckNum},
	{"Ans", "M", "Ans", "M", ckSci},
	{"=", "=", "@eq", "@eq", ckEq},
}

type baseKeyDef struct {
	label string
	ins   string
	kind  calcKeyKind
	min   int
}

var calcBaseKeys = [28]baseKeyDef{
	{"A", "A", ckSci, 16}, {"B", "B", ckSci, 16}, {"C", "C", ckSci, 16}, {"D", "D", ckSci, 16}, {"E", "E", ckSci, 16}, {"F", "F", ckSci, 16}, {"NOT", "~", ckOp, 2},
	{"AND", " AND ", ckOp, 2}, {"OR", " OR ", ckOp, 2}, {"XOR", " XOR ", ckOp, 2}, {"<<", "<<", ckOp, 2}, {">>", ">>", ckOp, 2}, {"(", "(", ckSci, 2}, {")", ")", ckSci, 2},
	{"7", "7", ckNum, 8}, {"8", "8", ckNum, 10}, {"9", "9", ckNum, 10}, {"×", "*", ckOp, 2}, {"÷", "/", ckOp, 2}, {"DEL", "@del", ckClear, 2}, {"AC", "@ac", ckDanger, 2},
	{"4", "4", ckNum, 8}, {"5", "5", ckNum, 8}, {"6", "6", ckNum, 8}, {"+", "+", ckOp, 2}, {"−", "-", ckOp, 2}, {"0", "0", ckNum, 2}, {"=", "@eq", ckEq, 2},
}

var calcBaseExtra = [3]baseKeyDef{
	{"1", "1", ckNum, 2}, {"2", "2", ckNum, 8}, {"3", "3", ckNum, 8},
}

func (a *App) toggleCalc(gtx C) {
	s := &a.calcUI
	s.on = !s.on
	if s.on {
		s.minimized = false
		s.initCalcEditors()
		a.showMenu, a.showHelp, a.showStyle = false, false, false
		a.focusActiveCalcEditor(gtx)
	}
}

func (s *calcState) initCalcEditors() {
	for _, e := range s.editors() {
		e.SingleLine, e.Submit = true, true
	}
	if s.unitEd.Text() == "" {
		s.unitEd.SetText("1")
		s.unitTo = 1
		s.recomputeUnit()
	}
	if s.baseMode == 0 {
		s.baseMode = 10
	}
	if s.solveA.Text() == "" && s.solveB.Text() == "" && s.solveC.Text() == "" {
		s.solveA.SetText("1")
		s.solveB.SetText("-5")
		s.solveC.SetText("6")
		s.solveA2.SetText("2")
		s.solveB2.SetText("1")
		s.solveC2.SetText("5")
		s.solveEq.SetText("cos(x) - x = 0")
		s.solveGuess.SetText("0.7")
		s.runSolve()
	}
	if s.statsEd.Text() == "" {
		s.statsEd.SetText("12, 15, 18, 22, 25, 28")
		s.recomputeStats()
	}
}

func (a *App) focusActiveCalcEditor(gtx C) {
	s := &a.calcUI
	if s.minimized {
		return
	}
	switch s.tab {
	case calcTabSci:
		gtx.Execute(key.FocusCmd{Tag: &s.ed})
	case calcTabSolve:
		if s.solveMode == 2 {
			gtx.Execute(key.FocusCmd{Tag: &s.solveEq})
		} else {
			gtx.Execute(key.FocusCmd{Tag: &s.solveA})
		}
	case calcTabStats:
		gtx.Execute(key.FocusCmd{Tag: &s.statsEd})
	case calcTabUnits:
		gtx.Execute(key.FocusCmd{Tag: &s.unitEd})
	case calcTabBaseN:
		gtx.Execute(key.FocusCmd{Tag: &s.baseEd})
	}
}

func (s *calcState) formatOutput(v float64) string {
	switch s.numFmt {
	case fmtSci:
		return plot.FormatSciNotation(v)
	case fmtEng:
		return plot.FormatEngNotation(v)
	}
	if s.fracMode {
		if frac, ok := plot.FormatFraction(v); ok {
			return frac
		}
	}
	return plot.FormatSciResult(v)
}

func (s *calcState) updatePreview() {
	txt := strings.TrimSpace(s.ed.Text())
	if txt == "" {
		s.errMsg = ""
		if !s.justEvaled {
			s.result, s.hasVal = "", false
		}
		return
	}
	v, err := plot.EvalSci(txt, plot.SciOpts{Angle: s.angle, Ans: s.ans, Mem: s.mem})
	if err != nil {
		if !s.justEvaled {
			s.result, s.hasVal = "", false
		}
		return
	}
	s.errMsg = ""
	s.lastVal, s.hasVal = v, true
	s.result = s.formatOutput(v)
}

func (s *calcState) evaluate() {
	txt := strings.TrimSpace(s.ed.Text())
	if txt == "" {
		return
	}
	txt = strings.TrimSpace(strings.TrimSuffix(txt, "="))
	v, err := plot.EvalSci(txt, plot.SciOpts{Angle: s.angle, Ans: s.ans, Mem: s.mem})
	if err != nil {
		s.errMsg = err.Error()
		s.hasVal = false
		return
	}
	s.errMsg = ""
	s.ans, s.hasAns = v, true
	s.lastVal, s.hasVal = v, true
	s.result = s.formatOutput(v)
	s.justEvaled = true
	s.evalPulse = true
	s.ed.SetText(txt)
	n := len([]rune(txt))
	s.ed.SetCaret(n, n)
	stats.Count("calc")

	if len(s.history) == 0 || s.history[0].expr != txt || s.history[0].result != s.result {
		item := &calcHistItem{expr: txt, result: s.result, val: v}
		s.history = append([]*calcHistItem{item}, s.history...)
		if len(s.history) > 6 {
			s.history = s.history[:6]
		}
	}
}

func (s *calcState) pressToken(tok string) {
	switch tok {
	case "@eq":
		s.evaluate()
		return
	case "@ac":
		s.ed.SetText("")
		s.result, s.errMsg, s.hasVal, s.justEvaled = "", "", false, false
		return
	case "@del":
		deleteRuneAt(&s.ed)
		s.justEvaled = false
		s.updatePreview()
		return
	case "@left":
		moveCaret(&s.ed, -1)
		return
	case "@right":
		moveCaret(&s.ed, 1)
		return
	case "@home":
		s.ed.SetCaret(0, 0)
		return
	case "@end":
		n := len([]rune(s.ed.Text()))
		s.ed.SetCaret(n, n)
		return
	case "@ms":
		if s.hasVal {
			s.mem, s.hasMem = s.lastVal, true
		} else if s.hasAns {
			s.mem, s.hasMem = s.ans, true
		}
		return
	case "@neg":
		s.toggleSign()
		return
	case "@sq":
		s.insertContinuation("²", true)
		return
	case "@cb":
		s.insertContinuation("³", true)
		return
	case "@inv":
		if s.justEvaled {
			s.ed.SetText("1/Ans")
			n := len([]rune("1/Ans"))
			s.ed.SetCaret(n, n)
			s.justEvaled = false
			s.updatePreview()
			return
		}
		s.insertContinuation("1/(", false)
		return
	}

	contOp := isContinuationOp(tok)
	s.insertContinuation(tok, contOp)
}

func moveCaret(ed *widget.Editor, delta int) {
	n := len([]rune(ed.Text()))
	st, en := ed.Selection()
	pos := st
	if delta > 0 {
		pos = max(st, en) + delta
	} else {
		pos = min(st, en) + delta
	}
	pos = max(0, min(pos, n))
	ed.SetCaret(pos, pos)
}

func deleteRuneAt(ed *widget.Editor) {
	r := []rune(ed.Text())
	st, en := ed.Selection()
	if st > en {
		st, en = en, st
	}
	st, en = max(0, min(st, len(r))), max(0, min(en, len(r)))
	if st != en {
		out := append(append([]rune{}, r[:st]...), r[en:]...)
		ed.SetText(string(out))
		ed.SetCaret(st, st)
	} else if st > 0 {
		out := append(append([]rune{}, r[:st-1]...), r[st:]...)
		ed.SetText(string(out))
		ed.SetCaret(st-1, st-1)
	}
}

func insertAtCaret(ed *widget.Editor, tok string) {
	r := []rune(ed.Text())
	st, en := ed.Selection()
	if st > en {
		st, en = en, st
	}
	st, en = max(0, min(st, len(r))), max(0, min(en, len(r)))
	ins := []rune(tok)
	out := make([]rune, 0, len(r)-(en-st)+len(ins))
	out = append(out, r[:st]...)
	out = append(out, ins...)
	out = append(out, r[en:]...)
	ed.SetText(string(out))
	pos := st + len(ins)
	ed.SetCaret(pos, pos)
}

func isContinuationOp(tok string) bool {
	switch tok {
	case "+", "−", "-", "×", "*", "÷", "/", "^", "!", "%", "²", "³", " mod ", " nCr ", " nPr ", " nroot ":
		return true
	}
	return false
}

func (s *calcState) insertContinuation(tok string, contOp bool) {
	if s.justEvaled {
		if contOp {
			txt := "Ans" + tok
			s.ed.SetText(txt)
			n := len([]rune(txt))
			s.ed.SetCaret(n, n)
			s.justEvaled = false
			s.updatePreview()
			return
		}
		s.ed.SetText("")
		s.ed.SetCaret(0, 0)
	}
	s.justEvaled = false
	insertAtCaret(&s.ed, tok)
	s.updatePreview()
}

func (s *calcState) toggleSign() {
	if s.justEvaled {
		s.justEvaled = false
		s.ed.SetText("-Ans")
		n := len([]rune("-Ans"))
		s.ed.SetCaret(n, n)
		s.updatePreview()
		return
	}
	txt := s.ed.Text()
	if txt == "" {
		s.ed.SetText("-")
		s.ed.SetCaret(1, 1)
		return
	}
	if strings.HasPrefix(txt, "-") {
		s.ed.SetText(txt[1:])
		n := len([]rune(txt[1:]))
		s.ed.SetCaret(n, n)
	} else {
		s.ed.SetText("-(" + txt + ")")
		n := len([]rune("-(" + txt + ")"))
		s.ed.SetCaret(n, n)
	}
	s.updatePreview()
}

func (s *calcState) evalCoeff(ed *widget.Editor) (float64, error) {
	return plot.EvalSci(ed.Text(), plot.SciOpts{Angle: s.angle, Ans: s.ans, Mem: s.mem})
}

func (s *calcState) runSolve() {
	s.solveErr = ""
	switch s.solveMode {
	case 0: // Quadratic a*x^2 + b*x + c = 0
		a, e1 := s.evalCoeff(&s.solveA)
		b, e2 := s.evalCoeff(&s.solveB)
		c, e3 := s.evalCoeff(&s.solveC)
		if e1 != nil || e2 != nil || e3 != nil {
			s.solveOut, s.solveErr = "", "Enter valid numbers or expressions for a, b, c"
			return
		}
		s.solveOut = plot.SolveQuadratic(a, b, c)
	case 1: // 2x2 Linear System
		a1, e1 := s.evalCoeff(&s.solveA)
		b1, e2 := s.evalCoeff(&s.solveB)
		c1, e3 := s.evalCoeff(&s.solveC)
		a2, e4 := s.evalCoeff(&s.solveA2)
		b2, e5 := s.evalCoeff(&s.solveB2)
		c2, e6 := s.evalCoeff(&s.solveC2)
		if e1 != nil || e2 != nil || e3 != nil || e4 != nil || e5 != nil || e6 != nil {
			s.solveOut, s.solveErr = "", "Enter valid coefficients for both equations"
			return
		}
		x, y, err := plot.SolveLinear2(a1, b1, c1, a2, b2, c2)
		if err != nil {
			s.solveOut, s.solveErr = "", err.Error()
			return
		}
		s.solveOut = fmt.Sprintf("x = %s,  y = %s", plot.FormatSciResult(x), plot.FormatSciResult(y))
	case 2: // General f(x) = 0
		g, err := s.evalCoeff(&s.solveGuess)
		if err != nil {
			g = 0
		}
		r, err := plot.SolveRoot(s.solveEq.Text(), g, s.angle)
		if err != nil {
			s.solveOut, s.solveErr = "", err.Error()
			return
		}
		s.solveOut = "x = " + plot.FormatSciResult(r)
	}
}

func (s *calcState) recomputeStats() {
	data, err := plot.ParseDataList(s.statsEd.Text())
	if err != nil {
		s.statsHas, s.statsErr = false, err.Error()
		return
	}
	res, err := plot.ComputeStats(data)
	if err != nil {
		s.statsHas, s.statsErr = false, err.Error()
		return
	}
	s.statsRes, s.statsHas, s.statsErr = res, true, ""
}

func (s *calcState) recomputeUnit() {
	cat := plot.UnitCategories[s.unitCatIdx]
	if s.unitFrom >= len(cat.Units) {
		s.unitFrom = 0
	}
	if s.unitTo >= len(cat.Units) {
		s.unitTo = min(1, len(cat.Units)-1)
	}
	raw := strings.TrimSpace(s.unitEd.Text())
	if raw == "" {
		s.unitOut = ""
		return
	}
	v, err := plot.EvalSci(raw, plot.SciOpts{Angle: s.angle, Ans: s.ans, Mem: s.mem})
	if err != nil {
		s.unitOut = "—"
		return
	}
	from, to := cat.Units[s.unitFrom], cat.Units[s.unitTo]
	res, ok := plot.ConvertUnit(v, from, to)
	if !ok {
		s.unitOut = "—"
		return
	}
	s.unitOut = plot.FormatSciResult(res) + " " + to
}

func (s *calcState) evalBase() {
	raw := strings.TrimSpace(s.baseEd.Text())
	if raw == "" {
		s.baseHasVal, s.baseErr = false, ""
		return
	}
	v, err := plot.EvalBaseN(raw, s.baseMode)
	if err != nil {
		s.baseErr = err.Error()
		s.baseHasVal = false
		return
	}
	s.baseErr = ""
	s.baseVal, s.baseHasVal = v, true
}

func (s *calcState) activeCopyText() (copyText, insertText string) {
	switch s.tab {
	case calcTabSolve:
		return s.solveOut, s.solveOut
	case calcTabStats:
		if !s.statsHas {
			return "", ""
		}
		st := s.statsRes
		summary := fmt.Sprintf("n=%d  x̄=%s  Med=%s  σ=%s  s=%s  min=%s  max=%s",
			st.Count, plot.FormatSciResult(st.Mean), plot.FormatSciResult(st.Median),
			plot.FormatSciResult(st.PopStd), plot.FormatSciResult(st.SampleStd),
			plot.FormatSciResult(st.Min), plot.FormatSciResult(st.Max))
		return plot.FormatSciResult(st.Mean), summary
	case calcTabUnits:
		cat := plot.UnitCategories[s.unitCatIdx]
		from := cat.Units[s.unitFrom]
		in := strings.TrimSpace(s.unitEd.Text())
		if s.unitOut != "" && s.unitOut != "—" {
			return s.unitOut, fmt.Sprintf("%s %s = %s", in, from, s.unitOut)
		}
		return in, in
	case calcTabBaseN:
		if s.baseHasVal {
			val := strconv.FormatInt(s.baseVal, s.baseMode)
			if s.baseMode == 16 {
				val = strings.ToUpper(val)
			}
			in := strings.TrimSpace(s.baseEd.Text())
			return val, fmt.Sprintf("%s = %s (base %d)", in, val, s.baseMode)
		}
		return strings.TrimSpace(s.baseEd.Text()), strings.TrimSpace(s.baseEd.Text())
	default:
		out := s.result
		txt := strings.TrimSpace(s.ed.Text())
		if out == "" && s.hasAns {
			out = s.formatOutput(s.ans)
		}
		if txt != "" && out != "" {
			return out, txt + " = " + out
		}
		if out != "" {
			return out, out
		}
		return txt, txt
	}
}

func (a *App) copyCalcAnswer(gtx C, text string) {
	if text == "" {
		return
	}
	gtx.Execute(clipboard.WriteCmd{Type: "text/plain", Data: io.NopCloser(strings.NewReader(text))})
	a.calcUI.copiedAt = gtx.Now
	a.notifyRaw("Copied " + text)
}

func (a *App) calcClicks(gtx C) {
	s := &a.calcUI
	if !s.on {
		return
	}
	s.initCalcEditors()

	for {
		ev, ok := s.ed.Update(gtx)
		if !ok {
			break
		}
		switch ev.(type) {
		case widget.SubmitEvent:
			s.evaluate()
		case widget.ChangeEvent:
			s.justEvaled = false
			if txt := s.ed.Text(); strings.Contains(txt, "=") {
				s.ed.SetText(strings.ReplaceAll(txt, "=", ""))
				s.evaluate()
			} else {
				s.updatePreview()
			}
		}
	}
	for _, e := range []*widget.Editor{&s.solveA, &s.solveB, &s.solveC, &s.solveA2, &s.solveB2, &s.solveC2, &s.solveEq, &s.solveGuess} {
		for {
			ev, ok := e.Update(gtx)
			if !ok {
				break
			}
			if _, ok := ev.(widget.SubmitEvent); ok {
				s.runSolve()
			} else if _, ok := ev.(widget.ChangeEvent); ok {
				s.runSolve()
			}
		}
	}
	for {
		ev, ok := s.statsEd.Update(gtx)
		if !ok {
			break
		}
		if _, ok := ev.(widget.ChangeEvent); ok {
			s.recomputeStats()
		}
	}
	for {
		ev, ok := s.unitEd.Update(gtx)
		if !ok {
			break
		}
		if _, ok := ev.(widget.ChangeEvent); ok {
			s.recomputeUnit()
		}
	}
	for {
		ev, ok := s.baseEd.Update(gtx)
		if !ok {
			break
		}
		switch ev.(type) {
		case widget.SubmitEvent, widget.ChangeEvent:
			s.evalBase()
		}
	}

	if s.closeBtn.Clicked(gtx) {
		s.on = false
		return
	}
	if !s.sizeInited {
		s.sizeStep, s.sizeInited, s.scaleCur = 1, true, 1
	}
	if s.sizeDownBtn.Clicked(gtx) && s.sizeStep > 0 {
		s.sizeStep--
	}
	if s.sizeUpBtn.Clicked(gtx) && s.sizeStep < len(calcScales)-1 {
		s.sizeStep++
	}
	if s.minBtn.Clicked(gtx) {
		s.minimized = !s.minimized
		if !s.minimized {
			a.focusActiveCalcEditor(gtx)
		}
	}
	for i := range s.tabClicks {
		if s.tabClicks[i].Clicked(gtx) {
			s.tab = calcTab(i)
			if s.tab == calcTabUnits {
				if s.hasAns && strings.TrimSpace(s.unitEd.Text()) == "1" {
					s.unitEd.SetText(plot.FormatSciResult(s.ans))
				}
				s.recomputeUnit()
			} else if s.tab == calcTabBaseN {
				s.evalBase()
			} else if s.tab == calcTabSolve {
				s.runSolve()
			} else if s.tab == calcTabStats {
				s.recomputeStats()
			}
			a.focusActiveCalcEditor(gtx)
		}
	}
	if s.copyBtn.Clicked(gtx) || s.resultCopy.Clicked(gtx) {
		cp, _ := s.activeCopyText()
		a.copyCalcAnswer(gtx, cp)
	}
	if s.insertBtn.Clicked(gtx) {
		_, ins := s.activeCopyText()
		if ins != "" {
			a.cv.InsertText(ins)
			a.notify("Inserted onto page")
		}
	}
	if s.clearHist.Clicked(gtx) {
		s.history = nil
	}
	if s.angleBtn.Clicked(gtx) {
		s.angle = (s.angle + 1) % 3
		s.updatePreview()
		if s.justEvaled {
			s.evaluate()
		}
	}
	if s.secondBtn.Clicked(gtx) {
		s.second = !s.second
	}
	if s.fracBtn.Clicked(gtx) {
		s.fracMode = !s.fracMode
		if s.fracMode {
			s.numFmt = fmtNorm
		}
		if s.hasVal {
			s.result = s.formatOutput(s.lastVal)
		}
	}
	if s.fmtBtn.Clicked(gtx) {
		s.numFmt = (s.numFmt + 1) % 3
		if s.numFmt != fmtNorm {
			s.fracMode = false
		}
		if s.hasVal {
			s.result = s.formatOutput(s.lastVal)
		}
	}
	if s.mcBtn.Clicked(gtx) {
		s.mem, s.hasMem = 0, false
	}
	if s.mrBtn.Clicked(gtx) {
		if s.second {
			s.pressToken("@ms")
		} else if s.hasMem {
			s.pressToken("M")
		}
		gtx.Execute(key.FocusCmd{Tag: &s.ed})
	}
	if s.mPlusBtn.Clicked(gtx) {
		v := s.lastVal
		if !s.hasVal && s.hasAns {
			v = s.ans
		}
		if s.hasVal || s.hasAns {
			if s.second {
				s.mem -= v
			} else {
				s.mem += v
			}
			s.hasMem = true
		}
	}
	for _, h := range s.history {
		if h.click.Clicked(gtx) {
			s.ed.SetText(h.expr)
			n := len([]rune(h.expr))
			s.ed.SetCaret(n, n)
			s.justEvaled = false
			s.updatePreview()
			gtx.Execute(key.FocusCmd{Tag: &s.ed})
		}
	}
	for i := range s.sciClicks {
		if s.sciClicks[i].Clicked(gtx) {
			k := calcSciKeys[i]
			tok := k.ins
			if s.second {
				tok = k.altIns
			}
			s.pressToken(tok)
			gtx.Execute(key.FocusCmd{Tag: &s.ed})
		}
	}
	for i := range s.mainClicks {
		if s.mainClicks[i].Clicked(gtx) {
			k := calcMainKeys[i]
			tok := k.ins
			if s.second {
				tok = k.altIns
			}
			s.pressToken(tok)
			gtx.Execute(key.FocusCmd{Tag: &s.ed})
		}
	}

	// Solve tab clicks.
	for i := range s.solveTab {
		if s.solveTab[i].Clicked(gtx) {
			s.solveMode = i
			s.runSolve()
			a.focusActiveCalcEditor(gtx)
		}
	}
	if s.solveRun.Clicked(gtx) {
		s.runSolve()
	}

	// Units tab clicks.
	for i := range plot.UnitCategories {
		if i < len(s.unitCatClk) && s.unitCatClk[i].Clicked(gtx) {
			s.unitCatIdx, s.unitFrom, s.unitTo = i, 0, min(1, len(plot.UnitCategories[i].Units)-1)
			s.recomputeUnit()
		}
	}
	cat := plot.UnitCategories[s.unitCatIdx]
	for i := range cat.Units {
		if i < len(s.unitFrClk) && s.unitFrClk[i].Clicked(gtx) {
			s.unitFrom = i
			s.recomputeUnit()
		}
		if i < len(s.unitToClk) && s.unitToClk[i].Clicked(gtx) {
			s.unitTo = i
			s.recomputeUnit()
		}
	}
	if s.unitSwap.Clicked(gtx) {
		s.unitFrom, s.unitTo = s.unitTo, s.unitFrom
		s.recomputeUnit()
	}

	// Base-N tab clicks.
	bases := [4]int{16, 10, 8, 2}
	for i := range bases {
		if s.baseTabClk[i].Clicked(gtx) {
			oldVal, had := s.baseVal, s.baseHasVal
			s.baseMode = bases[i]
			if had {
				txt := strconv.FormatInt(oldVal, s.baseMode)
				if s.baseMode == 16 {
					txt = strings.ToUpper(txt)
				}
				s.baseEd.SetText(txt)
				n := len([]rune(txt))
				s.baseEd.SetCaret(n, n)
			}
			s.evalBase()
			gtx.Execute(key.FocusCmd{Tag: &s.baseEd})
		}
		if s.baseRowClk[i].Clicked(gtx) && s.baseHasVal {
			txt := strconv.FormatInt(s.baseVal, bases[i])
			if bases[i] == 16 {
				txt = strings.ToUpper(txt)
			}
			a.copyCalcAnswer(gtx, txt)
		}
	}
	for i := range s.baseBtnClk {
		if s.baseBtnClk[i].Clicked(gtx) {
			var k baseKeyDef
			if i < len(calcBaseKeys) {
				k = calcBaseKeys[i]
			} else {
				k = calcBaseExtra[i-len(calcBaseKeys)]
			}
			if s.baseMode < k.min {
				continue
			}
			switch k.ins {
			case "@del":
				deleteRuneAt(&s.baseEd)
			case "@ac":
				s.baseEd.SetText("")
			case "@eq":
			default:
				insertAtCaret(&s.baseEd, k.ins)
			}
			s.evalBase()
			gtx.Execute(key.FocusCmd{Tag: &s.baseEd})
		}
	}

	// Constants tab clicks.
	for i, c := range physConstants {
		if s.constClk[i].Clicked(gtx) {
			s.tab = calcTabSci
			s.insertContinuation(c.val, false)
			gtx.Execute(key.FocusCmd{Tag: &s.ed})
		}
	}
}

func (a *App) calcDragEvents(gtx C, w, h int) {
	s := &a.calcUI
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &s.dragTag, Kinds: pointer.Press | pointer.Drag | pointer.Release | pointer.Cancel})
		if !ok {
			return
		}
		e, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		screenP := e.Position.Add(f32.Pt(float32(s.laidOutPos.X), float32(s.laidOutPos.Y)))
		switch e.Kind {
		case pointer.Press:
			if e.Buttons.Contain(pointer.ButtonPrimary) {
				s.dragging = true
				s.dragStart = screenP
				s.dragOrig = s.pos
			}
		case pointer.Drag:
			if s.dragging {
				d := screenP.Sub(s.dragStart)
				s.pos = s.dragOrig.Add(image.Pt(int(d.X), int(d.Y)))
				s.clampPos(gtx, w, h)
			}
		case pointer.Release, pointer.Cancel:
			s.dragging = false
		}
	}
}

func (s *calcState) clampPos(gtx C, w, h int) {
	pad := gtx.Dp(8)
	maxX := max(pad, gtx.Constraints.Max.X-w-pad)
	maxY := max(pad, gtx.Constraints.Max.Y-h-pad)
	s.pos.X = max(pad, min(s.pos.X, maxX))
	s.pos.Y = max(pad, min(s.pos.Y, maxY))
}

var calcScales = [4]float32{0.86, 1.00, 1.15, 1.30}

func (s *calcState) stepScale(gtx C) float32 {
	if !s.sizeInited {
		s.sizeStep, s.sizeInited, s.scaleCur = 1, true, 1
	}
	target := calcScales[max(0, min(s.sizeStep, len(calcScales)-1))]
	if motionOff || s.scaleCur == 0 {
		s.scaleCur, s.scaleAt = target, gtx.Now
		return target
	}
	if s.scaleAt.IsZero() {
		s.scaleAt = gtx.Now
	}
	dt := max(0, min(gtx.Now.Sub(s.scaleAt), maxStep))
	s.scaleAt = gtx.Now
	k := float32(1 - math.Exp(-float64(dt)/float64(55*time.Millisecond)))
	s.scaleCur += (target - s.scaleCur) * k
	if abs(s.scaleCur-target) < 0.002 {
		s.scaleCur = target
	} else {
		gtx.Execute(op.InvalidateCmd{})
	}
	return s.scaleCur
}

func (s *calcState) scaledGtx(gtx C) C {
	sc := s.stepScale(gtx)
	cg := gtx
	cg.Metric.PxPerDp *= sc
	cg.Metric.PxPerSp *= sc
	return cg
}

func (a *App) calcPopLook(gtx C, small bool) popLook {
	s := &a.calcUI
	at := f32.Pt(float32(gtx.Constraints.Max.X)-float32(gtx.Dp(230)), float32(gtx.Dp(280)))
	if small {
		at = f32.Pt(float32(gtx.Constraints.Max.X)-float32(gtx.Dp(120)), float32(gtx.Dp(84)))
	}
	if s.positioned && s.lastSize.X > 0 {
		at = f32.Pt(float32(s.pos.X)+float32(s.lastSize.X)/2, float32(s.pos.Y)+float32(s.lastSize.Y)/2)
	}
	return popLook{
		at:    at,
		scale: 0.88,
		from:  f32.Pt(0, float32(gtx.Dp(22))),
		dur:   220 * time.Millisecond,
	}
}

func (a *App) calcDialog(gtx C) {
	a.calcClicks(gtx)
	a.pop(gtx, &a.calcUI, func() bool { return a.calcUI.on && !a.calcUI.minimized }, a.calcPopLook(gtx, false), a.calcBody)
	a.pop(gtx, "calcMini", func() bool { return a.calcUI.on && a.calcUI.minimized }, a.calcPopLook(gtx, true), a.calcMiniBody)
}

func (a *App) calcBody(gtx C) {
	s := &a.calcUI
	sg := s.scaledGtx(gtx)
	w := min(gtx.Constraints.Max.X-gtx.Dp(16), sg.Dp(430))
	m := op.Record(gtx.Ops)
	cgtx := sg
	cgtx.Constraints.Min = image.Point{}
	cgtx.Constraints.Max.X = w
	dims := card(cgtx, func(gtx C) D {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		var body layout.Widget
		switch s.tab {
		case calcTabSolve:
			body = a.calcSolveTab
		case calcTabStats:
			body = a.calcStatsTab
		case calcTabUnits:
			body = a.calcUnitsTab
		case calcTabBaseN:
			body = a.calcBaseTab
		case calcTabConst:
			body = a.calcConstTab
		default:
			body = func(gtx C) D {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(a.calcDisplay),
					layout.Rigid(a.calcModeBar),
					layout.Rigid(a.calcSciPad),
					layout.Rigid(a.calcMainPad),
				)
			}
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(a.calcHeader),
			layout.Rigid(a.calcTabs),
			layout.Rigid(body),
		)
	})
	call := m.Stop()

	if !s.positioned {
		s.pos = image.Pt(gtx.Constraints.Max.X-dims.Size.X-gtx.Dp(20), gtx.Dp(64))
		s.positioned = true
	}
	s.clampPos(gtx, dims.Size.X, dims.Size.Y)
	a.calcDragEvents(gtx, dims.Size.X, dims.Size.Y)
	s.laidOutPos, s.lastSize = s.pos, dims.Size

	defer op.Offset(s.pos).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
}

func (a *App) calcMiniBody(gtx C) {
	s := &a.calcUI
	sg := s.scaledGtx(gtx)
	cp, _ := s.activeCopyText()
	lbl := cp
	if lbl == "" {
		lbl = "0"
	}
	m := op.Record(gtx.Ops)
	cgtx := sg
	cgtx.Constraints.Min = image.Point{}
	dims := pill(cgtx, func(gtx C) D {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx C) D {
				sz := gtx.Dp(16)
				return layout.Inset{Left: 6, Right: 6}.Layout(gtx, func(gtx C) D {
					gCalculator(gtx, sz, cAccent)
					return D{Size: image.Pt(sz, sz)}
				})
			}),
			layout.Rigid(func(gtx C) D {
				return layout.Inset{Right: 8}.Layout(gtx, func(gtx C) D {
					l := material.Body2(a.th, lbl)
					l.Font = canvas.GioFont("Mono", true, false)
					l.TextSize = unit.Sp(13)
					l.Color = cText
					return l.Layout(gtx)
				})
			}),
			layout.Rigid(func(gtx C) D { return a.calcSmallAction(gtx, &s.copyBtn, a.copyLabel(gtx), "Copy answer") }),
			layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gtx.Dp(4), 0)} }),
			layout.Rigid(func(gtx C) D { return a.calcSmallAction(gtx, &s.minBtn, "Expand", "Open calculator") }),
			layout.Rigid(func(gtx C) D { return a.iconBtn(gtx, &s.closeBtn, gClose, false, "Close  Esc") }),
		)
	})
	call := m.Stop()
	if !s.positioned {
		s.pos = image.Pt(gtx.Constraints.Max.X-dims.Size.X-gtx.Dp(20), gtx.Dp(64))
		s.positioned = true
	}
	s.clampPos(gtx, dims.Size.X, dims.Size.Y)
	a.calcDragEvents(gtx, dims.Size.X, dims.Size.Y)
	s.laidOutPos, s.lastSize = s.pos, dims.Size

	defer op.Offset(s.pos).Push(gtx.Ops).Pop()
	{
		st := clip.Rect{Max: image.Pt(max(0, dims.Size.X-sg.Dp(160)), dims.Size.Y)}.Push(gtx.Ops)
		event.Op(gtx.Ops, &s.dragTag)
		pointer.CursorGrab.Add(gtx.Ops)
		st.Pop()
	}
	call.Add(gtx.Ops)
}

func (a *App) copyLabel(gtx C) string {
	if !a.calcUI.copiedAt.IsZero() && gtx.Now.Sub(a.calcUI.copiedAt) < 1200*time.Millisecond {
		return "Copied!"
	}
	return "Copy"
}

var calcGold = color.NRGBA{0xf5, 0xb8, 0x41, 0xff}

func calcGoldLabel() color.NRGBA {
	if lightTheme {
		return color.NRGBA{0xb8, 0x6e, 0x00, 0xff}
	}
	return calcGold
}

func calcLCDBg() color.NRGBA {
	if lightTheme {
		return color.NRGBA{0xe7, 0xee, 0xe5, 0xff}
	}
	return color.NRGBA{0x10, 0x14, 0x1a, 0xff}
}

func (a *App) calcHeader(gtx C) D {
	s := &a.calcUI
	m := op.Record(gtx.Ops)
	dims := layout.Inset{Bottom: 8}.Layout(gtx, func(gtx C) D {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, func(gtx C) D {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx C) D {
						sz := gtx.Dp(18)
						gCalculator(gtx, sz, cAccent)
						return D{Size: image.Pt(sz, sz)}
					}),
					layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gtx.Dp(7), 0)} }),
					layout.Rigid(func(gtx C) D {
						l := material.Body1(a.th, trText("Calculator"))
						l.Font.Weight = font.Bold
						l.TextSize = unit.Sp(14)
						l.Color = cText
						return l.Layout(gtx)
					}),
				)
			}),
			layout.Rigid(func(gtx C) D {
				return a.calcSizeIconBtn(gtx, &s.sizeDownBtn, gZoomOut, s.sizeStep > 0, "Smaller")
			}),
			layout.Rigid(func(gtx C) D {
				return a.calcSizeIconBtn(gtx, &s.sizeUpBtn, gZoomIn, s.sizeStep < len(calcScales)-1, "Larger")
			}),
			layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gtx.Dp(3), 0)} }),
			layout.Rigid(func(gtx C) D {
				return a.calcSmallAction(gtx, &s.insertBtn, "+ Page", "Insert onto page")
			}),
			layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gtx.Dp(4), 0)} }),
			layout.Rigid(func(gtx C) D {
				return a.calcSmallAction(gtx, &s.minBtn, "Min", "Minimise to pill")
			}),
			layout.Rigid(func(gtx C) D { return a.iconBtn(gtx, &s.closeBtn, gClose, false, "Close  Esc") }),
		)
	})
	call := m.Stop()
	{
		dragW := max(0, dims.Size.X-gtx.Dp(205))
		st := clip.Rect{Max: image.Pt(dragW, dims.Size.Y)}.Push(gtx.Ops)
		event.Op(gtx.Ops, &s.dragTag)
		if s.dragging {
			pointer.CursorGrabbing.Add(gtx.Ops)
		} else {
			pointer.CursorGrab.Add(gtx.Ops)
		}
		st.Pop()
	}
	call.Add(gtx.Ops)
	return dims
}

func (a *App) calcSizeIconBtn(gtx C, c *widget.Clickable, g glyph, enabled bool, tipText string) D {
	return c.Layout(gtx, func(gtx C) D {
		sz := gtx.Dp(26)
		r := image.Rectangle{Max: image.Pt(sz, sz)}
		col := cMuted
		if enabled {
			hover, press, _ := a.motion(gtx, c, false)
			if hover > 0 || press > 0 {
				paint.FillShape(gtx.Ops, blend(cSurface2, cBorder, hover*0.7), clip.UniformRRect(r, gtx.Dp(7)).Op(gtx.Ops))
			}
			col = cText
		} else {
			col = color.NRGBA{cMuted.R, cMuted.G, cMuted.B, 0x55}
		}
		ins := gtx.Dp(5)
		t := op.Offset(image.Pt(ins, ins)).Push(gtx.Ops)
		g(gtx, sz-ins*2, col)
		t.Pop()
		if c.Hovered() && tipText != "" {
			a.rawTooltip(gtx, tipText, image.Pt(sz/2, sz+gtx.Dp(4)))
		}
		return D{Size: r.Max}
	})
}

func (a *App) calcTabs(gtx C) D {
	s := &a.calcUI
	names := []string{"Calc", "Solve", "Stats", "Units", "Base-N", "Const"}
	return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx C) D {
		return a.calcSlidingTabs(gtx, &s.tabClicks, names, s.tabClicks[:], int(s.tab), 4, gtx.Dp(28), 11.5)
	})
}

// calcSlidingTabs draws a segmented pill bar whose accent marker slides
// smoothly between active tabs via a.slideTo.
func (a *App) calcSlidingTabs(gtx C, slideKey any, names []string, clicks []widget.Clickable, active int, gapDp unit.Dp, h int, sp float32) D {
	n := len(names)
	gap := gtx.Dp(gapDp)
	totalW := gtx.Constraints.Max.X
	cw := (totalW - (n-1)*gap) / n
	lastW := totalW - (n-1)*(cw+gap)
	slotW := cw
	if active == n-1 {
		slotW = lastW
	}
	sx, sw := a.slideTo(gtx, slideKey, active*(cw+gap), slotW)

	// Track background.
	trackR := image.Rectangle{Max: image.Pt(totalW, h)}
	paint.FillShape(gtx.Ops, cSurface2, clip.UniformRRect(trackR, gtx.Dp(8)).Op(gtx.Ops))
	// Sliding accent pill.
	paint.FillShape(gtx.Ops, cAccent, clip.UniformRRect(image.Rect(sx, 0, sx+sw, h), gtx.Dp(8)).Op(gtx.Ops))

	var ch []layout.FlexChild
	for i := 0; i < n; i++ {
		idx := i
		if idx > 0 {
			ch = append(ch, layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gap, 0)} }))
		}
		ch = append(ch, layout.Rigid(func(gtx C) D {
			w := cw
			if idx == n-1 {
				w = lastW
			}
			cg := gtx
			cg.Constraints = layout.Exact(image.Pt(w, h))
			return clicks[idx].Layout(cg, func(gtx C) D {
				hover, press, on := a.motion(gtx, &clicks[idx], idx == active)
				if hover > 0 && idx != active {
					bg := color.NRGBA{cBorder.R, cBorder.G, cBorder.B, uint8(hover * 90)}
					paint.FillShape(gtx.Ops, bg, clip.UniformRRect(image.Rectangle{Max: image.Pt(w, h)}, gtx.Dp(8)).Op(gtx.Ops))
				}
				defer pressed(gtx, image.Pt(w, h), press).Pop()
				fg := blend(cText, cWhite, on)
				return layout.Center.Layout(gtx, func(gtx C) D {
					l := material.Body2(a.th, trText(names[idx]))
					l.TextSize = unit.Sp(sp)
					l.Font.Weight = font.Medium
					if idx == active {
						l.Font.Weight = font.Bold
					}
					l.Color = fg
					l.MaxLines = 1
					return l.Layout(gtx)
				})
			})
		}))
	}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx, ch...)
}

func (a *App) calcBadge(gtx C, txt string, accent, gold bool) D {
	bg, fg := blend(cSurface2, cBorder, 0.35), cMuted
	if accent {
		bg, fg = cAccent, cWhite
	} else if gold {
		bg, fg = calcGold, color.NRGBA{0x18, 0x15, 0x0c, 0xff}
	}
	m := op.Record(gtx.Ops)
	dims := layout.Inset{Top: 2, Bottom: 2, Left: 6, Right: 6}.Layout(gtx, func(gtx C) D {
		l := material.Caption(a.th, txt)
		l.Font.Weight = font.Bold
		l.TextSize = unit.Sp(9.5)
		l.Color = fg
		return l.Layout(gtx)
	})
	call := m.Stop()
	paint.FillShape(gtx.Ops, bg, clip.UniformRRect(image.Rectangle{Max: dims.Size}, gtx.Dp(5)).Op(gtx.Ops))
	call.Add(gtx.Ops)
	return dims
}

func (a *App) calcSmallAction(gtx C, c *widget.Clickable, label, tipText string) D {
	return c.Layout(gtx, func(gtx C) D {
		hover, press, _ := a.motion(gtx, c, false)
		bg := blend(cSurface2, cBorder, 0.3+hover*0.5)
		if label == "Copied!" {
			bg = cAccent
		}
		fg := cText
		if label == "Copied!" {
			fg = cWhite
		}
		m := op.Record(gtx.Ops)
		dims := layout.Inset{Top: 4, Bottom: 4, Left: 9, Right: 9}.Layout(gtx, func(gtx C) D {
			l := material.Body2(a.th, trText(label))
			l.Font.Weight = font.Medium
			l.TextSize = unit.Sp(11.5)
			l.Color = fg
			return l.Layout(gtx)
		})
		call := m.Stop()
		defer pressed(gtx, dims.Size, press).Pop()
		paint.FillShape(gtx.Ops, bg, clip.UniformRRect(image.Rectangle{Max: dims.Size}, gtx.Dp(7)).Op(gtx.Ops))
		call.Add(gtx.Ops)
		if c.Hovered() && tipText != "" {
			a.rawTooltip(gtx, tipText, image.Pt(dims.Size.X/2, dims.Size.Y+gtx.Dp(4)))
		}
		return dims
	})
}

func (a *App) calcDisplay(gtx C) D {
	s := &a.calcUI
	lcdBg := calcLCDBg()
	m := op.Record(gtx.Ops)
	dims := layout.Inset{Top: 8, Bottom: 8, Left: 12, Right: 12}.Layout(gtx, func(gtx C) D {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		var rows []layout.FlexChild
		// LCD status indicators strip (TI/Casio hardware style).
		rows = append(rows, layout.Rigid(func(gtx C) D {
			return layout.Inset{Bottom: 5}.Layout(gtx, func(gtx C) D {
				var pills []layout.FlexChild
				pills = append(pills, layout.Rigid(func(gtx C) D { return a.calcBadge(gtx, s.angle.String(), false, false) }))
				pills = append(pills, layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gtx.Dp(4), 0)} }))
				pills = append(pills, layout.Rigid(func(gtx C) D { return a.calcBadge(gtx, s.numFmt.String(), s.numFmt != fmtNorm, false) }))
				if s.fracMode {
					pills = append(pills, layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gtx.Dp(4), 0)} }))
					pills = append(pills, layout.Rigid(func(gtx C) D { return a.calcBadge(gtx, "FRAC", true, false) }))
				}
				if s.second {
					pills = append(pills, layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gtx.Dp(4), 0)} }))
					pills = append(pills, layout.Rigid(func(gtx C) D { return a.calcBadge(gtx, "2nd", false, true) }))
				}
				if s.hasMem {
					pills = append(pills, layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gtx.Dp(4), 0)} }))
					pills = append(pills, layout.Rigid(func(gtx C) D { return a.calcBadge(gtx, "M", true, false) }))
				}
				pills = append(pills, layout.Flexed(1, func(gtx C) D { return D{} }))
				if len(s.history) > 0 {
					pills = append(pills, layout.Rigid(func(gtx C) D {
						return a.calcSmallAction(gtx, &s.clearHist, "Clear hist", "")
					}))
				}
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx, pills...)
			})
		}))
		shown := min(2, len(s.history))
		for idx := shown - 1; idx >= 0; idx-- {
			h := s.history[idx]
			rows = append(rows, layout.Rigid(func(gtx C) D {
				return h.click.Layout(gtx, func(gtx C) D {
					return layout.Inset{Bottom: 2}.Layout(gtx, func(gtx C) D {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Flexed(1, func(gtx C) D {
								l := material.Caption(a.th, h.expr)
								l.Font = canvas.GioFont("Mono", false, false)
								l.TextSize = unit.Sp(11.5)
								l.Color = cMuted
								l.MaxLines = 1
								return l.Layout(gtx)
							}),
							layout.Rigid(func(gtx C) D {
								l := material.Caption(a.th, " = "+h.result)
								l.Font = canvas.GioFont("Mono", false, false)
								l.TextSize = unit.Sp(11.5)
								l.Color = cMuted
								l.MaxLines = 1
								return l.Layout(gtx)
							}),
						)
					})
				})
			}))
		}
		rows = append(rows, layout.Rigid(func(gtx C) D {
			return layout.Inset{Top: 3, Bottom: 5}.Layout(gtx, func(gtx C) D {
				ed := material.Editor(a.th, &s.ed, trText("0"))
				ed.Font = canvas.GioFont("Mono", false, false)
				ed.TextSize = unit.Sp(16.5)
				ed.Color = cText
				ed.HintColor = cMuted
				ed.SelectionColor = color.NRGBA{canvas.Accent.R, canvas.Accent.G, canvas.Accent.B, 0x55}
				return ed.Layout(gtx)
			})
		}))
		rows = append(rows, layout.Rigid(func(gtx C) D {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx C) D {
					if s.result == "" && !s.hasAns {
						return D{}
					}
					return a.calcSmallAction(gtx, &s.copyBtn, a.copyLabel(gtx), "Copy answer")
				}),
				layout.Flexed(1, func(gtx C) D {
					return s.resultCopy.Layout(gtx, func(gtx C) D {
						return layout.E.Layout(gtx, func(gtx C) D {
							out, col := s.result, cText
							if s.errMsg != "" {
								out, col = s.errMsg, cDanger
							} else if out == "" {
								out, col = "0", cMuted
							} else if !s.justEvaled {
								col = cMuted
							}
							if s.evalPulse {
								s.evalPulse, s.evalAt = false, gtx.Now
							}
							pulse := float32(0)
							if !s.evalAt.IsZero() && !motionOff {
								el := gtx.Now.Sub(s.evalAt)
								if el < 200*time.Millisecond {
									p := float32(el) / float32(200*time.Millisecond)
									pulse = float32(math.Sin(float64(p) * math.Pi))
									gtx.Execute(op.InvalidateCmd{})
								} else {
									s.evalAt = time.Time{}
								}
							}
							col = blend(col, cAccent, pulse*0.55)
							l := material.H6(a.th, out)
							l.Font = canvas.GioFont("Mono", true, false)
							l.TextSize = unit.Sp(22)
							l.Color = col
							l.Alignment = text.End
							l.MaxLines = 1
							m := op.Record(gtx.Ops)
							d := l.Layout(gtx)
							call := m.Stop()
							if pulse > 0 {
								sc := 1 + 0.08*pulse
								piv := f32.Pt(float32(d.Size.X), float32(d.Size.Y)/2)
								defer op.Affine(f32.AffineId().Scale(piv, f32.Pt(sc, sc))).Push(gtx.Ops).Pop()
							}
							call.Add(gtx.Ops)
							return d
						})
					})
				}),
			)
		}))
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
	})
	call := m.Stop()
	r := image.Rectangle{Max: dims.Size}
	paint.FillShape(gtx.Ops, lcdBg, clip.UniformRRect(r, gtx.Dp(11)).Op(gtx.Ops))
	paint.FillShape(gtx.Ops, cBorder, clip.Stroke{Path: clip.UniformRRect(r, gtx.Dp(11)).Path(gtx.Ops), Width: 1.2}.Op())
	call.Add(gtx.Ops)
	return dims
}

func (a *App) calcModeBar(gtx C) D {
	s := &a.calcUI
	type item struct {
		c     *widget.Clickable
		label string
		kind  calcKeyKind
	}
	mrLabel, mPlusLabel := "MR", "M+"
	if s.second {
		mrLabel, mPlusLabel = "MS", "M−"
	}
	secondKind := ckSci
	if s.second {
		secondKind = ckGold
	}
	fracKind := ckSci
	if s.fracMode {
		fracKind = ckEq
	}
	fmtKind := ckSci
	if s.numFmt != fmtNorm {
		fmtKind = ckEq
	}
	items := []item{
		{&s.secondBtn, "2nd", secondKind},
		{&s.angleBtn, s.angle.String(), ckSci},
		{&s.fracBtn, "S⇔D", fracKind},
		{&s.fmtBtn, s.numFmt.String(), fmtKind},
		{&s.mcBtn, "MC", ckSci},
		{&s.mrBtn, mrLabel, ckSci},
		{&s.mPlusBtn, mPlusLabel, ckSci},
	}
	return layout.Inset{Top: 8, Bottom: 5}.Layout(gtx, func(gtx C) D {
		return a.calcRow(gtx, len(items), 4, gtx.Dp(28), func(i int, gtx C) D {
			it := items[i]
			return a.calcButtonRaw(gtx, it.c, it.label, "", it.kind, 11.5)
		})
	})
}

func (a *App) calcSciPad(gtx C) D {
	s := &a.calcUI
	const cols, rows = 6, 5
	h := gtx.Dp(34)
	var list []layout.FlexChild
	for row := 0; row < rows; row++ {
		r := row
		list = append(list, layout.Rigid(func(gtx C) D {
			return layout.Inset{Bottom: 5}.Layout(gtx, func(gtx C) D {
				return a.calcRow(gtx, cols, 5, h, func(col int, gtx C) D {
					idx := r*cols + col
					k := calcSciKeys[idx]
					lbl, sub := k.label, k.altLabel
					if s.second {
						lbl, sub = k.altLabel, k.label
					}
					if sub == lbl {
						sub = ""
					}
					return a.calcButton(gtx, &s.sciClicks[idx], lbl, sub, k.kind, 12)
				})
			})
		}))
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, list...)
}

func (a *App) calcMainPad(gtx C) D {
	s := &a.calcUI
	const cols, rows = 5, 4
	h := gtx.Dp(39)
	var list []layout.FlexChild
	for row := 0; row < rows; row++ {
		r := row
		list = append(list, layout.Rigid(func(gtx C) D {
			bottom := unit.Dp(5)
			if r == rows-1 {
				bottom = 0
			}
			return layout.Inset{Bottom: bottom}.Layout(gtx, func(gtx C) D {
				return a.calcRow(gtx, cols, 6, h, func(col int, gtx C) D {
					idx := r*cols + col
					k := calcMainKeys[idx]
					lbl := k.label
					if s.second && k.altLabel != k.label {
						lbl = k.altLabel
					}
					return a.calcButton(gtx, &s.mainClicks[idx], lbl, "", k.kind, 15)
				})
			})
		}))
	}
	return layout.Inset{Top: 2}.Layout(gtx, func(gtx C) D {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, list...)
	})
}

func (a *App) calcSolveTab(gtx C) D {
	s := &a.calcUI
	modes := [3]string{"Quadratic", "2×2 System", "f(x) = 0"}
	lcdBg := calcLCDBg()

	field := func(gtx C, ed *widget.Editor, hint string) D {
		m := op.Record(gtx.Ops)
		dims := layout.Inset{Top: 6, Bottom: 6, Left: 8, Right: 8}.Layout(gtx, func(gtx C) D {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			w := material.Editor(a.th, ed, trText(hint))
			w.Font = canvas.GioFont("Mono", false, false)
			w.TextSize = unit.Sp(13.5)
			w.Color, w.HintColor = cText, cMuted
			return w.Layout(gtx)
		})
		call := m.Stop()
		r := image.Rectangle{Max: dims.Size}
		paint.FillShape(gtx.Ops, cSurface2, clip.UniformRRect(r, gtx.Dp(7)).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, cBorder, clip.Stroke{Path: clip.UniformRRect(r, gtx.Dp(7)).Path(gtx.Ops), Width: 1}.Op())
		call.Add(gtx.Ops)
		return dims
	}

	var inputs layout.Widget
	switch s.solveMode {
	case 0:
		inputs = func(gtx C) D {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx C) D { return a.text(gtx, "ax² + bx + c = 0", cMuted, 12) }),
				layout.Rigid(func(gtx C) D {
					return layout.Inset{Top: 6}.Layout(gtx, func(gtx C) D {
						gtx.Constraints.Min.X = gtx.Constraints.Max.X
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx C) D { return a.text(gtx, "a ", cMuted, 12) }),
							layout.Flexed(1, func(gtx C) D { return field(gtx, &s.solveA, "1") }),
							layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gtx.Dp(8), 0)} }),
							layout.Rigid(func(gtx C) D { return a.text(gtx, "b ", cMuted, 12) }),
							layout.Flexed(1, func(gtx C) D { return field(gtx, &s.solveB, "-5") }),
							layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gtx.Dp(8), 0)} }),
							layout.Rigid(func(gtx C) D { return a.text(gtx, "c ", cMuted, 12) }),
							layout.Flexed(1, func(gtx C) D { return field(gtx, &s.solveC, "6") }),
						)
					})
				}),
			)
		}
	case 1:
		inputs = func(gtx C) D {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx C) D { return a.text(gtx, "a₁x + b₁y = c₁   &   a₂x + b₂y = c₂", cMuted, 12) }),
				layout.Rigid(func(gtx C) D {
					return layout.Inset{Top: 6}.Layout(gtx, func(gtx C) D {
						gtx.Constraints.Min.X = gtx.Constraints.Max.X
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Flexed(1, func(gtx C) D { return field(gtx, &s.solveA, "a₁") }),
							layout.Rigid(func(gtx C) D { return a.text(gtx, " x + ", cMuted, 12) }),
							layout.Flexed(1, func(gtx C) D { return field(gtx, &s.solveB, "b₁") }),
							layout.Rigid(func(gtx C) D { return a.text(gtx, " y = ", cMuted, 12) }),
							layout.Flexed(1, func(gtx C) D { return field(gtx, &s.solveC, "c₁") }),
						)
					})
				}),
				layout.Rigid(func(gtx C) D {
					return layout.Inset{Top: 6}.Layout(gtx, func(gtx C) D {
						gtx.Constraints.Min.X = gtx.Constraints.Max.X
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Flexed(1, func(gtx C) D { return field(gtx, &s.solveA2, "a₂") }),
							layout.Rigid(func(gtx C) D { return a.text(gtx, " x + ", cMuted, 12) }),
							layout.Flexed(1, func(gtx C) D { return field(gtx, &s.solveB2, "b₂") }),
							layout.Rigid(func(gtx C) D { return a.text(gtx, " y = ", cMuted, 12) }),
							layout.Flexed(1, func(gtx C) D { return field(gtx, &s.solveC2, "c₂") }),
						)
					})
				}),
			)
		}
	default:
		inputs = func(gtx C) D {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx C) D { return a.text(gtx, "Equation in x (e.g. cos(x) - x = 0)", cMuted, 12) }),
				layout.Rigid(func(gtx C) D {
					return layout.Inset{Top: 6}.Layout(gtx, func(gtx C) D { return field(gtx, &s.solveEq, "cos(x) - x = 0") })
				}),
				layout.Rigid(func(gtx C) D {
					return layout.Inset{Top: 6}.Layout(gtx, func(gtx C) D {
						gtx.Constraints.Min.X = gtx.Constraints.Max.X
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx C) D { return a.text(gtx, "Initial guess x₀ = ", cMuted, 12) }),
							layout.Flexed(1, func(gtx C) D { return field(gtx, &s.solveGuess, "0") }),
						)
					})
				}),
			)
		}
	}

	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx C) D {
			return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx C) D {
				return a.calcSlidingTabs(gtx, &s.solveTab, modes[:], s.solveTab[:], s.solveMode, 5, gtx.Dp(28), 11.5)
			})
		}),
		layout.Rigid(inputs),
		layout.Rigid(func(gtx C) D {
			return layout.Inset{Top: 10}.Layout(gtx, func(gtx C) D {
				m := op.Record(gtx.Ops)
				dims := layout.Inset{Top: 10, Bottom: 10, Left: 12, Right: 12}.Layout(gtx, func(gtx C) D {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx C) D {
							out, col := s.solveOut, cText
							if s.solveErr != "" {
								out, col = s.solveErr, cDanger
							} else if out == "" {
								out, col = "—", cMuted
							}
							l := material.Body1(a.th, out)
							l.Font = canvas.GioFont("Mono", true, false)
							l.TextSize = unit.Sp(15.5)
							l.Color = col
							return l.Layout(gtx)
						}),
						layout.Rigid(func(gtx C) D {
							return layout.Inset{Top: 8}.Layout(gtx, func(gtx C) D {
								gtx.Constraints.Min.X = gtx.Constraints.Max.X
								return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
									layout.Rigid(func(gtx C) D { return a.calcSmallAction(gtx, &s.copyBtn, a.copyLabel(gtx), "Copy solution") }),
									layout.Flexed(1, func(gtx C) D { return D{} }),
									layout.Rigid(func(gtx C) D {
										cg := gtx
										cg.Constraints = layout.Exact(image.Pt(gtx.Dp(88), gtx.Dp(30)))
										return a.calcButton(cg, &s.solveRun, "Solve", "", ckEq, 12.5)
									}),
								)
							})
						}),
					)
				})
				call := m.Stop()
				r := image.Rectangle{Max: dims.Size}
				paint.FillShape(gtx.Ops, lcdBg, clip.UniformRRect(r, gtx.Dp(10)).Op(gtx.Ops))
				paint.FillShape(gtx.Ops, cBorder, clip.Stroke{Path: clip.UniformRRect(r, gtx.Dp(10)).Path(gtx.Ops), Width: 1}.Op())
				call.Add(gtx.Ops)
				return dims
			})
		}),
	)
}

func (a *App) calcStatsTab(gtx C) D {
	s := &a.calcUI
	lcdBg := calcLCDBg()
	statCell := func(label, val string) layout.FlexChild {
		return layout.Flexed(1, func(gtx C) D {
			return layout.Inset{Top: 3, Bottom: 3}.Layout(gtx, func(gtx C) D {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx C) D { return a.rawText(gtx, label+"  ", cMuted, 11.5) }),
					layout.Flexed(1, func(gtx C) D {
						l := material.Body2(a.th, val)
						l.Font = canvas.GioFont("Mono", true, false)
						l.TextSize = unit.Sp(12.5)
						l.Color = cText
						l.Alignment = text.End
						l.MaxLines = 1
						return l.Layout(gtx)
					}),
				)
			})
		})
	}

	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx C) D { return a.text(gtx, "Data (comma or space separated):", cMuted, 12) }),
		layout.Rigid(func(gtx C) D {
			return layout.Inset{Top: 6, Bottom: 8}.Layout(gtx, func(gtx C) D {
				m := op.Record(gtx.Ops)
				dims := layout.Inset{Top: 8, Bottom: 8, Left: 10, Right: 10}.Layout(gtx, func(gtx C) D {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					ed := material.Editor(a.th, &s.statsEd, trText("12, 15, 18, 22"))
					ed.Font = canvas.GioFont("Mono", false, false)
					ed.TextSize = unit.Sp(14)
					ed.Color, ed.HintColor = cText, cMuted
					return ed.Layout(gtx)
				})
				call := m.Stop()
				r := image.Rectangle{Max: dims.Size}
				paint.FillShape(gtx.Ops, cSurface2, clip.UniformRRect(r, gtx.Dp(8)).Op(gtx.Ops))
				paint.FillShape(gtx.Ops, cBorder, clip.Stroke{Path: clip.UniformRRect(r, gtx.Dp(8)).Path(gtx.Ops), Width: 1}.Op())
				call.Add(gtx.Ops)
				return dims
			})
		}),
		layout.Rigid(func(gtx C) D {
			m := op.Record(gtx.Ops)
			dims := layout.Inset{Top: 10, Bottom: 10, Left: 12, Right: 12}.Layout(gtx, func(gtx C) D {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				if !s.statsHas {
					msg := "Enter numbers above"
					col := cMuted
					if s.statsErr != "" {
						msg, col = s.statsErr, cDanger
					}
					return a.rawText(gtx, msg, col, 12.5)
				}
				st := s.statsRes
				gap := func() layout.FlexChild {
					return layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gtx.Dp(16), 0)} })
				}
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx C) D {
						return layout.Flex{}.Layout(gtx, statCell("n", strconv.Itoa(st.Count)), gap(), statCell("x̄ (Mean)", plot.FormatSciResult(st.Mean)))
					}),
					layout.Rigid(func(gtx C) D {
						return layout.Flex{}.Layout(gtx, statCell("Median", plot.FormatSciResult(st.Median)), gap(), statCell("Range", plot.FormatSciResult(st.Max-st.Min)))
					}),
					layout.Rigid(func(gtx C) D {
						return layout.Flex{}.Layout(gtx, statCell("σx (Pop)", plot.FormatSciResult(st.PopStd)), gap(), statCell("sx (Samp)", plot.FormatSciResult(st.SampleStd)))
					}),
					layout.Rigid(func(gtx C) D {
						return layout.Flex{}.Layout(gtx, statCell("s² (Var)", plot.FormatSciResult(st.Variance)), gap(), statCell("Σx", plot.FormatSciResult(st.Sum)))
					}),
					layout.Rigid(func(gtx C) D {
						return layout.Flex{}.Layout(gtx, statCell("Min", plot.FormatSciResult(st.Min)), gap(), statCell("Max", plot.FormatSciResult(st.Max)))
					}),
					layout.Rigid(func(gtx C) D {
						return layout.Flex{}.Layout(gtx, statCell("Σx²", plot.FormatSciResult(st.SumSq)), gap(), layout.Flexed(1, func(gtx C) D {
							return layout.E.Layout(gtx, func(gtx C) D { return a.calcSmallAction(gtx, &s.copyBtn, a.copyLabel(gtx)+" Mean", "Copy mean") })
						}))
					}),
				)
			})
			call := m.Stop()
			r := image.Rectangle{Max: dims.Size}
			paint.FillShape(gtx.Ops, lcdBg, clip.UniformRRect(r, gtx.Dp(10)).Op(gtx.Ops))
			paint.FillShape(gtx.Ops, cBorder, clip.Stroke{Path: clip.UniformRRect(r, gtx.Dp(10)).Path(gtx.Ops), Width: 1}.Op())
			call.Add(gtx.Ops)
			return dims
		}),
	)
}

func (a *App) calcUnitsTab(gtx C) D {
	s := &a.calcUI
	cat := plot.UnitCategories[s.unitCatIdx]
	lcdBg := calcLCDBg()
	var catW []layout.Widget
	for i := range plot.UnitCategories {
		i := i
		catW = append(catW, func(gtx C) D {
			return layout.Inset{Right: 4, Bottom: 4}.Layout(gtx, func(gtx C) D {
				return a.calcPill(gtx, &s.unitCatClk[i], plot.UnitCategories[i].Name, s.unitCatIdx == i)
			})
		})
	}
	var frW, toW []layout.Widget
	for i, u := range cat.Units {
		i, u := i, u
		if i < len(s.unitFrClk) {
			frW = append(frW, func(gtx C) D {
				return layout.Inset{Right: 4, Bottom: 4}.Layout(gtx, func(gtx C) D {
					return a.calcPill(gtx, &s.unitFrClk[i], u, s.unitFrom == i)
				})
			})
		}
		if i < len(s.unitToClk) {
			toW = append(toW, func(gtx C) D {
				return layout.Inset{Right: 4, Bottom: 4}.Layout(gtx, func(gtx C) D {
					return a.calcPill(gtx, &s.unitToClk[i], u, s.unitTo == i)
				})
			})
		}
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx C) D { return flow(gtx, catW...) }),
		layout.Rigid(func(gtx C) D {
			return layout.Inset{Top: 6, Bottom: 8}.Layout(gtx, func(gtx C) D {
				m := op.Record(gtx.Ops)
				dims := layout.Inset{Top: 10, Bottom: 10, Left: 12, Right: 12}.Layout(gtx, func(gtx C) D {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx C) D {
							return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
								layout.Flexed(1, func(gtx C) D {
									ed := material.Editor(a.th, &s.unitEd, trText("Value"))
									ed.Font = canvas.GioFont("Mono", false, false)
									ed.TextSize = unit.Sp(16)
									ed.Color, ed.HintColor = cText, cMuted
									return ed.Layout(gtx)
								}),
								layout.Rigid(func(gtx C) D {
									return a.rawText(gtx, cat.Units[s.unitFrom], cMuted, 13.5)
								}),
							)
						}),
						layout.Rigid(func(gtx C) D {
							return layout.Inset{Top: 8}.Layout(gtx, func(gtx C) D {
								gtx.Constraints.Min.X = gtx.Constraints.Max.X
								return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
									layout.Rigid(func(gtx C) D { return a.calcSmallAction(gtx, &s.copyBtn, a.copyLabel(gtx), "Copy converted value") }),
									layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gtx.Dp(4), 0)} }),
									layout.Rigid(func(gtx C) D { return a.calcSmallAction(gtx, &s.unitSwap, "⇄ Swap", "Swap units") }),
									layout.Flexed(1, func(gtx C) D {
										l := material.H6(a.th, s.unitOut)
										l.Font = canvas.GioFont("Mono", true, false)
										l.TextSize = unit.Sp(18.5)
										l.Color = cText
										l.Alignment = text.End
										l.MaxLines = 1
										return l.Layout(gtx)
									}),
								)
							})
						}),
					)
				})
				call := m.Stop()
				r := image.Rectangle{Max: dims.Size}
				paint.FillShape(gtx.Ops, lcdBg, clip.UniformRRect(r, gtx.Dp(10)).Op(gtx.Ops))
				paint.FillShape(gtx.Ops, cBorder, clip.Stroke{Path: clip.UniformRRect(r, gtx.Dp(10)).Path(gtx.Ops), Width: 1}.Op())
				call.Add(gtx.Ops)
				return dims
			})
		}),
		layout.Rigid(func(gtx C) D { return a.text(gtx, "FROM", cMuted, 11) }),
		layout.Rigid(func(gtx C) D {
			return layout.Inset{Top: 4, Bottom: 6}.Layout(gtx, func(gtx C) D { return flow(gtx, frW...) })
		}),
		layout.Rigid(func(gtx C) D { return a.text(gtx, "TO", cMuted, 11) }),
		layout.Rigid(func(gtx C) D { return layout.Inset{Top: 4}.Layout(gtx, func(gtx C) D { return flow(gtx, toW...) }) }),
	)
}

func (a *App) calcBaseTab(gtx C) D {
	s := &a.calcUI
	lcdBg := calcLCDBg()
	bases := [4]struct {
		name string
		base int
	}{{"HEX", 16}, {"DEC", 10}, {"OCT", 8}, {"BIN", 2}}

	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx C) D {
			activeBase := 1
			for i, b := range bases {
				if b.base == s.baseMode {
					activeBase = i
					break
				}
			}
			names := []string{"HEX", "DEC", "OCT", "BIN"}
			return layout.Inset{Bottom: 6}.Layout(gtx, func(gtx C) D {
				return a.calcSlidingTabs(gtx, &s.baseTabClk, names, s.baseTabClk[:], activeBase, 5, gtx.Dp(28), 12)
			})
		}),
		layout.Rigid(func(gtx C) D {
			return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx C) D {
				m := op.Record(gtx.Ops)
				dims := layout.Inset{Top: 8, Bottom: 8, Left: 12, Right: 12}.Layout(gtx, func(gtx C) D {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					var rows []layout.FlexChild
					rows = append(rows, layout.Rigid(func(gtx C) D {
						return layout.Inset{Bottom: 5}.Layout(gtx, func(gtx C) D {
							gtx.Constraints.Min.X = gtx.Constraints.Max.X
							ed := material.Editor(a.th, &s.baseEd, trText("0"))
							ed.Font = canvas.GioFont("Mono", false, false)
							ed.TextSize = unit.Sp(16)
							ed.Color, ed.HintColor = cText, cMuted
							return ed.Layout(gtx)
						})
					}))
					for i, b := range bases {
						i, b := i, b
						valStr := "0"
						if s.baseErr != "" && b.base == s.baseMode {
							valStr = s.baseErr
						} else if s.baseHasVal {
							valStr = strconv.FormatInt(s.baseVal, b.base)
							if b.base == 16 {
								valStr = strings.ToUpper(valStr)
							}
						}
						rows = append(rows, layout.Rigid(func(gtx C) D {
							return s.baseRowClk[i].Layout(gtx, func(gtx C) D {
								return layout.Inset{Top: 2, Bottom: 2}.Layout(gtx, func(gtx C) D {
									gtx.Constraints.Min.X = gtx.Constraints.Max.X
									return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
										layout.Rigid(func(gtx C) D {
											col := cMuted
											if b.base == s.baseMode {
												col = cAccent
											}
											return a.rawText(gtx, b.name+"  ", col, 11.5)
										}),
										layout.Flexed(1, func(gtx C) D {
											l := material.Caption(a.th, valStr)
											l.Font = canvas.GioFont("Mono", b.base == s.baseMode, false)
											l.TextSize = unit.Sp(12.5)
											l.Color = cText
											if s.baseErr != "" && b.base == s.baseMode {
												l.Color = cDanger
											}
											l.Alignment = text.End
											l.MaxLines = 1
											return l.Layout(gtx)
										}),
									)
								})
							})
						}))
					}
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
				})
				call := m.Stop()
				r := image.Rectangle{Max: dims.Size}
				paint.FillShape(gtx.Ops, lcdBg, clip.UniformRRect(r, gtx.Dp(10)).Op(gtx.Ops))
				paint.FillShape(gtx.Ops, cBorder, clip.Stroke{Path: clip.UniformRRect(r, gtx.Dp(10)).Path(gtx.Ops), Width: 1}.Op())
				call.Add(gtx.Ops)
				return dims
			})
		}),
		layout.Rigid(func(gtx C) D {
			const cols, rows = 7, 4
			h := gtx.Dp(34)
			var list []layout.FlexChild
			for row := 0; row < rows; row++ {
				r := row
				list = append(list, layout.Rigid(func(gtx C) D {
					return layout.Inset{Bottom: 5}.Layout(gtx, func(gtx C) D {
						return a.calcRow(gtx, cols, 4, h, func(col int, gtx C) D {
							idx := r*cols + col
							k := calcBaseKeys[idx]
							return a.calcBaseKeyBtn(gtx, &s.baseBtnClk[idx], k, s.baseMode >= k.min)
						})
					})
				}))
			}
			list = append(list, layout.Rigid(func(gtx C) D {
				return a.calcRow(gtx, 4, 5, h, func(col int, gtx C) D {
					if col < 3 {
						k := calcBaseExtra[col]
						return a.calcBaseKeyBtn(gtx, &s.baseBtnClk[len(calcBaseKeys)+col], k, s.baseMode >= k.min)
					}
					return a.calcButton(gtx, &s.copyBtn, a.copyLabel(gtx), "", ckEq, 12)
				})
			}))
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, list...)
		}),
	)
}

func (a *App) calcBaseKeyBtn(gtx C, c *widget.Clickable, k baseKeyDef, enabled bool) D {
	if !enabled {
		sz := gtx.Constraints.Max
		r := image.Rectangle{Max: sz}
		paint.FillShape(gtx.Ops, blend(cSurface2, cSurface, 0.5), clip.UniformRRect(r, gtx.Dp(7)).Op(gtx.Ops))
		return layout.Center.Layout(gtx, func(gtx C) D {
			l := material.Body2(a.th, trText(k.label))
			l.TextSize = unit.Sp(12)
			l.Color = color.NRGBA{cMuted.R, cMuted.G, cMuted.B, 0x60}
			return l.Layout(gtx)
		})
	}
	return a.calcButton(gtx, c, k.label, "", k.kind, 12)
}

func (a *App) calcConstTab(gtx C) D {
	s := &a.calcUI
	var rows []layout.FlexChild
	rows = append(rows, layout.Rigid(func(gtx C) D {
		return layout.Inset{Bottom: 6}.Layout(gtx, func(gtx C) D {
			return a.text(gtx, "Tap a constant to insert into Calc:", cMuted, 12)
		})
	}))
	for i, c := range physConstants {
		i, c := i, c
		rows = append(rows, layout.Rigid(func(gtx C) D {
			return layout.Inset{Bottom: 4}.Layout(gtx, func(gtx C) D {
				return s.constClk[i].Layout(gtx, func(gtx C) D {
					hover, press, _ := a.motion(gtx, &s.constClk[i], false)
					bg := blend(cSurface2, cBorder, hover*0.55)
					m := op.Record(gtx.Ops)
					dims := layout.Inset{Top: 6, Bottom: 6, Left: 10, Right: 10}.Layout(gtx, func(gtx C) D {
						gtx.Constraints.Min.X = gtx.Constraints.Max.X
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx C) D {
								l := material.Body2(a.th, c.sym)
								l.Font.Weight = font.Bold
								l.TextSize = unit.Sp(13)
								l.Color = cAccent
								return l.Layout(gtx)
							}),
							layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gtx.Dp(10), 0)} }),
							layout.Flexed(1, func(gtx C) D {
								l := material.Caption(a.th, c.name)
								l.TextSize = unit.Sp(12)
								l.Color = cText
								l.MaxLines = 1
								return l.Layout(gtx)
							}),
							layout.Rigid(func(gtx C) D {
								l := material.Caption(a.th, c.val)
								l.Font = canvas.GioFont("Mono", false, false)
								l.TextSize = unit.Sp(11.5)
								l.Color = cMuted
								return l.Layout(gtx)
							}),
						)
					})
					call := m.Stop()
					defer pressed(gtx, dims.Size, press).Pop()
					paint.FillShape(gtx.Ops, bg, clip.UniformRRect(image.Rectangle{Max: dims.Size}, gtx.Dp(8)).Op(gtx.Ops))
					call.Add(gtx.Ops)
					return dims
				})
			})
		}))
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
}

func (a *App) calcPill(gtx C, c *widget.Clickable, label string, active bool) D {
	return c.Layout(gtx, func(gtx C) D {
		hover, press, on := a.motion(gtx, c, active)
		bg := blend(blend(cSurface2, cBorder, hover*0.5), cAccent, on)
		fg := blend(cText, cWhite, on)
		m := op.Record(gtx.Ops)
		dims := layout.Inset{Top: 5, Bottom: 5, Left: 9, Right: 9}.Layout(gtx, func(gtx C) D {
			l := material.Caption(a.th, label)
			l.Font.Weight = font.Medium
			l.TextSize = unit.Sp(11.5)
			l.Color = fg
			return l.Layout(gtx)
		})
		call := m.Stop()
		defer pressed(gtx, dims.Size, press).Pop()
		paint.FillShape(gtx.Ops, bg, clip.UniformRRect(image.Rectangle{Max: dims.Size}, gtx.Dp(6)).Op(gtx.Ops))
		call.Add(gtx.Ops)
		return dims
	})
}

func (a *App) calcRow(gtx C, cols int, gapDp unit.Dp, h int, cell func(col int, gtx C) D) D {
	gap := gtx.Dp(gapDp)
	totalW := gtx.Constraints.Max.X
	cw := (totalW - (cols-1)*gap) / cols
	var ch []layout.FlexChild
	for col := 0; col < cols; col++ {
		c := col
		if c > 0 {
			ch = append(ch, layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gap, 0)} }))
		}
		ch = append(ch, layout.Rigid(func(gtx C) D {
			w := cw
			if c == cols-1 {
				w = totalW - (cols-1)*(cw+gap)
			}
			cg := gtx
			cg.Constraints = layout.Exact(image.Pt(w, h))
			return cell(c, cg)
		}))
	}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx, ch...)
}

func (a *App) calcButton(gtx C, c *widget.Clickable, label, sub string, kind calcKeyKind, sp float32) D {
	return a.calcButtonText(gtx, c, trText(label), trText(sub), kind, sp)
}

// calcButtonRaw is calcButton for runtime values such as angle and number
// format labels. Mathematical expressions and results never go through it.
func (a *App) calcButtonRaw(gtx C, c *widget.Clickable, label, sub string, kind calcKeyKind, sp float32) D {
	return a.calcButtonText(gtx, c, label, sub, kind, sp)
}

func (a *App) calcButtonText(gtx C, c *widget.Clickable, label, sub string, kind calcKeyKind, sp float32) D {
	sz := gtx.Constraints.Max
	return c.Layout(gtx, func(gtx C) D {
		hover, press, _ := a.motion(gtx, c, false)
		var bg, fg color.NRGBA
		switch kind {
		case ckEq:
			bg = blend(cAccent, cWhite, hover*0.18)
			fg = cWhite
		case ckGold:
			bg = blend(calcGold, cWhite, hover*0.18)
			fg = color.NRGBA{0x18, 0x15, 0x0c, 0xff}
		case ckDanger:
			bg = blend(cSurface2, cDanger, 0.24+hover*0.15)
			fg = cDanger
		case ckClear:
			bg = blend(cSurface2, calcGold, 0.16+hover*0.14)
			fg = calcGoldLabel()
		case ckOp:
			bg = blend(cSurface2, cAccent, 0.22+hover*0.16)
			fg = cText
		case ckSci:
			bg = blend(cSurface2, cBorder, hover*0.55)
			fg = cText
		default: // ckNum
			bg = blend(cSurface, cBorder, 0.45+hover*0.35)
			if !lightTheme {
				bg = blend(color.NRGBA{0x2f, 0x32, 0x3d, 0xff}, cBorder, hover*0.5)
			}
			fg = cText
		}

		defer pressed(gtx, sz, press).Pop()
		r := image.Rectangle{Max: sz}
		rad := gtx.Dp(8)
		paint.FillShape(gtx.Ops, bg, clip.UniformRRect(r, rad).Op(gtx.Ops))
		if kind == ckNum {
			paint.FillShape(gtx.Ops, cBorder, clip.Stroke{Path: clip.UniformRRect(r, rad).Path(gtx.Ops), Width: 0.85}.Op())
		}

		if sub != "" {
			st := op.Offset(image.Pt(gtx.Dp(5), gtx.Dp(2))).Push(gtx.Ops)
			sl := material.Caption(a.th, sub)
			sl.TextSize = unit.Sp(8.5)
			sl.Font.Weight = font.Medium
			sl.Color = calcGoldLabel()
			sl.MaxLines = 1
			sg := gtx
			sg.Constraints = layout.Constraints{Max: image.Pt(sz.X-gtx.Dp(10), gtx.Dp(12))}
			sl.Alignment = text.End
			sl.Layout(sg)
			st.Pop()
		}

		return layout.Center.Layout(gtx, func(gtx C) D {
			in := layout.Inset{}
			if sub != "" {
				in.Top = 8
			}
			return in.Layout(gtx, func(gtx C) D {
				l := material.Body2(a.th, label)
				l.TextSize = unit.Sp(sp)
				if kind == ckNum || kind == ckEq || kind == ckOp || kind == ckGold {
					l.Font.Weight = font.Bold
				} else {
					l.Font.Weight = font.Medium
				}
				l.Color = fg
				l.MaxLines = 1
				return l.Layout(gtx)
			})
		})
	})
}

var gCalculator = glyph(calculatorGlyph)

func calculatorGlyph(gtx C, sz int, col color.NRGBA) {
	s := float32(sz)
	w, h := s*0.68, s*0.84
	x0, y0 := (s-w)/2, (s-h)/2
	rad := max(2, int(s*0.1))
	body := image.Rect(int(x0), int(y0), int(x0+w), int(y0+h))
	paint.FillShape(gtx.Ops, col, clip.Stroke{Path: clip.UniformRRect(body, rad).Path(gtx.Ops), Width: max(1.2, s*0.08)}.Op())
	scr := image.Rect(int(x0+w*0.18), int(y0+h*0.16), int(x0+w*0.82), int(y0+h*0.36))
	paint.FillShape(gtx.Ops, col, clip.UniformRRect(scr, max(1, int(s*0.04))).Op(gtx.Ops))
	r := max(1.0, s*0.055)
	for row := 0; row < 3; row++ {
		for colIdx := 0; colIdx < 3; colIdx++ {
			cx := x0 + w*(0.26+float32(colIdx)*0.24)
			cy := y0 + h*(0.52+float32(row)*0.16)
			dot := image.Rect(int(cx-r), int(cy-r), int(cx+r+0.5), int(cy+r+0.5))
			paint.FillShape(gtx.Ops, col, clip.Ellipse(dot).Op(gtx.Ops))
		}
	}
}
