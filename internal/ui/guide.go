package ui

import (
	"image"
	"image/color"
	"math"
	"strings"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"

	"dot/internal/canvas"
	"dot/internal/document"
	"dot/internal/ink"
)

// The in-app User Guide: a searchable reference of every pen, tool,
// shape, font, gesture, and feature in dot!. On Home it opens in the
// right pane (guideView); over an open notebook it opens as a modal
// sheet (guideSheet).

var gBook = iconGlyph(icons.AVLibraryBooks)

type guideState struct {
	on, over    bool // on: Home's right pane; over: modal over a notebook
	search      widget.Editor
	focusSearch bool
	close       widget.Clickable
	clearSearch widget.Clickable
	cat         int
	catBtns     [len(guideCategories)]widget.Clickable
	list        widget.List
}

type guideCategory struct {
	id    string
	label string
}

var guideCategories = [...]guideCategory{
	{id: "all", label: "All"},
	{id: "pens", label: "Pens"},
	{id: "tools", label: "Tools"},
	{id: "shapes", label: "Shapes"},
	{id: "fonts", label: "Fonts"},
	{id: "pages", label: "Split & Pages"},
	{id: "workspace", label: "Workspace"},
	{id: "gestures", label: "Tips & Gestures"},
}

type guidePenInfo struct {
	style   ink.Style
	title   string
	hint    string
	body    string
	bestFor string
	keys    string
}

var guidePens = []guidePenInfo{
	{ink.Fountain, "Fountain", "Thin ↔ thick", "Pressure and speed vary the stroke width naturally—crisp and thin on fast up-strokes, rich and expressive on down-strokes.", "Long-form handwriting, journaling, and expressive notes.", "nib calligraphy writing"},
	{ink.Ballpoint, "Ballpoint", "Even line", "Consistent, clean width with minimal taper and zero surprises.", "Everyday notes, forms, quick lists, and fast writing.", "steady everyday pen"},
	{ink.Brush, "Brush", "Bold & soft", "Soft, expressive strokes that respond strongly to pressure for thick-to-thin transitions.", "Hand lettering, shading, titles, and loose sketching.", "paint calligraphy thick"},
	{ink.Calligraphy, "Calligraphy", "Flat nib", "Angled flat nib that produces crisp thick-and-thin ribbons as your stroke changes direction.", "Formal headings, decorative lettering, and diagrams.", "chisel nib ribbon"},
	{ink.Fineliner, "Fineliner", "Crisp & fine", "Sharp, uniform technical line that stays clean even when zoomed way in.", "Technical diagrams, small labels, math, and dense annotations.", "technical fine thin"},
	{ink.Marker, "Marker", "Thick felt tip", "Bold felt-tip coverage with rounded ends for strong visual weight.", "Section headers, callouts, mind-maps, and bold sketching.", "felt bold"},
	{ink.Signature, "Signature", "Slow = bold", "Slowing down thickens the ink while quick flicks taper off cleanly.", "Signatures, autographs, and stylish initials.", "sign autograph"},
	{ink.Rainbow, "Rainbow", "Every colour", "Cycles smoothly through the full colour spectrum along your stroke.", "Highlighting key ideas, creative notes, and colour-coded sketches.", "multicolor spectrum gradient"},
	{ink.Glitter, "Glitter", "Sparkly gel", "Adds subtle shimmer and sparkle along the ink path.", "Decorating planners, cards, titles, and stickers.", "sparkle gel shimmer"},
	{ink.Freehand, "Freehand", "Balanced flow", "Smooth, forgiving everyday writing feel with gentle tapering.", "General note-taking when you want a natural pen feel.", "default smooth"},
	{ink.Italic, "Italic", "Soft 28° nib", "A softer 28° angled nib that adds subtle character without feeling stiff.", "Stylish everyday handwriting and neat cursive.", "angled nib script"},
	{ink.Chalk, "Chalk", "Dusty matte", "Textured, matte chalk stroke with natural grain.", "Dark paper, blackboard-style diagrams, and artistic shading.", "blackboard texture matte"},
}

type guideShapeInfo struct {
	shape    ink.Shape
	name     string
	kind     string
	body     string
	tip      string
	keywords string
}

var guideShapes = []guideShapeInfo{
	{ink.Line, "Line", "Open", "A straight segment between two points.", "Hold Shift while dragging to snap to 45° angles.", "straight segment"},
	{ink.Arrow, "Arrow", "Open", "A straight line with a directional arrowhead at the end.", "Drag from one box to another to create smart flowchart connectors.", "connector pointer direction"},
	{ink.DoubleArrow, "Double arrow", "Open", "Pointing in both directions for two-way relationships.", "Great for comparisons, timelines, and reversible steps.", "bidirectional two way"},
	{ink.Rect, "Rectangle", "Closed · Fillable", "Crisp 90° box for frames, cards, and flowchart nodes.", "Hold Shift for a perfect square; use Fill to colour the inside.", "box square frame"},
	{ink.RoundRect, "Rounded rectangle", "Closed · Fillable", "Soft-cornered box for modern UI cards and clean callouts.", "Adjust Corner roundness in the Shape panel.", "pill card soft box"},
	{ink.Ellipse, "Circle / Ellipse", "Closed · Fillable", "Smooth oval or circle for Venn diagrams and highlights.", "Hold Shift while dragging for a perfect circle.", "oval circle venn"},
	{ink.Triangle, "Triangle", "Closed · Fillable", "Three-sided polygon for geometry, hierarchies, and warning icons.", "Adjust Corner roundness for softened corners.", "pyramid delta polygon"},
	{ink.Diamond, "Diamond", "Closed · Fillable", "Classic decision node for flowcharts and process maps.", "Connect Arrows to its edges to build decision trees.", "rhombus decision flowchart"},
	{ink.Pentagon, "Pentagon", "Closed · Fillable", "Five-sided regular polygon for badges and geometry.", "Combine with Fill and dashed borders for clean callouts.", "five polygon"},
	{ink.Hexagon, "Hexagon", "Closed · Fillable", "Six-sided polygon ideal for honeycombs, chemistry, and architecture.", "Snap multiple hexagons side-by-side for modular diagrams.", "six chemistry honeycomb"},
	{ink.Star, "Star", "Closed · Fillable", "Five-pointed star for ratings, emphasis, and callout badges.", "Use Fill + bright colour to highlight important takeaways.", "five point rating"},
}

type guideItem struct {
	cat      string
	title    string
	tag      string
	shortcut string
	body     string
	tip      string
	keywords string
	icon     glyph
	art      string // optional mini-diagram id: "split", "snap", "eraser", "lasso", "instruments", "zoom", "grid"
}

var guideItems = []guideItem{
	// Pens & ink settings
	{
		cat: "pens", title: "Pen panel & ink settings", tag: "Customise", shortcut: "P",
		body:     "Click the active Pen tool (or the style orb) to switch between all 12 nibs, adjust stroke thickness, pick colours, or save Favourite pens.",
		tip:      "Pin your top pen + colour + width combos to the Favourite pens bar for one-tap switching.",
		keywords: "width thickness colour color palette favourites favorites nib style",
		icon:     gPen,
		art:      "penpanel",
	},
	{
		cat: "pens", title: "Pressure, smoothing & taper", tag: "Feel",
		body:     "Tune Pressure sensitivity, Smoothing (steadies shaky mouse or hand lines), Taper (pointed stroke ends), and Sketch mode (pencil-like grain).",
		tip:      "Raise Smoothing slightly if you write with a mouse or trackpad.",
		keywords: "stylus tablet apple pencil wacom sensitivity smoothing taper sketch pencil",
		icon:     gPen,
		art:      "pressure",
	},
	{
		cat: "pens", title: "Line styles (Solid, Dashed, Dotted)", tag: "Stroke",
		body:     "Switch between Solid, Dashed, Dotted, and Dash-dot strokes for pens and shapes.",
		tip:      "Use Dashed lines for secondary connectors, borders, and cut lines.",
		keywords: "dashed dotted solid dashdot line style",
		icon:     gPen,
		art:      "linestyles",
	},

	// Tools
	{
		cat: "tools", title: "Pen", tag: "Draw", shortcut: "P",
		body:     "Freehand writing and drawing with 12 nib styles. Supports stylus pressure, speed dynamics, and mouse/trackpad input.",
		tip:      "Double-click or click the active Pen icon to open the Pen panel.",
		keywords: "write draw ink stylus",
		icon:     gPen,
		art:      "pen",
	},
	{
		cat: "tools", title: "Highlighter", tag: "Mark", shortcut: "H",
		body:     "Translucent ink for marking notes and PDFs without hiding the text underneath.",
		tip:      "Enable Highlight Snap in Settings or the Pen panel to auto-straighten wobbly highlights.",
		keywords: "highlight marker translucent snap straight",
		icon:     gHighlight,
		art:      "highlighter",
	},
	{
		cat: "tools", title: "Eraser (Whole vs Precise)", tag: "Clean up", shortcut: "E",
		body:     "Whole mode deletes an entire stroke on touch; Precise mode erases only the exact area you rub over.",
		tip:      "Use Whole mode for fast cleanup and Precise mode for trimming overlapping sketches.",
		keywords: "erase delete stroke whole precise",
		icon:     gEraser,
		art:      "eraser",
	},
	{
		cat: "tools", title: "Select (Lasso)", tag: "Transform", shortcut: "L",
		body:     "Draw a freehand loop around ink, text, or images to move, resize, rotate, recolour, duplicate, copy, lock, or delete them together.",
		tip:      "Hold Shift while resizing to keep proportions locked.",
		keywords: "lasso select move resize rotate copy duplicate lock",
		icon:     gSelect,
		art:      "lasso",
	},
	{
		cat: "tools", title: "Select objects", tag: "Pick", shortcut: "O",
		body:     "Click or drag a selection box to pick individual strokes, shapes, text boxes, images, or tables.",
		tip:      "Ideal when you only want to grab one specific box or text block.",
		keywords: "arrow object box select click",
		icon:     gArrow,
		art:      "objects",
	},
	{
		cat: "tools", title: "Shapes tool", tag: "Geometry", shortcut: "U",
		body:     "Pick any of the 11 built-in shapes, choose outline & fill colours, and drag on the canvas to place.",
		tip:      "Hold Shift while dragging to lock squares, circles, and 45° lines.",
		keywords: "shape line arrow rectangle circle triangle polygon",
		icon:     gShape,
		art:      "shapes",
	},
	{
		cat: "tools", title: "Fill", tag: "Colour", shortcut: "G",
		body:     "Tap inside any closed shape or drawn loop to fill it with the active colour.",
		tip:      "Works on both Shapes and hand-drawn closed ink loops.",
		keywords: "bucket fill color colour inside",
		icon:     gFill,
		art:      "fill",
	},
	{
		cat: "tools", title: "Text", tag: "Type", shortcut: "T",
		body:     "Click anywhere on the page to type. Format with any installed font, size, bold, italic, bullet lists, and interactive checklists.",
		tip:      "Type - or [] at the start of a line for quick lists and tasks.",
		keywords: "type font keyboard text box bullets checklist",
		icon:     gText,
		art:      "text",
	},
	{
		cat: "tools", title: "Laser pointer", tag: "Present", shortcut: "K",
		body:     "Draws a glowing pointer trail that fades away after a moment—leaves your page untouched.",
		tip:      "Great for screen sharing, teaching, and Live collaboration rooms.",
		keywords: "laser present pointer trail fade",
		icon:     gLaser,
		art:      "laser",
	},
	{
		cat: "tools", title: "Pan (Hand tool)", tag: "Navigate", shortcut: "Space",
		body:     "Drag to scroll smoothly around the page or unlimited canvas.",
		tip:      "Hold Space from any tool to pan temporarily without switching tools.",
		keywords: "hand pan scroll move spacebar",
		icon:     gHand,
		art:      "pan",
	},
	{
		cat: "tools", title: "Ruler", tag: "Instrument",
		body:     "A straight-edge scale you can drag anywhere and rotate to any angle. Draw along either edge to snap perfectly straight lines.",
		tip:      "Drag the rotation knob to set an exact angle.",
		keywords: "ruler scale straight edge instruments",
		icon:     gInstruments,
		art:      "ruler",
	},
	{
		cat: "tools", title: "Set Square", tag: "Instrument",
		body:     "A 90°/45° triangular drafting edge for drawing perpendicular lines, right angles, and parallel offsets.",
		tip:      "Rotate it with the knob to align with any diagram axis.",
		keywords: "set square triangle 90 45 perpendicular instruments",
		icon:     gInstruments,
		art:      "setsquare",
	},
	{
		cat: "tools", title: "Protractor", tag: "Instrument",
		body:     "A 180° semi-circular angle guide with degree markings for measuring and sketching exact angles.",
		tip:      "Place the centre notch on a vertex and draw along the degree ray.",
		keywords: "protractor angle degree 180 measure instruments",
		icon:     gInstruments,
		art:      "protractor",
	},
	{
		cat: "tools", title: "Scientific calculator", tag: "Math",
		body:     "Floating calculator for arithmetic, trigonometry, logarithms, roots, and constants right beside your notes.",
		tip:      "Drag it anywhere on screen and close with Esc when done.",
		keywords: "calc math trig sin cos log scientific",
		icon:     gCalculator,
		art:      "calc",
	},

	// Shapes & Diagrams extras
	{
		cat: "shapes", title: "Shape Snap (hold to snap)", tag: "Smart ink",
		body:     "Draw a line, arrow, circle, rectangle, or triangle with the Pen and pause briefly at the end—dot! snaps it into clean geometry.",
		tip:      "Toggle Shape Snap anytime in the Pen panel or Settings.",
		keywords: "snap auto shape geometry straight line circle box",
		icon:     gShape,
		art:      "snap",
	},
	{
		cat: "shapes", title: "Smart connectors & flowcharts", tag: "Diagrams",
		body:     "Draw arrows between boxes—connectors attach to shapes and stay connected when you drag the boxes around.",
		tip:      "Combine Rectangle, Diamond, and Arrow for instant flowcharts.",
		keywords: "flowchart diagram connector arrow stick box",
		icon:     gShape,
		art:      "flowchart",
	},
	{
		cat: "shapes", title: "Tables", tag: "Structured",
		body:     "Insert clean multi-row, multi-column tables with shaded headers for schedules, comparisons, and data.",
		tip:      "Open via the menu or Command Palette (Cmd/Ctrl+K).",
		keywords: "table grid rows columns header",
		icon:     gGrid,
		art:      "table",
	},
	{
		cat: "shapes", title: "2D Graph", tag: "Math",
		body:     "Plot 2D mathematical functions like y = sin(x) or x² with clean axes, gridlines, and customisable ranges.",
		tip:      "Insert from the menu or Command Palette (Cmd/Ctrl+K).",
		keywords: "2d graph plot function math curve axes",
		icon:     gAnalytics,
		art:      "graph2d",
	},
	{
		cat: "shapes", title: "3D Graph", tag: "Surface",
		body:     "Plot 3D surfaces z = f(x, y) with rotatable perspective axes and shaded surface meshes right on your page.",
		tip:      "Drag to rotate the 3D angle before placing it onto the canvas.",
		keywords: "3d graph surface plot function math mesh",
		icon:     gAnalytics,
		art:      "graph3d",
	},

	// Split & Pages
	{
		cat: "pages", title: "Split screen (side-by-side)", tag: "Multitask",
		body:     "Open two notebooks—or two different pages of the same notebook—side by side in one window. Click either side to focus it, swap sides, or close one.",
		tip:      "Great for reading a PDF on the left while taking notes on the right.",
		keywords: "split screen side by side two notebooks compare",
		icon:     gSplit,
		art:      "split",
	},
	{
		cat: "pages", title: "Page templates & paper styles", tag: "Paper",
		body:     "Choose Blank, Lined, Grid, Dotted, Cornell, Music, or Isometric paper, plus custom paper colours and sizes (A4, Letter, or Unlimited canvas).",
		tip:      "Set your preferred default paper in Settings › New notebooks.",
		keywords: "template paper lined grid dot cornell music isometric a4 letter unlimited infinite",
		icon:     gSetup,
	},
	{
		cat: "pages", title: "Page grid & reordering", tag: "Organise",
		body:     "Open the Page Grid to see thumbnails of every page. Drag thumbnails to reorder, duplicate, add, or delete pages.",
		tip:      "Use Page Up / Page Down to flip pages quickly while writing.",
		keywords: "pages grid thumbnail reorder duplicate delete",
		icon:     gGrid,
		art:      "grid",
	},
	{
		cat: "pages", title: "PDF annotation & import", tag: "Documents",
		body:     "Open any PDF from Home (Annotate PDF) or insert PDF pages into an existing notebook. Highlight, write, and export back to PDF.",
		tip:      "Use Split screen to reference one PDF while writing in another notebook.",
		keywords: "pdf annotate import insert document",
		icon:     gPDF,
	},
	{
		cat: "pages", title: "Images, crop & stickers", tag: "Media",
		body:     "Insert or drag-and-drop images onto the page, crop them cleanly, and decorate notes with built-in sticker packs.",
		tip:      "You can also attach clickable web URLs or jump links to other pages.",
		keywords: "picture photo image crop sticker pack drag drop link",
		icon:     gStickers,
		art:      "media",
	},
	{
		cat: "pages", title: "Zoom window", tag: "Precision",
		body:     "Opens a magnified writing strip at the bottom of the screen for neat handwriting on dense pages, auto-advancing as you reach the edge.",
		tip:      "Perfect for filling in small PDF forms or writing tiny annotations.",
		keywords: "zoom window magnify handwriting close up",
		icon:     gZoomWin,
		art:      "zoom",
	},

	// Workspace
	{
		cat: "workspace", title: "Home, folders & tags", tag: "Library",
		body:     "Organise notebooks into folders, pin favourites, filter by #tags, search across titles, and recover deleted notes from Trash.",
		tip:      "Switch new notebooks between .dott and .xopp right next to + New notebook.",
		keywords: "home library folder tag pin trash search .dott .xopp",
		icon:     gFolder,
		art:      "folders",
	},
	{
		cat: "workspace", title: "Command palette", tag: "Fast", shortcut: "⌘K / Ctrl+K",
		body:     "Press Cmd/Ctrl+K (or Ctrl+P) anywhere to jump to any notebook, tool, setting, or action by typing.",
		tip:      "Fastest way to insert graphs, tables, or jump between notebooks.",
		keywords: "palette command search everything quick open",
		icon:     gSearch,
		art:      "palette",
	},
	{
		cat: "workspace", title: "Find in notebook", tag: "Search", shortcut: "⌘F / Ctrl+F",
		body:     "Search typed text across all pages of the open notebook and jump straight to each match.",
		tip:      "Press Enter to step through matches.",
		keywords: "find search text notebook",
		icon:     gSearch,
		art:      "palette",
	},
	{
		cat: "workspace", title: "Export to PDF & PNG", tag: "Share",
		body:     "Export the current page as a crisp PNG or the whole notebook (with paper backgrounds and ink) as a PDF.",
		tip:      "Choose page ranges and optional headers/page numbers in the export dialog.",
		keywords: "export pdf png save share print",
		icon:     gExport,
		art:      "export",
	},
	{
		cat: "workspace", title: "Live collaboration rooms", tag: "Realtime",
		body:     "Create a Live room from Home (or Share inside a notebook) and share the room code to draw together in real time.",
		tip:      "Use the Laser pointer (K) to guide everyone's attention during a session.",
		keywords: "live room collaborate multiplayer share sync",
		icon:     gLive,
		art:      "live",
	},
	{
		cat: "workspace", title: "Analytics & Leaderboard", tag: "Progress",
		body:     "Track daily writing time, streaks, XP levels, and badges from Home's left panel.",
		tip:      "Click any stat chip at the bottom-left of Home to jump straight to Analytics.",
		keywords: "analytics stats streak badge level leaderboard",
		icon:     gAnalytics,
		art:      "analytics",
	},
	{
		cat: "workspace", title: "Customise tool bar & layouts", tag: "UI",
		body:     "In Settings, choose Liquid, Simple, or Radial (orb + wheel) tool bar styles, place it at Top or Bottom, and reorder or hide tools.",
		tip:      "Hidden tools still work via their keyboard shortcuts.",
		keywords: "toolbar dock liquid simple radial orb wheel customise customize layout",
		icon:     gSettings,
		art:      "toolbar",
	},

	// Tips & Gestures
	{
		cat: "gestures", title: "Zoom & navigation", tag: "View", shortcut: "⌘+ / ⌘- / ⌘0",
		body:     "Pinch to zoom, two-finger drag to pan, or press Cmd/Ctrl + Plus, Minus, and 0 (Fit width). Page Up / Page Down flips pages.",
		tip:      "Hold Space anytime to pan with a single click-drag.",
		keywords: "zoom pinch pan fit width page up down scroll",
		icon:     gFit,
		art:      "zoomnav",
	},
	{
		cat: "gestures", title: "Focus mode", tag: "Distraction-free",
		body:     "Hides corner buttons and chrome so only your page and essential ink controls remain visible.",
		tip:      "Press Esc to exit Focus mode anytime.",
		keywords: "focus distraction free fullscreen hide ui",
		icon:     gHelp,
		art:      "focus",
	},
	{
		cat: "gestures", title: "Undo, Redo & Selection keys", tag: "Editing", shortcut: "⌘Z / ⌘⇧Z",
		body:     "Undo and Redo strokes anytime. With a selection active, press Delete/Backspace to remove, or Copy/Paste across pages.",
		tip:      "You can even copy ink from one notebook and paste it into the other side in Split view.",
		keywords: "undo redo copy paste delete",
		icon:     gUndo,
		art:      "shortcuts",
	},
	{
		cat: "gestures", title: "Keyboard shortcuts sheet", tag: "Rebind", shortcut: "?",
		body:     "Press ? anytime (or open Keyboard shortcuts in Settings / Home) to view and rebind every shortcut.",
		tip:      "Click any shortcut pill in that sheet and press your preferred key.",
		keywords: "shortcuts keys hotkeys keybind rebind",
		icon:     gKeyboard,
		art:      "shortcuts",
	},
	{
		cat: "gestures", title: "Radial quick wheel", tag: "Speed", shortcut: "R",
		body:     "When using Radial tool bar style, click the orb, right-click on the canvas, or press R to open the radial tool wheel right under your cursor.",
		tip:      "Flick toward a tool and release for ultra-fast tool switching.",
		keywords: "radial wheel right click quick menu",
		icon:     gHelp,
		art:      "radial",
	},
}

func (a *App) openGuide() {
	g := &a.guideUI
	g.search.SingleLine = true
	g.search.SetText("")
	g.focusSearch = true
	g.cat = 0
	g.list.Position = layout.Position{}
	a.showMenu, a.showStyle, a.showHelp = false, false, false
	if a.home {
		a.leavePages()
		g.on = true
		g.over = false
	} else {
		g.over = true
	}
}

func (a *App) closeGuide() {
	a.guideUI.on = false
	a.guideUI.over = false
}

// searchingGuide reports whether the guide's search editor holds focus.
func (a *App) searchingGuide(gtx C) bool {
	return (a.guideUI.on || a.guideUI.over) && gtx.Source.Focused(&a.guideUI.search)
}

func guideMatches(query string, fields ...string) bool {
	words := strings.Fields(strings.ToLower(strings.TrimSpace(query)))
	if len(words) == 0 {
		return true
	}
	hay := strings.ToLower(strings.Join(fields, " "))
	for _, w := range words {
		if !strings.Contains(hay, w) {
			return false
		}
	}
	return true
}

func filterGuidePens(catID, query string) []guidePenInfo {
	if catID != "all" && catID != "pens" {
		return nil
	}
	var out []guidePenInfo
	for _, p := range guidePens {
		if guideMatches(query, "pens", p.title, p.hint, p.body, p.bestFor, p.keys) {
			out = append(out, p)
		}
	}
	return out
}

func filterGuideShapes(catID, query string) []guideShapeInfo {
	if catID != "all" && catID != "shapes" {
		return nil
	}
	var out []guideShapeInfo
	for _, s := range guideShapes {
		if guideMatches(query, "shapes", s.name, s.kind, s.body, s.tip, s.keywords) {
			out = append(out, s)
		}
	}
	return out
}

func filterGuideFonts(catID, query string) []canvas.Family {
	if catID != "all" && catID != "fonts" {
		return nil
	}
	var out []canvas.Family
	for _, f := range canvas.Families {
		style := "clean sans serif"
		if f.Hand {
			style = "handwriting script"
		}
		if guideMatches(query, "fonts text typography", f.Name, f.Hint, style) {
			out = append(out, f)
		}
	}
	return out
}

func filterGuideItems(catID, query string) []guideItem {
	var out []guideItem
	for _, it := range guideItems {
		if catID != "all" && it.cat != catID {
			continue
		}
		if guideMatches(query, it.cat, it.title, it.tag, it.shortcut, it.body, it.tip, it.keywords) {
			out = append(out, it)
		}
	}
	return out
}

func (a *App) guideClicks(gtx C) {
	g := &a.guideUI
	if g.close.Clicked(gtx) {
		a.closeGuide()
	}
	if g.clearSearch.Clicked(gtx) {
		g.search.SetText("")
		g.cat = 0
		g.focusSearch = true
	}
	for i := range g.catBtns {
		if g.catBtns[i].Clicked(gtx) {
			g.cat = i
			g.list.Position = layout.Position{}
		}
	}
}

// guideView draws the User Guide inside Home's right pane.
func (a *App) guideView(gtx C) D {
	a.guideClicks(gtx)
	size := gtx.Constraints.Max
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	return layout.Inset{Top: 16, Left: 22, Right: 22, Bottom: 12}.Layout(gtx, func(gtx C) D {
		return a.guideContent(gtx, false)
	})
}

// guideSheet draws the User Guide as a modal sheet over an open notebook.
func (a *App) guideSheet(gtx C) {
	a.guideClicks(gtx)
	a.pop(gtx, &a.guideUI, popOpen(&a.guideUI.over), popDialog(gtx), a.guideBody)
}

func (a *App) guideBody(gtx C) {
	a.overlayBackdrop(gtx, true)
	full := gtx.Constraints.Max
	at(gtx, layout.Center, layout.Inset{}, func(gtx C) D {
		gtx.Constraints.Max.X = min(full.X-gtx.Dp(32), gtx.Dp(1160))
		gtx.Constraints.Max.Y = full.Y - gtx.Dp(48)
		gtx.Constraints.Min = image.Point{}
		return card(gtx, func(gtx C) D {
			defer clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops).Pop()
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return a.guideContent(gtx, true)
		})
	})
}

func (a *App) guideContent(gtx C, modal bool) D {
	g := &a.guideUI
	g.list.Axis = layout.Vertical
	if g.focusSearch {
		g.focusSearch = false
		gtx.Execute(key.FocusCmd{Tag: &g.search})
	}
	catID := guideCategories[g.cat].id
	query := g.search.Text()
	pens := filterGuidePens(catID, query)
	shapes := filterGuideShapes(catID, query)
	fonts := filterGuideFonts(catID, query)
	items := filterGuideItems(catID, query)

	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx C) D { return a.guideHeader(gtx, modal) }),
		layout.Rigid(a.guideTabs),
		layout.Flexed(1, func(gtx C) D {
			if len(pens) == 0 && len(shapes) == 0 && len(fonts) == 0 && len(items) == 0 {
				return a.guideEmpty(gtx, query)
			}
			return material.List(a.th, &g.list).Layout(gtx, 1, func(gtx C, _ int) D {
				var ch []layout.FlexChild
				if len(pens) > 0 {
					ch = append(ch,
						layout.Rigid(func(gtx C) D { return a.guideSectionHead(gtx, "All 12 Pens", "Nib preview on the left, live ink sample in the middle, and when to pick each one.") }),
						layout.Rigid(func(gtx C) D { return a.guidePenList(gtx, pens) }),
					)
				}
				if len(shapes) > 0 {
					ch = append(ch,
						layout.Rigid(func(gtx C) D { return a.guideSectionHead(gtx, "All 11 Shapes", "Every built-in shape in the Shapes tool (U), plus Shape Snap.") }),
						layout.Rigid(func(gtx C) D { return a.guideShapeGrid(gtx, shapes) }),
					)
				}
				if len(fonts) > 0 {
					ch = append(ch,
						layout.Rigid(func(gtx C) D { return a.guideSectionHead(gtx, "All Fonts", "Every typeface in the Text tool (T), previewed in its real font.") }),
						layout.Rigid(func(gtx C) D { return a.guideFontGrid(gtx, fonts) }),
					)
				}
				if len(items) > 0 {
					ch = append(ch,
						layout.Rigid(func(gtx C) D { return a.guideSectionHead(gtx, "Tools, Split Screen & Features", "Detailed breakdown of every tool, panel, and shortcut.") }),
						layout.Rigid(func(gtx C) D { return a.guideItemGrid(gtx, items) }),
					)
				}
				return layout.Inset{Right: 10, Bottom: 12}.Layout(gtx, func(gtx C) D {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx, ch...)
				})
			})
		}),
	)
}

func (a *App) guideHeader(gtx C, modal bool) D {
	g := &a.guideUI
	return layout.Inset{Bottom: 10}.Layout(gtx, func(gtx C) D {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx C) D {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx C) D {
						sz := gtx.Dp(24)
						gBook(gtx, sz, cAccent)
						return D{Size: image.Pt(sz, sz)}
					}),
					layout.Rigid(layout.Spacer{Width: 10}.Layout),
					layout.Flexed(1, func(gtx C) D {
						l := material.H5(a.th, trText("User Guide"))
						l.Color, l.Font.Weight = cText, font.Bold
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx C) D {
						return layout.Inset{Right: 6}.Layout(gtx, a.guideSearchBox)
					}),
					layout.Rigid(func(gtx C) D {
						if !modal {
							return D{}
						}
						return a.iconBtn(gtx, &g.close, gClose, false, "Close  Esc")
					}),
				)
			}),
			layout.Rigid(layout.Spacer{Height: 3}.Layout),
			layout.Rigid(func(gtx C) D {
				return a.text(gtx, "Every pen, shape, font, tool, split screen and gesture in dot!. Search anything above.", cMuted, 13)
			}),
		)
	})
}

func (a *App) guideSearchBox(gtx C) D {
	g := &a.guideUI
	w := min(gtx.Dp(360), max(gtx.Dp(180), gtx.Constraints.Max.X/3))
	gtx.Constraints.Min.X, gtx.Constraints.Max.X = w, w
	m := recordWidget(gtx, func(gtx C) D {
		return layout.Inset{Top: 8, Bottom: 8, Left: 10, Right: 12}.Layout(gtx, func(gtx C) D {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx C) D {
					sz := gtx.Dp(17)
					gSearch(gtx, sz, cMuted)
					return D{Size: image.Pt(sz, sz)}
				}),
				layout.Rigid(layout.Spacer{Width: 8}.Layout),
				layout.Flexed(1, func(gtx C) D {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					ed := material.Editor(a.th, &g.search, trText("Search pens, shapes, fonts, tools…"))
					ed.Color, ed.HintColor, ed.TextSize = cText, cMuted, unit.Sp(13.5)
					return ed.Layout(gtx)
				}),
			)
		})
	})
	r := image.Rectangle{Max: image.Pt(w, m.dims.Size.Y)}
	paint.FillShape(gtx.Ops, cSurface2, clip.UniformRRect(r, gtx.Dp(8)).Op(gtx.Ops))
	m.call.Add(gtx.Ops)
	return D{Size: r.Max}
}

func (a *App) guideTabs(gtx C) D {
	g := &a.guideUI
	return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx C) D {
		var ws []layout.Widget
		for i, cat := range guideCategories {
			i, cat := i, cat
			ws = append(ws, func(gtx C) D {
				return layout.Inset{Right: 6, Bottom: 4}.Layout(gtx, func(gtx C) D {
					return a.chip(gtx, &g.catBtns[i], cat.label, g.cat == i)
				})
			})
		}
		return flow(gtx, ws...)
	})
}

func (a *App) guideSectionHead(gtx C, title, sub string) D {
	return layout.Inset{Top: 6, Bottom: 6}.Layout(gtx, func(gtx C) D {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx C) D {
				l := material.H6(a.th, trText(title))
				l.Color, l.Font.Weight, l.TextSize = cText, font.Bold, unit.Sp(18)
				return l.Layout(gtx)
			}),
			layout.Rigid(layout.Spacer{Height: 2}.Layout),
			layout.Rigid(func(gtx C) D {
				return a.text(gtx, sub, cMuted, 13.5)
			}),
		)
	})
}

func (a *App) guideEmpty(gtx C, query string) D {
	g := &a.guideUI
	return layout.Inset{Top: 28}.Layout(gtx, func(gtx C) D {
		return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx C) D {
				return a.rawText(gtx, "No guide entries match “"+strings.TrimSpace(query)+"”", cMuted, 14)
			}),
			layout.Rigid(layout.Spacer{Height: 10}.Layout),
			layout.Rigid(func(gtx C) D {
				return a.chip(gtx, &g.clearSearch, "Reset filters", false)
			}),
		)
	})
}

// guidePenList renders pens in a compact 4-column grid (fewer when narrow)
// with a tall nib + ink preview so strokes never stretch flat.
func (a *App) guidePenList(gtx C, pens []guidePenInfo) D {
	cols := max(1, min(4, gtx.Constraints.Max.X/gtx.Dp(245)))
	gap := gtx.Dp(8)
	w := (gtx.Constraints.Max.X - (cols-1)*gap) / cols
	var rows []layout.FlexChild
	for i := 0; i < len(pens); i += cols {
		start := i
		rows = append(rows, layout.Rigid(func(gtx C) D {
			return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx C) D {
				var ch []layout.FlexChild
				for c := 0; c < cols; c++ {
					if c > 0 {
						ch = append(ch, layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gap, 0)} }))
					}
					idx := start + c
					if idx >= len(pens) {
						ch = append(ch, layout.Rigid(func(gtx C) D { return D{Size: image.Pt(w, 0)} }))
						continue
					}
					p := pens[idx]
					ch = append(ch, layout.Rigid(func(gtx C) D { return a.guidePenRow(gtx, p, w) }))
				}
				return layout.Flex{}.Layout(gtx, ch...)
			})
		}))
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
}

func (a *App) guidePenRow(gtx C, p guidePenInfo, w int) D {
	rad := gtx.Dp(10)
	m := recordWidget(gtx, func(gtx C) D {
		gtx.Constraints.Min.X, gtx.Constraints.Max.X = w, w
		return layout.Inset{Top: 10, Bottom: 10, Left: 11, Right: 11}.Layout(gtx, func(gtx C) D {
			innerW := w - gtx.Dp(22)
			nibSz := gtx.Dp(58)
			boxH := gtx.Dp(86)
			stripW := max(gtx.Dp(110), innerW-nibSz-gtx.Dp(8))
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx C) D {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx C) D {
							r := image.Rectangle{Max: image.Pt(nibSz, boxH)}
							paint.FillShape(gtx.Ops, cSurface, clip.UniformRRect(r, gtx.Dp(9)).Op(gtx.Ops))
							pad := gtx.Dp(4)
							t := op.Offset(image.Pt(pad, (boxH-nibSz)/2+pad)).Push(gtx.Ops)
							drawTip(gtx, p.style, nibSz-2*pad, cAccent)
							t.Pop()
							return D{Size: r.Max}
						}),
						layout.Rigid(layout.Spacer{Width: 8}.Layout),
						layout.Rigid(func(gtx C) D {
							strip := image.Pt(stripW, boxH)
							r := image.Rectangle{Max: strip}
							paint.FillShape(gtx.Ops, cSurface, clip.UniformRRect(r, gtx.Dp(9)).Op(gtx.Ops))
							cl := clip.UniformRRect(r, gtx.Dp(9)).Push(gtx.Ops)
							oldW := a.cv.PenWidth
							a.cv.PenWidth = 2.8
							a.writeSample(gtx, p.style, strip, cText)
							a.cv.PenWidth = oldW
							cl.Pop()
							return D{Size: strip}
						}),
					)
				}),
				layout.Rigid(layout.Spacer{Height: 8}.Layout),
				layout.Rigid(func(gtx C) D {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx C) D {
							l := material.Body1(a.th, trText(p.title))
							l.Color, l.Font.Weight = cText, font.Bold
							l.TextSize = unit.Sp(17)
							return l.Layout(gtx)
						}),
						layout.Rigid(layout.Spacer{Width: 8}.Layout),
						layout.Rigid(func(gtx C) D { return a.guideBadge(gtx, p.hint) }),
					)
				}),
				layout.Rigid(layout.Spacer{Height: 3}.Layout),
				layout.Rigid(func(gtx C) D {
					l := material.Body2(a.th, trText(p.body))
					l.Color, l.TextSize = cText, unit.Sp(14)
					return l.Layout(gtx)
				}),
				layout.Rigid(layout.Spacer{Height: 3}.Layout),
				layout.Rigid(func(gtx C) D {
					return layout.Flex{Alignment: layout.Baseline}.Layout(gtx,
						layout.Rigid(func(gtx C) D {
							l := material.Caption(a.th, trText("Best for: "))
							l.Color, l.Font.Weight, l.TextSize = cAccent, font.SemiBold, unit.Sp(13)
							return l.Layout(gtx)
						}),
						layout.Flexed(1, func(gtx C) D {
							l := material.Caption(a.th, trText(p.bestFor))
							l.Color, l.TextSize = cMuted, unit.Sp(13)
							return l.Layout(gtx)
						}),
					)
				}),
			)
		})
	})
	r := image.Rectangle{Max: image.Pt(w, m.dims.Size.Y)}
	paint.FillShape(gtx.Ops, cSurface2, clip.UniformRRect(r, rad).Op(gtx.Ops))
	m.call.Add(gtx.Ops)
	return D{Size: r.Max}
}

// guideShapeGrid draws every shape in ink.Gallery in near-square cards with large previews.
func (a *App) guideShapeGrid(gtx C, shapes []guideShapeInfo) D {
	cols := max(1, min(4, gtx.Constraints.Max.X/gtx.Dp(235)))
	gap := gtx.Dp(8)
	w := (gtx.Constraints.Max.X - (cols-1)*gap) / cols
	var rows []layout.FlexChild
	for i := 0; i < len(shapes); i += cols {
		start := i
		rows = append(rows, layout.Rigid(func(gtx C) D {
			return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx C) D {
				var ch []layout.FlexChild
				for c := 0; c < cols; c++ {
					if c > 0 {
						ch = append(ch, layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gap, 0)} }))
					}
					idx := start + c
					if idx >= len(shapes) {
						ch = append(ch, layout.Rigid(func(gtx C) D { return D{Size: image.Pt(w, 0)} }))
						continue
					}
					s := shapes[idx]
					ch = append(ch, layout.Rigid(func(gtx C) D { return a.guideShapeCard(gtx, s, w) }))
				}
				return layout.Flex{}.Layout(gtx, ch...)
			})
		}))
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
}

func (a *App) guideShapeCard(gtx C, s guideShapeInfo, w int) D {
	rad := gtx.Dp(10)
	m := recordWidget(gtx, func(gtx C) D {
		gtx.Constraints.Min.X, gtx.Constraints.Max.X = w, w
		return layout.Inset{Top: 10, Bottom: 10, Left: 11, Right: 11}.Layout(gtx, func(gtx C) D {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx C) D {
					sz := gtx.Dp(132)
					r := image.Rectangle{Max: image.Pt(w-gtx.Dp(22), sz)}
					paint.FillShape(gtx.Ops, cSurface, clip.UniformRRect(r, gtx.Dp(9)).Op(gtx.Ops))
					cx, cy := float32(r.Max.X)/2, float32(sz)/2
					half := float32(gtx.Dp(46))
					st := &document.Stroke{
						Color:  cAccent,
						Width:  float32(gtx.Dp(3.2)),
						Points: ink.Build(s.shape, f32.Pt(cx-half, cy-half), f32.Pt(cx+half, cy+half)),
					}
					if s.shape.Closed() {
						st.Fill = withAlpha(cAccent, 0x2a)
					}
					canvas.DrawStroke(gtx.Ops, st)
					return D{Size: r.Max}
				}),
				layout.Rigid(layout.Spacer{Height: 8}.Layout),
				layout.Rigid(func(gtx C) D {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Flexed(1, func(gtx C) D {
							l := material.Body1(a.th, trText(s.name))
							l.Color, l.Font.Weight, l.TextSize = cText, font.Bold, unit.Sp(16)
							return l.Layout(gtx)
						}),
						layout.Rigid(func(gtx C) D { return a.guideBadge(gtx, s.kind) }),
					)
				}),
				layout.Rigid(layout.Spacer{Height: 3}.Layout),
				layout.Rigid(func(gtx C) D {
					l := material.Body2(a.th, trText(s.body))
					l.Color, l.TextSize = cText, unit.Sp(13.5)
					return l.Layout(gtx)
				}),
				layout.Rigid(layout.Spacer{Height: 3}.Layout),
				layout.Rigid(func(gtx C) D {
					l := material.Caption(a.th, "Tip: "+trText(s.tip))
					l.Color, l.TextSize = cMuted, unit.Sp(12.5)
					return l.Layout(gtx)
				}),
			)
		})
	})
	r := image.Rectangle{Max: image.Pt(w, m.dims.Size.Y)}
	paint.FillShape(gtx.Ops, cSurface2, clip.UniformRRect(r, rad).Op(gtx.Ops))
	m.call.Add(gtx.Ops)
	return D{Size: r.Max}
}

// guideFontGrid previews every font in canvas.Families on a miniature paper screen.
func (a *App) guideFontGrid(gtx C, fonts []canvas.Family) D {
	cols := max(1, min(4, gtx.Constraints.Max.X/gtx.Dp(235)))
	gap := gtx.Dp(8)
	w := (gtx.Constraints.Max.X - (cols-1)*gap) / cols
	var rows []layout.FlexChild
	for i := 0; i < len(fonts); i += cols {
		start := i
		rows = append(rows, layout.Rigid(func(gtx C) D {
			return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx C) D {
				var ch []layout.FlexChild
				for c := 0; c < cols; c++ {
					if c > 0 {
						ch = append(ch, layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gap, 0)} }))
					}
					idx := start + c
					if idx >= len(fonts) {
						ch = append(ch, layout.Rigid(func(gtx C) D { return D{Size: image.Pt(w, 0)} }))
						continue
					}
					f := fonts[idx]
					ch = append(ch, layout.Rigid(func(gtx C) D { return a.guideFontCard(gtx, f, w) }))
				}
				return layout.Flex{}.Layout(gtx, ch...)
			})
		}))
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
}

func (a *App) guideFontCard(gtx C, f canvas.Family, w int) D {
	rad := gtx.Dp(10)
	kind := "Clean"
	if f.Hand {
		kind = "Handwriting"
	}
	paper := color.NRGBA{0xf8, 0xf7, 0xf2, 0xff}
	inkDark := color.NRGBA{0x1e, 0x29, 0x3b, 0xff}
	m := recordWidget(gtx, func(gtx C) D {
		gtx.Constraints.Min.X, gtx.Constraints.Max.X = w, w
		return layout.Inset{Top: 10, Bottom: 10, Left: 11, Right: 11}.Layout(gtx, func(gtx C) D {
			screenW := w - gtx.Dp(22)
			screenH := gtx.Dp(82)
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx C) D {
					r := image.Rectangle{Max: image.Pt(screenW, screenH)}
					paint.FillShape(gtx.Ops, paper, clip.UniformRRect(r, gtx.Dp(8)).Op(gtx.Ops))
					paint.FillShape(gtx.Ops, cBorder, clip.Stroke{Path: clip.UniformRRect(r, gtx.Dp(8)).Path(gtx.Ops), Width: float32(gtx.Dp(1))}.Op())
					// Subtle ruled lines on the mini paper screen.
					for _, y := range []int{gtx.Dp(26), gtx.Dp(48), gtx.Dp(68)} {
						paint.FillShape(gtx.Ops, color.NRGBA{0x94, 0xa3, 0xb8, 0x55}, clip.Rect{Min: image.Pt(gtx.Dp(8), y), Max: image.Pt(screenW-gtx.Dp(8), y+1)}.Op())
					}
					cl := clip.UniformRRect(r, gtx.Dp(8)).Push(gtx.Ops)
					t := op.Offset(image.Pt(gtx.Dp(10), gtx.Dp(14))).Push(gtx.Ops)
					sg := gtx
					sg.Constraints.Min = image.Point{}
					sg.Constraints.Max = image.Pt(screenW-gtx.Dp(20), screenH-gtx.Dp(20))
					l1 := material.Body1(a.th, "AaBbCc · "+f.Name)
					l1.Font = canvas.GioFont(f.Name, false, false)
					l1.Color, l1.TextSize, l1.MaxLines = inkDark, unit.Sp(19), 1
					l1.Layout(sg)
					t.Pop()
					t2 := op.Offset(image.Pt(gtx.Dp(10), gtx.Dp(44))).Push(gtx.Ops)
					l2 := material.Body2(a.th, "Quick brown fox 123")
					l2.Font = canvas.GioFont(f.Name, false, false)
					l2.Color, l2.TextSize, l2.MaxLines = color.NRGBA{0x47, 0x55, 0x69, 0xff}, unit.Sp(16), 1
					l2.Layout(sg)
					t2.Pop()
					cl.Pop()
					return D{Size: r.Max}
				}),
				layout.Rigid(layout.Spacer{Height: 8}.Layout),
				layout.Rigid(func(gtx C) D {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Flexed(1, func(gtx C) D {
							l := material.Body1(a.th, f.Name)
							l.Color, l.Font.Weight, l.TextSize = cText, font.Bold, unit.Sp(15.5)
							return l.Layout(gtx)
						}),
						layout.Rigid(func(gtx C) D { return a.guideBadge(gtx, kind) }),
					)
				}),
				layout.Rigid(layout.Spacer{Height: 3}.Layout),
				layout.Rigid(func(gtx C) D {
					hint := f.Hint
					if hint == "" {
						hint = kind + " typeface"
					}
					l := material.Caption(a.th, hint)
					l.Color, l.TextSize = cMuted, unit.Sp(12.5)
					return l.Layout(gtx)
				}),
			)
		})
	})
	r := image.Rectangle{Max: image.Pt(w, m.dims.Size.Y)}
	paint.FillShape(gtx.Ops, cSurface2, clip.UniformRRect(r, rad).Op(gtx.Ops))
	m.call.Add(gtx.Ops)
	return D{Size: r.Max}
}

func (a *App) guideItemGrid(gtx C, items []guideItem) D {
	cols := max(1, min(4, gtx.Constraints.Max.X/gtx.Dp(235)))
	gap := gtx.Dp(8)
	w := (gtx.Constraints.Max.X - (cols-1)*gap) / cols

	// Masonry layout: place each card into the shortest column so cards of
	// different heights pack tightly with no uneven vertical gaps.
	type colEntry struct {
		rec recorded
	}
	colItems := make([][]colEntry, cols)
	colH := make([]int, cols)
	for _, it := range items {
		best := 0
		for c := 1; c < cols; c++ {
			if colH[c] < colH[best] {
				best = c
			}
		}
		cg := gtx
		cg.Constraints.Min = image.Point{X: w}
		cg.Constraints.Max = image.Pt(w, gtx.Constraints.Max.Y)
		rec := recordWidget(cg, func(gtx C) D { return a.guideItemCard(gtx, it, w) })
		colItems[best] = append(colItems[best], colEntry{rec: rec})
		colH[best] += rec.dims.Size.Y + gap
	}

	var ch []layout.FlexChild
	for c := 0; c < cols; c++ {
		if c > 0 {
			ch = append(ch, layout.Rigid(func(gtx C) D { return D{Size: image.Pt(gap, 0)} }))
		}
		entries := colItems[c]
		ch = append(ch, layout.Rigid(func(gtx C) D {
			var rows []layout.FlexChild
			for _, e := range entries {
				e := e
				rows = append(rows, layout.Rigid(func(gtx C) D {
					return layout.Inset{Bottom: 8}.Layout(gtx, func(gtx C) D {
						e.rec.call.Add(gtx.Ops)
						return e.rec.dims
					})
				}))
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
		}))
	}
	return layout.Flex{}.Layout(gtx, ch...)
}

func (a *App) guideItemCard(gtx C, it guideItem, w int) D {
	rad := gtx.Dp(10)
	m := recordWidget(gtx, func(gtx C) D {
		gtx.Constraints.Min.X, gtx.Constraints.Max.X = w, w
		return layout.Inset{Top: 9, Bottom: 9, Left: 11, Right: 11}.Layout(gtx, func(gtx C) D {
			var ch []layout.FlexChild
			ch = append(ch, layout.Rigid(func(gtx C) D {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx C) D {
						if it.icon == nil {
							return D{}
						}
						sz := gtx.Dp(18)
						it.icon(gtx, sz, cAccent)
						return D{Size: image.Pt(sz+gtx.Dp(7), sz)}
					}),
					layout.Flexed(1, func(gtx C) D {
						l := material.Body1(a.th, trText(it.title))
						l.Color, l.Font.Weight, l.TextSize = cText, font.Bold, unit.Sp(15.5)
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx C) D {
						if it.shortcut == "" {
							return D{}
						}
						return a.guideBadge(gtx, it.shortcut)
					}),
				)
			}))
			if it.art != "" {
				ch = append(ch,
					layout.Rigid(layout.Spacer{Height: 6}.Layout),
					layout.Rigid(func(gtx C) D { return a.guideArt(gtx, it.art, w-gtx.Dp(22)) }),
				)
			}
			ch = append(ch,
				layout.Rigid(layout.Spacer{Height: 5}.Layout),
				layout.Rigid(func(gtx C) D {
					l := material.Body2(a.th, trText(it.body))
					l.Color, l.TextSize = cText, unit.Sp(13.5)
					return l.Layout(gtx)
				}),
			)
			if it.tip != "" {
				ch = append(ch,
					layout.Rigid(layout.Spacer{Height: 4}.Layout),
					layout.Rigid(func(gtx C) D {
						return layout.Flex{Alignment: layout.Baseline}.Layout(gtx,
							layout.Rigid(func(gtx C) D {
								l := material.Caption(a.th, "Tip: ")
								l.Color, l.Font.Weight, l.TextSize = cAccent, font.SemiBold, unit.Sp(12.5)
								return l.Layout(gtx)
							}),
							layout.Flexed(1, func(gtx C) D {
								l := material.Caption(a.th, trText(it.tip))
								l.Color, l.TextSize = cMuted, unit.Sp(12.5)
								return l.Layout(gtx)
							}),
						)
					}),
				)
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, ch...)
		})
	})
	r := image.Rectangle{Max: image.Pt(w, m.dims.Size.Y)}
	paint.FillShape(gtx.Ops, cSurface2, clip.UniformRRect(r, rad).Op(gtx.Ops))
	m.call.Add(gtx.Ops)
	return D{Size: r.Max}
}

// guideArt draws lightweight vector mini-diagrams for visual features (split screen, shape snap, etc.).
func (a *App) guideArt(gtx C, kind string, w int) D {
	h := gtx.Dp(112)
	if kind == "split" || kind == "grid" || kind == "media" || kind == "graph2d" || kind == "graph3d" {
		h = gtx.Dp(126)
	}
	r := image.Rectangle{Max: image.Pt(w, h)}
	paint.FillShape(gtx.Ops, cSurface, clip.UniformRRect(r, gtx.Dp(8)).Op(gtx.Ops))
	cl := clip.UniformRRect(r, gtx.Dp(8)).Push(gtx.Ops)
	defer cl.Pop()

	switch kind {
	case "split":
		// Real miniature split-screen: two notebook pages side by side with a divider.
		pad := gtx.Dp(8)
		mid := w / 2
		paper := color.NRGBA{0xf8, 0xf7, 0xf2, 0xff}
		inkBlue := color.NRGBA{0x1e, 0x40, 0xaf, 0xff}
		marginRed := color.NRGBA{0xe1, 0x1d, 0x48, 0x55}
		left := image.Rect(pad, pad, mid-gtx.Dp(4), h-pad)
		right := image.Rect(mid+gtx.Dp(4), pad, w-pad, h-pad)

		// Left notebook: lined paper with red margin + handwritten ink wave.
		paint.FillShape(gtx.Ops, paper, clip.UniformRRect(left, gtx.Dp(5)).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, cAccent, clip.Stroke{Path: clip.UniformRRect(left, gtx.Dp(5)).Path(gtx.Ops), Width: float32(gtx.Dp(1.6))}.Op())
		paint.FillShape(gtx.Ops, marginRed, clip.Rect{Min: image.Pt(left.Min.X+gtx.Dp(14), left.Min.Y+gtx.Dp(4)), Max: image.Pt(left.Min.X+gtx.Dp(15), left.Max.Y-gtx.Dp(4))}.Op())
		for y := left.Min.Y + gtx.Dp(13); y < left.Max.Y-gtx.Dp(6); y += gtx.Dp(10) {
			paint.FillShape(gtx.Ops, color.NRGBA{0x94, 0xa3, 0xb8, 0x55}, clip.Rect{Min: image.Pt(left.Min.X+gtx.Dp(4), y), Max: image.Pt(left.Max.X-gtx.Dp(4), y+1)}.Op())
		}
		canvas.DrawStroke(gtx.Ops, &document.Stroke{
			Color: inkBlue, Width: float32(gtx.Dp(1.6)),
			Points: []f32.Point{
				{X: float32(left.Min.X + gtx.Dp(20)), Y: float32(left.Min.Y + gtx.Dp(22))},
				{X: float32(left.Min.X + gtx.Dp(38)), Y: float32(left.Min.Y + gtx.Dp(16))},
				{X: float32(left.Min.X + gtx.Dp(56)), Y: float32(left.Min.Y + gtx.Dp(24))},
				{X: float32(left.Max.X - gtx.Dp(12)), Y: float32(left.Min.Y + gtx.Dp(18))},
			},
		})
		// Highlight bar on left page.
		paint.FillShape(gtx.Ops, color.NRGBA{0xfb, 0xbf, 0x24, 0x88}, clip.UniformRRect(image.Rect(left.Min.X+gtx.Dp(20), left.Min.Y+gtx.Dp(36), left.Max.X-gtx.Dp(18), left.Min.Y+gtx.Dp(44)), gtx.Dp(2)).Op(gtx.Ops))

		// Right notebook: dot/grid note with a diagram box & arrow.
		paint.FillShape(gtx.Ops, paper, clip.UniformRRect(right, gtx.Dp(5)).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, cBorder, clip.Stroke{Path: clip.UniformRRect(right, gtx.Dp(5)).Path(gtx.Ops), Width: float32(gtx.Dp(1))}.Op())
		box1 := image.Rect(right.Min.X+gtx.Dp(10), right.Min.Y+gtx.Dp(12), right.Min.X+gtx.Dp(42), right.Min.Y+gtx.Dp(32))
		paint.FillShape(gtx.Ops, withAlpha(cAccent, 0x33), clip.UniformRRect(box1, gtx.Dp(3)).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, cAccent, clip.Stroke{Path: clip.UniformRRect(box1, gtx.Dp(3)).Path(gtx.Ops), Width: float32(gtx.Dp(1.1))}.Op())
		canvas.DrawStroke(gtx.Ops, &document.Stroke{
			Color: inkBlue, Width: float32(gtx.Dp(1.3)),
			Points: ink.Build(ink.Arrow, f32.Pt(float32(box1.Max.X+gtx.Dp(3)), float32(box1.Min.Y+gtx.Dp(10))), f32.Pt(float32(right.Max.X-gtx.Dp(12)), float32(box1.Min.Y+gtx.Dp(10)))),
		})
		for y := right.Min.Y + gtx.Dp(42); y < right.Max.Y-gtx.Dp(8); y += gtx.Dp(8) {
			paint.FillShape(gtx.Ops, color.NRGBA{0x64, 0x74, 0x8b, 0x66}, clip.Rect{Min: image.Pt(right.Min.X+gtx.Dp(10), y), Max: image.Pt(right.Max.X-gtx.Dp(14), y+gtx.Dp(2))}.Op())
		}

		// Centre divider bar with grabber pill.
		paint.FillShape(gtx.Ops, cAccent, clip.UniformRRect(image.Rect(mid-gtx.Dp(2), pad+gtx.Dp(14), mid+gtx.Dp(2), h-pad-gtx.Dp(14)), gtx.Dp(2)).Op(gtx.Ops))

	case "snap":
		// Left: hand-drawn circle -> Arrow -> Right: crisp snapped circle.
		cy := float32(h) / 2
		r1 := float32(gtx.Dp(16))
		lx := float32(w) * 0.28
		rx := float32(w) * 0.72
		canvas.DrawStroke(gtx.Ops, &document.Stroke{
			Color: cMuted, Width: float32(gtx.Dp(1.8)),
			Points: []f32.Point{{X: lx - r1, Y: cy}, {X: lx - r1*0.6, Y: cy - r1*0.9}, {X: lx + r1*0.7, Y: cy - r1*0.7}, {X: lx + r1, Y: cy + r1*0.2}, {X: lx, Y: cy + r1}, {X: lx - r1*0.9, Y: cy + r1*0.1}},
		})
		canvas.DrawStroke(gtx.Ops, &document.Stroke{
			Color: cAccent, Width: float32(gtx.Dp(1.8)),
			Points: ink.Build(ink.Arrow, f32.Pt(lx+r1+float32(gtx.Dp(12)), cy), f32.Pt(rx-r1-float32(gtx.Dp(12)), cy)),
		})
		canvas.DrawStroke(gtx.Ops, &document.Stroke{
			Color: cAccent, Width: float32(gtx.Dp(2)), Fill: withAlpha(cAccent, 0x22),
			Points: ink.Build(ink.Ellipse, f32.Pt(rx-r1, cy-r1), f32.Pt(rx+r1, cy+r1)),
		})

	case "eraser":
		// Two strokes: Whole (faded dashed) vs Precise (gap in middle).
		y1, y2 := float32(h)*0.35, float32(h)*0.68
		x0, x1 := float32(gtx.Dp(18)), float32(w/2-gtx.Dp(14))
		canvas.DrawStroke(gtx.Ops, &document.Stroke{Color: withAlpha(cMuted, 0x55), Style: "dash", Width: float32(gtx.Dp(2.2)), Points: []f32.Point{{X: x0, Y: y1}, {X: x1, Y: y1}}})
		canvas.DrawStroke(gtx.Ops, &document.Stroke{Color: withAlpha(cMuted, 0x55), Style: "dash", Width: float32(gtx.Dp(2.2)), Points: []f32.Point{{X: x0, Y: y2}, {X: x1, Y: y2}}})
		rx0, rx1 := float32(w/2+gtx.Dp(14)), float32(w-gtx.Dp(18))
		mid := (rx0 + rx1) / 2
		canvas.DrawStroke(gtx.Ops, &document.Stroke{Color: cAccent, Width: float32(gtx.Dp(2.4)), Points: []f32.Point{{X: rx0, Y: y1}, {X: mid - float32(gtx.Dp(10)), Y: y1}}})
		canvas.DrawStroke(gtx.Ops, &document.Stroke{Color: cAccent, Width: float32(gtx.Dp(2.4)), Points: []f32.Point{{X: mid + float32(gtx.Dp(10)), Y: y1}, {X: rx1, Y: y1}}})
		canvas.DrawStroke(gtx.Ops, &document.Stroke{Color: cAccent, Width: float32(gtx.Dp(2.4)), Points: []f32.Point{{X: rx0, Y: y2}, {X: rx1, Y: y2}}})

	case "lasso":
		// Selection box with corner handles around a stroke.
		box := image.Rect(w/2-gtx.Dp(48), gtx.Dp(12), w/2+gtx.Dp(48), h-gtx.Dp(12))
		paint.FillShape(gtx.Ops, withAlpha(cAccent, 0x16), clip.Rect(box).Op())
		paint.FillShape(gtx.Ops, cAccent, clip.Stroke{Path: clip.Rect(box).Path(), Width: float32(gtx.Dp(1.4))}.Op())
		hs := gtx.Dp(3)
		for _, pt := range []image.Point{box.Min, {X: box.Max.X, Y: box.Min.Y}, {X: box.Min.X, Y: box.Max.Y}, box.Max} {
			paint.FillShape(gtx.Ops, cAccent, clip.Rect{Min: pt.Sub(image.Pt(hs, hs)), Max: pt.Add(image.Pt(hs, hs))}.Op())
		}

	case "penpanel":
		// Mini pen panel: colour dots + thickness slider.
		swatches := []color.NRGBA{
			{0x1e, 0x29, 0x3b, 0xff}, {0x3b, 0x82, 0xf6, 0xff}, {0xef, 0x44, 0x44, 0xff},
			{0x10, 0xb9, 0x81, 0xff}, {0xf5, 0x9e, 0x0b, 0xff}, {0xa8, 0x55, 0xf7, 0xff},
		}
		dr := gtx.Dp(10)
		gapX := gtx.Dp(26)
		startX := w/2 - (len(swatches)-1)*gapX/2
		cy := h/2 - gtx.Dp(14)
		for i, col := range swatches {
			cx := startX + i*gapX
			c := image.Rect(cx-dr, cy-dr, cx+dr, cy+dr)
			paint.FillShape(gtx.Ops, col, clip.Ellipse(c).Op(gtx.Ops))
			if i == 1 {
				paint.FillShape(gtx.Ops, cWhite, clip.Stroke{Path: clip.Ellipse(c.Inset(-gtx.Dp(2))).Path(gtx.Ops), Width: float32(gtx.Dp(1.5))}.Op())
			}
		}
		// Slider track + knob below.
		sy := h/2 + gtx.Dp(18)
		sx0, sx1 := gtx.Dp(26), w-gtx.Dp(26)
		paint.FillShape(gtx.Ops, withAlpha(cMuted, 0x55), clip.UniformRRect(image.Rect(sx0, sy-gtx.Dp(2), sx1, sy+gtx.Dp(2)), gtx.Dp(2)).Op(gtx.Ops))
		kx := sx0 + (sx1-sx0)*2/3
		paint.FillShape(gtx.Ops, cAccent, clip.UniformRRect(image.Rect(sx0, sy-gtx.Dp(2), kx, sy+gtx.Dp(2)), gtx.Dp(2)).Op(gtx.Ops))
		kr := gtx.Dp(7)
		paint.FillShape(gtx.Ops, cWhite, clip.Ellipse(image.Rect(kx-kr, sy-kr, kx+kr, sy+kr)).Op(gtx.Ops))

	case "pressure":
		// Variable-width tapered stroke showing thin -> thick -> thin pressure.
		cy := float32(h) / 2
		x0, x1 := float32(gtx.Dp(20)), float32(w-gtx.Dp(20))
		var pts []f32.Point
		var widths []float32
		const steps = 28
		for i := 0; i <= steps; i++ {
			t := float64(i) / steps
			x := x0 + float32(t)*(x1-x0)
			y := cy - float32(gtx.Dp(16))*float32(math.Sin(t*2*math.Pi))
			pts = append(pts, f32.Pt(x, y))
			widths = append(widths, float32(gtx.Dp(1))+float32(gtx.Dp(7))*float32(math.Sin(t*math.Pi)))
		}
		canvas.DrawStroke(gtx.Ops, &document.Stroke{Color: cAccent, Width: float32(gtx.Dp(3)), Points: pts, Widths: widths})

	case "linestyles":
		// Four distinct line styles stacked: Solid, Dashed, Dotted, Dash-dot.
		x0, x1 := float32(gtx.Dp(22)), float32(w-gtx.Dp(22))
		styles := []string{"", "dash", "dot", "dashdot"}
		for i, st := range styles {
			y := float32(gtx.Dp(18)) + float32(i)*float32(h-gtx.Dp(36))/3
			canvas.DrawStroke(gtx.Ops, &document.Stroke{
				Color: cAccent, Style: st, Width: float32(gtx.Dp(2.6)),
				Points: []f32.Point{{X: x0, Y: y}, {X: x1, Y: y}},
			})
		}

	case "pen":
		// Flowing fountain-style ink wave.
		var pts []f32.Point
		x0, x1 := float32(gtx.Dp(20)), float32(w-gtx.Dp(20))
		cy := float32(h) / 2
		amp := float32(gtx.Dp(13))
		for i := 0; i <= 32; i++ {
			t := float64(i) / 32
			x := x0 + float32(t)*(x1-x0)
			y := cy - amp*float32(math.Sin(t*3*math.Pi))
			pts = append(pts, f32.Pt(x, y))
		}
		canvas.DrawStroke(gtx.Ops, &document.Stroke{Color: cAccent, Width: float32(gtx.Dp(2.5)), Points: pts})

	case "highlighter":
		// Ruled text lines with a translucent yellow/accent highlight bar over them.
		pad := gtx.Dp(22)
		for _, y := range []int{gtx.Dp(20), gtx.Dp(34), gtx.Dp(48)} {
			paint.FillShape(gtx.Ops, withAlpha(cMuted, 0x55), clip.Rect{Min: image.Pt(pad, y), Max: image.Pt(w-pad, y+gtx.Dp(2))}.Op())
		}
		hl := image.Rect(pad+gtx.Dp(14), gtx.Dp(27), w-pad-gtx.Dp(28), gtx.Dp(42))
		paint.FillShape(gtx.Ops, color.NRGBA{0xff, 0xd5, 0x4f, 0x66}, clip.UniformRRect(hl, gtx.Dp(4)).Op(gtx.Ops))

	case "objects":
		// Individual box + circle, one selected with a tight bounding box.
		bx := image.Rect(w/2-gtx.Dp(60), gtx.Dp(14), w/2-gtx.Dp(6), h-gtx.Dp(14))
		paint.FillShape(gtx.Ops, withAlpha(cAccent, 0x20), clip.Rect(bx).Op())
		paint.FillShape(gtx.Ops, cAccent, clip.Stroke{Path: clip.Rect(bx).Path(), Width: float32(gtx.Dp(1.5))}.Op())
		cx := float32(w/2 + gtx.Dp(38))
		cy, rr := float32(h)/2, float32(gtx.Dp(16))
		canvas.DrawStroke(gtx.Ops, &document.Stroke{Color: cMuted, Width: float32(gtx.Dp(1.6)), Points: ink.Build(ink.Ellipse, f32.Pt(cx-rr, cy-rr), f32.Pt(cx+rr, cy+rr))})

	case "shapes":
		// Mini trio: Rect, Arrow, Triangle.
		s1 := float32(gtx.Dp(14))
		cy := float32(h) / 2
		xA, xB, xC := float32(w)*0.24, float32(w)*0.50, float32(w)*0.76
		canvas.DrawStroke(gtx.Ops, &document.Stroke{Color: cAccent, Width: float32(gtx.Dp(1.8)), Fill: withAlpha(cAccent, 0x22), Points: ink.Build(ink.Rect, f32.Pt(xA-s1, cy-s1), f32.Pt(xA+s1, cy+s1))})
		canvas.DrawStroke(gtx.Ops, &document.Stroke{Color: cText, Width: float32(gtx.Dp(1.8)), Points: ink.Build(ink.Arrow, f32.Pt(xB-s1, cy+s1*0.6), f32.Pt(xB+s1, cy-s1*0.6))})
		canvas.DrawStroke(gtx.Ops, &document.Stroke{Color: cAccent, Width: float32(gtx.Dp(1.8)), Fill: withAlpha(cAccent, 0x22), Points: ink.Build(ink.Triangle, f32.Pt(xC-s1, cy-s1), f32.Pt(xC+s1, cy+s1))})

	case "fill":
		// Closed hexagon filled with accent colour.
		r1 := float32(gtx.Dp(20))
		cx, cy := float32(w)/2, float32(h)/2
		canvas.DrawStroke(gtx.Ops, &document.Stroke{
			Color: cAccent, Width: float32(gtx.Dp(2)), Fill: withAlpha(cAccent, 0x55),
			Points: ink.Build(ink.Hexagon, f32.Pt(cx-r1, cy-r1), f32.Pt(cx+r1, cy+r1)),
		})

	case "text":
		// Text box with "Aa" and ruled/checklist lines.
		box := image.Rect(gtx.Dp(20), gtx.Dp(10), w-gtx.Dp(20), h-gtx.Dp(10))
		paint.FillShape(gtx.Ops, cBorder, clip.Stroke{Path: clip.UniformRRect(box, gtx.Dp(6)).Path(gtx.Ops), Width: float32(gtx.Dp(1.1))}.Op())
		t := op.Offset(image.Pt(box.Min.X+gtx.Dp(12), box.Min.Y+gtx.Dp(11))).Push(gtx.Ops)
		a.rawText(gtx, "Aa", cAccent, 16)
		t.Pop()
		for _, y := range []int{box.Min.Y + gtx.Dp(16), box.Min.Y + gtx.Dp(28)} {
			paint.FillShape(gtx.Ops, withAlpha(cMuted, 0x70), clip.Rect{Min: image.Pt(box.Min.X+gtx.Dp(44), y), Max: image.Pt(box.Max.X-gtx.Dp(16), y+gtx.Dp(2))}.Op())
		}

	case "laser":
		// Glowing red/coral laser dot with a fading trail.
		cy := float32(h) / 2
		x0, x1 := float32(gtx.Dp(26)), float32(w-gtx.Dp(34))
		laserCol := color.NRGBA{0xef, 0x44, 0x44, 0xff}
		canvas.DrawStroke(gtx.Ops, &document.Stroke{
			Color: withAlpha(laserCol, 0x55), Width: float32(gtx.Dp(3)),
			Points: []f32.Point{{X: x0, Y: cy + float32(gtx.Dp(8))}, {X: (x0 + x1) / 2, Y: cy - float32(gtx.Dp(10))}, {X: x1, Y: cy}},
		})
		dotR := gtx.Dp(7)
		c := image.Rect(int(x1)-dotR, int(cy)-dotR, int(x1)+dotR, int(cy)+dotR)
		paint.FillShape(gtx.Ops, withAlpha(laserCol, 0x44), clip.Ellipse(c.Inset(-gtx.Dp(4))).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, laserCol, clip.Ellipse(c).Op(gtx.Ops))

	case "pan":
		// Mini page with 4-way pan arrows.
		cx, cy := float32(w)/2, float32(h)/2
		d := float32(gtx.Dp(18))
		canvas.DrawStroke(gtx.Ops, &document.Stroke{Color: cAccent, Width: float32(gtx.Dp(1.8)), Points: ink.Build(ink.DoubleArrow, f32.Pt(cx-d, cy), f32.Pt(cx+d, cy))})
		canvas.DrawStroke(gtx.Ops, &document.Stroke{Color: cAccent, Width: float32(gtx.Dp(1.8)), Points: ink.Build(ink.DoubleArrow, f32.Pt(cx, cy-d), f32.Pt(cx, cy+d))})

	case "ruler":
		// Ruler rectangle with tick marks and snapped line.
		pad := gtx.Dp(16)
		ruler := image.Rect(pad, gtx.Dp(24), w-pad, h-gtx.Dp(14))
		paint.FillShape(gtx.Ops, withAlpha(cAccent, 0x22), clip.UniformRRect(ruler, gtx.Dp(4)).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, cAccent, clip.Stroke{Path: clip.UniformRRect(ruler, gtx.Dp(4)).Path(gtx.Ops), Width: float32(gtx.Dp(1.2))}.Op())
		for x := ruler.Min.X + gtx.Dp(10); x < ruler.Max.X-gtx.Dp(8); x += gtx.Dp(12) {
			paint.FillShape(gtx.Ops, cAccent, clip.Rect{Min: image.Pt(x, ruler.Min.Y), Max: image.Pt(x+gtx.Dp(1), ruler.Min.Y+gtx.Dp(7))}.Op())
		}
		canvas.DrawStroke(gtx.Ops, &document.Stroke{
			Color: cText, Width: float32(gtx.Dp(2)),
			Points: []f32.Point{{X: float32(ruler.Min.X), Y: float32(ruler.Min.Y - gtx.Dp(6))}, {X: float32(ruler.Max.X), Y: float32(ruler.Min.Y - gtx.Dp(6))}},
		})

	case "setsquare":
		// 90°/45° right-triangle set square with inner cutout.
		x0, y0 := float32(w/2-gtx.Dp(28)), float32(gtx.Dp(10))
		x1, y1 := float32(w/2+gtx.Dp(28)), float32(h-gtx.Dp(10))
		tri := []f32.Point{{X: x0, Y: y0}, {X: x0, Y: y1}, {X: x1, Y: y1}, {X: x0, Y: y0}}
		canvas.DrawStroke(gtx.Ops, &document.Stroke{Color: cAccent, Width: float32(gtx.Dp(1.8)), Fill: withAlpha(cAccent, 0x22), Points: tri})
		// Inner cutout triangle.
		in := float32(gtx.Dp(12))
		inner := []f32.Point{{X: x0 + in*0.7, Y: y0 + in*1.5}, {X: x0 + in*0.7, Y: y1 - in*0.6}, {X: x1 - in*1.7, Y: y1 - in*0.6}, {X: x0 + in*0.7, Y: y0 + in*1.5}}
		canvas.DrawStroke(gtx.Ops, &document.Stroke{Color: cAccent, Width: float32(gtx.Dp(1.1)), Points: inner})

	case "protractor":
		// 180° semi-circular protractor with degree ticks & angle ray.
		cx, cy := float32(w)/2, float32(h-gtx.Dp(12))
		rad := float32(gtx.Dp(44))
		var arc []f32.Point
		for i := 0; i <= 24; i++ {
			ang := math.Pi * float64(i) / 24
			arc = append(arc, f32.Pt(cx-rad*float32(math.Cos(ang)), cy-rad*float32(math.Sin(ang))))
		}
		arc = append(arc, arc[0])
		canvas.DrawStroke(gtx.Ops, &document.Stroke{Color: cAccent, Width: float32(gtx.Dp(1.8)), Fill: withAlpha(cAccent, 0x22), Points: arc})
		// Degree ticks & 45° ray.
		for i := 1; i < 6; i++ {
			ang := math.Pi * float64(i) / 6
			p0 := f32.Pt(cx-(rad-float32(gtx.Dp(5)))*float32(math.Cos(ang)), cy-(rad-float32(gtx.Dp(5)))*float32(math.Sin(ang)))
			p1 := f32.Pt(cx-rad*float32(math.Cos(ang)), cy-rad*float32(math.Sin(ang)))
			canvas.DrawStroke(gtx.Ops, &document.Stroke{Color: cAccent, Width: float32(gtx.Dp(1.1)), Points: []f32.Point{p0, p1}})
		}
		rayAng := math.Pi / 4
		canvas.DrawStroke(gtx.Ops, &document.Stroke{Color: cText, Width: float32(gtx.Dp(1.6)), Points: []f32.Point{{X: cx, Y: cy}, {X: cx + rad*1.1*float32(math.Cos(rayAng)), Y: cy - rad*1.1*float32(math.Sin(rayAng))}}})

	case "calc":
		// Mini calculator with display bar & keypad dots.
		cw := gtx.Dp(56)
		box := image.Rect(w/2-cw, gtx.Dp(8), w/2+cw, h-gtx.Dp(8))
		paint.FillShape(gtx.Ops, withAlpha(cAccent, 0x18), clip.UniformRRect(box, gtx.Dp(6)).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, cAccent, clip.Stroke{Path: clip.UniformRRect(box, gtx.Dp(6)).Path(gtx.Ops), Width: float32(gtx.Dp(1.4))}.Op())
		disp := image.Rect(box.Min.X+gtx.Dp(7), box.Min.Y+gtx.Dp(6), box.Max.X-gtx.Dp(7), box.Min.Y+gtx.Dp(22))
		paint.FillShape(gtx.Ops, withAlpha(cText, 0x16), clip.UniformRRect(disp, gtx.Dp(4)).Op(gtx.Ops))
		t := op.Offset(image.Pt(disp.Min.X+gtx.Dp(8), disp.Min.Y+gtx.Dp(2))).Push(gtx.Ops)
		a.rawText(gtx, "sin(45°)", cText, 11)
		t.Pop()
		for rIdx := 0; rIdx < 2; rIdx++ {
			for cIdx := 0; cIdx < 4; cIdx++ {
				kx := box.Min.X + gtx.Dp(12) + cIdx*gtx.Dp(24)
				ky := disp.Max.Y + gtx.Dp(6) + rIdx*gtx.Dp(12)
				paint.FillShape(gtx.Ops, withAlpha(cMuted, 0x85), clip.UniformRRect(image.Rect(kx, ky, kx+gtx.Dp(16), ky+gtx.Dp(8)), gtx.Dp(2)).Op(gtx.Ops))
			}
		}

	case "zoom":
		// Magnified strip along bottom.
		strip := image.Rect(gtx.Dp(12), gtx.Dp(18), w-gtx.Dp(12), h-gtx.Dp(10))
		paint.FillShape(gtx.Ops, withAlpha(cAccent, 0x1a), clip.UniformRRect(strip, gtx.Dp(6)).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, cAccent, clip.Stroke{Path: clip.UniformRRect(strip, gtx.Dp(6)).Path(gtx.Ops), Width: float32(gtx.Dp(1.4))}.Op())
		canvas.DrawStroke(gtx.Ops, &document.Stroke{
			Color: cText, Width: float32(gtx.Dp(2)),
			Points: []f32.Point{{X: float32(strip.Min.X + gtx.Dp(14)), Y: float32(strip.Max.Y - gtx.Dp(10))}, {X: float32(strip.Min.X + gtx.Dp(34)), Y: float32(strip.Min.Y + gtx.Dp(10))}, {X: float32(strip.Min.X + gtx.Dp(54)), Y: float32(strip.Max.Y - gtx.Dp(10))}},
		})

	case "folders":
		// Folder icon card + #tag pills.
		fbox := image.Rect(w/2-gtx.Dp(54), gtx.Dp(12), w/2-gtx.Dp(4), h-gtx.Dp(12))
		paint.FillShape(gtx.Ops, withAlpha(cAccent, 0x26), clip.UniformRRect(fbox, gtx.Dp(6)).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, cAccent, clip.Stroke{Path: clip.UniformRRect(fbox, gtx.Dp(6)).Path(gtx.Ops), Width: float32(gtx.Dp(1.4))}.Op())
		tag := image.Rect(w/2+gtx.Dp(6), gtx.Dp(22), w/2+gtx.Dp(56), gtx.Dp(42))
		paint.FillShape(gtx.Ops, withAlpha(cAccent, 0x30), clip.UniformRRect(tag, gtx.Dp(10)).Op(gtx.Ops))
		t := op.Offset(image.Pt(tag.Min.X+gtx.Dp(10), tag.Min.Y+gtx.Dp(3))).Push(gtx.Ops)
		a.rawText(gtx, "#notes", cText, 11)
		t.Pop()

	case "palette":
		// Command palette search bar with 2 result rows.
		box := image.Rect(gtx.Dp(16), gtx.Dp(8), w-gtx.Dp(16), h-gtx.Dp(8))
		paint.FillShape(gtx.Ops, withAlpha(cAccent, 0x16), clip.UniformRRect(box, gtx.Dp(6)).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, cAccent, clip.Stroke{Path: clip.UniformRRect(box, gtx.Dp(6)).Path(gtx.Ops), Width: float32(gtx.Dp(1.2))}.Op())
		bar := image.Rect(box.Min.X+gtx.Dp(8), box.Min.Y+gtx.Dp(6), box.Max.X-gtx.Dp(8), box.Min.Y+gtx.Dp(22))
		paint.FillShape(gtx.Ops, withAlpha(cText, 0x14), clip.UniformRRect(bar, gtx.Dp(4)).Op(gtx.Ops))
		for _, y := range []int{bar.Max.Y + gtx.Dp(8), bar.Max.Y + gtx.Dp(19)} {
			paint.FillShape(gtx.Ops, withAlpha(cMuted, 0x65), clip.Rect{Min: image.Pt(box.Min.X+gtx.Dp(10), y), Max: image.Pt(box.Max.X-gtx.Dp(28), y+gtx.Dp(3))}.Op())
		}

	case "export":
		// PDF + PNG file cards with export arrow.
		for i, lbl := range []string{"PDF", "PNG"} {
			x := w/2 - gtx.Dp(54) + i*gtx.Dp(62)
			doc := image.Rect(x, gtx.Dp(12), x+gtx.Dp(46), h-gtx.Dp(12))
			paint.FillShape(gtx.Ops, withAlpha(cAccent, 0x22), clip.UniformRRect(doc, gtx.Dp(5)).Op(gtx.Ops))
			paint.FillShape(gtx.Ops, cAccent, clip.Stroke{Path: clip.UniformRRect(doc, gtx.Dp(5)).Path(gtx.Ops), Width: float32(gtx.Dp(1.3))}.Op())
			t := op.Offset(image.Pt(doc.Min.X+gtx.Dp(10), doc.Min.Y+gtx.Dp(16))).Push(gtx.Ops)
			a.rawText(gtx, lbl, cText, 11.5)
			t.Pop()
		}

	case "live":
		// Two user orbs connected by a live sync arrow.
		cy := float32(h) / 2
		x0, x1 := float32(w/2-gtx.Dp(44)), float32(w/2+gtx.Dp(44))
		r0 := gtx.Dp(11)
		paint.FillShape(gtx.Ops, cAccent, clip.Ellipse(image.Rect(int(x0)-r0, int(cy)-r0, int(x0)+r0, int(cy)+r0)).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, color.NRGBA{0x10, 0xb9, 0x81, 0xff}, clip.Ellipse(image.Rect(int(x1)-r0, int(cy)-r0, int(x1)+r0, int(cy)+r0)).Op(gtx.Ops))
		canvas.DrawStroke(gtx.Ops, &document.Stroke{Color: cText, Width: float32(gtx.Dp(1.6)), Points: ink.Build(ink.DoubleArrow, f32.Pt(x0+float32(r0+4), cy), f32.Pt(x1-float32(r0+4), cy))})

	case "analytics":
		// 4 rising bar-chart columns.
		heights := []int{20, 34, 26, 46}
		for i, bh := range heights {
			x := w/2 - gtx.Dp(42) + i*gtx.Dp(22)
			bar := image.Rect(x, h-gtx.Dp(10)-gtx.Dp(unit.Dp(bh)), x+gtx.Dp(14), h-gtx.Dp(10))
			paint.FillShape(gtx.Ops, withAlpha(cAccent, uint8(0x70+i*0x25)), clip.UniformRRect(bar, gtx.Dp(3)).Op(gtx.Ops))
		}

	case "toolbar":
		// Floating dock pill with tool dots.
		pill := image.Rect(w/2-gtx.Dp(64), h/2-gtx.Dp(14), w/2+gtx.Dp(64), h/2+gtx.Dp(14))
		paint.FillShape(gtx.Ops, withAlpha(cAccent, 0x1c), clip.UniformRRect(pill, gtx.Dp(14)).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, cAccent, clip.Stroke{Path: clip.UniformRRect(pill, gtx.Dp(14)).Path(gtx.Ops), Width: float32(gtx.Dp(1.3))}.Op())
		for i := 0; i < 5; i++ {
			cx := pill.Min.X + gtx.Dp(18) + i*gtx.Dp(23)
			dr := gtx.Dp(5)
			col := cMuted
			if i == 1 {
				col = cAccent
			}
			paint.FillShape(gtx.Ops, col, clip.Ellipse(image.Rect(cx-dr, h/2-dr, cx+dr, h/2+dr)).Op(gtx.Ops))
		}

	case "zoomnav":
		// Page with zoom percentage badge.
		pg := image.Rect(w/2-gtx.Dp(42), gtx.Dp(10), w/2+gtx.Dp(42), h-gtx.Dp(10))
		paint.FillShape(gtx.Ops, withAlpha(cAccent, 0x18), clip.UniformRRect(pg, gtx.Dp(5)).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, cAccent, clip.Stroke{Path: clip.UniformRRect(pg, gtx.Dp(5)).Path(gtx.Ops), Width: float32(gtx.Dp(1.3))}.Op())
		t := op.Offset(image.Pt(w/2-gtx.Dp(18), h/2-gtx.Dp(7))).Push(gtx.Ops)
		a.rawText(gtx, "150%", cText, 12)
		t.Pop()

	case "focus":
		// Clean distraction-free page with subtle corner brackets.
		pg := image.Rect(w/2-gtx.Dp(52), gtx.Dp(10), w/2+gtx.Dp(52), h-gtx.Dp(10))
		paint.FillShape(gtx.Ops, color.NRGBA{0xf8, 0xf7, 0xf2, 0xff}, clip.UniformRRect(pg, gtx.Dp(5)).Op(gtx.Ops))
		canvas.DrawStroke(gtx.Ops, &document.Stroke{
			Color: color.NRGBA{0x1e, 0x40, 0xaf, 0xff}, Width: float32(gtx.Dp(1.8)),
			Points: []f32.Point{{X: float32(pg.Min.X + gtx.Dp(16)), Y: float32(h / 2)}, {X: float32(pg.Max.X - gtx.Dp(16)), Y: float32(h/2 - gtx.Dp(6))}},
		})

	case "shortcuts":
		// Keycap pills.
		for i, k := range []string{"⌘Z", "?"} {
			x := w/2 - gtx.Dp(44) + i*gtx.Dp(52)
			capRect := image.Rect(x, h/2-gtx.Dp(15), x+gtx.Dp(38), h/2+gtx.Dp(15))
			paint.FillShape(gtx.Ops, withAlpha(cAccent, 0x22), clip.UniformRRect(capRect, gtx.Dp(6)).Op(gtx.Ops))
			paint.FillShape(gtx.Ops, cAccent, clip.Stroke{Path: clip.UniformRRect(capRect, gtx.Dp(6)).Path(gtx.Ops), Width: float32(gtx.Dp(1.3))}.Op())
			t := op.Offset(image.Pt(capRect.Min.X+gtx.Dp(10), capRect.Min.Y+gtx.Dp(7))).Push(gtx.Ops)
			a.rawText(gtx, k, cText, 12)
			t.Pop()
		}

	case "radial":
		// Radial orb + 6 surrounding tool nodes.
		cx, cy := w/2, h/2
		orbR := gtx.Dp(8)
		paint.FillShape(gtx.Ops, cAccent, clip.Ellipse(image.Rect(cx-orbR, cy-orbR, cx+orbR, cy+orbR)).Op(gtx.Ops))
		ringR := float64(gtx.Dp(24))
		nr := gtx.Dp(5)
		for i := 0; i < 6; i++ {
			ang := float64(i) * math.Pi / 3
			nx := cx + int(ringR*math.Cos(ang))
			ny := cy + int(ringR*math.Sin(ang))
			paint.FillShape(gtx.Ops, withAlpha(cAccent, 0xaa), clip.Ellipse(image.Rect(nx-nr, ny-nr, nx+nr, ny+nr)).Op(gtx.Ops))
		}

	case "flowchart":
		// Two connected nodes (Rectangle -> Diamond) with smart arrow.
		cy := float32(h) / 2
		s := float32(gtx.Dp(22))
		x1, x2 := float32(w)*0.24, float32(w)*0.76
		canvas.DrawStroke(gtx.Ops, &document.Stroke{
			Color: cAccent, Width: float32(gtx.Dp(2.2)), Fill: withAlpha(cAccent, 0x26),
			Points: ink.Build(ink.Rect, f32.Pt(x1-s, cy-s*0.75), f32.Pt(x1+s, cy+s*0.75)),
		})
		canvas.DrawStroke(gtx.Ops, &document.Stroke{
			Color: cAccent, Width: float32(gtx.Dp(2.2)), Fill: withAlpha(cAccent, 0x26),
			Points: ink.Build(ink.Diamond, f32.Pt(x2-s, cy-s), f32.Pt(x2+s, cy+s)),
		})
		canvas.DrawStroke(gtx.Ops, &document.Stroke{
			Color: cText, Width: float32(gtx.Dp(2)),
			Points: ink.Build(ink.Arrow, f32.Pt(x1+s+float32(gtx.Dp(4)), cy), f32.Pt(x2-s-float32(gtx.Dp(4)), cy)),
		})

	case "table":
		// Structured 3x3 table with shaded header row.
		pad := gtx.Dp(18)
		tb := image.Rect(pad, gtx.Dp(14), w-pad, h-gtx.Dp(14))
		hdr := image.Rect(tb.Min.X, tb.Min.Y, tb.Max.X, tb.Min.Y+tb.Dy()/3)
		paint.FillShape(gtx.Ops, withAlpha(cAccent, 0x33), clip.Rect(hdr).Op())
		paint.FillShape(gtx.Ops, cAccent, clip.Stroke{Path: clip.Rect(tb).Path(), Width: float32(gtx.Dp(1.6))}.Op())
		for i := 1; i <= 2; i++ {
			y := tb.Min.Y + tb.Dy()*i/3
			paint.FillShape(gtx.Ops, cAccent, clip.Rect{Min: image.Pt(tb.Min.X, y), Max: image.Pt(tb.Max.X, y+gtx.Dp(1))}.Op())
			x := tb.Min.X + tb.Dx()*i/3
			paint.FillShape(gtx.Ops, cAccent, clip.Rect{Min: image.Pt(x, tb.Min.Y), Max: image.Pt(x+gtx.Dp(1), tb.Max.Y)}.Op())
		}

	case "graph2d":
		// 2D coordinate axes + plotted sine wave.
		pad := gtx.Dp(16)
		cx, cy := float32(w)/2, float32(h)/2
		canvas.DrawStroke(gtx.Ops, &document.Stroke{
			Color: withAlpha(cMuted, 0x90), Width: float32(gtx.Dp(1.4)),
			Points: []f32.Point{{X: float32(pad), Y: cy}, {X: float32(w - pad), Y: cy}},
		})
		canvas.DrawStroke(gtx.Ops, &document.Stroke{
			Color: withAlpha(cMuted, 0x90), Width: float32(gtx.Dp(1.4)),
			Points: []f32.Point{{X: cx, Y: float32(pad / 2)}, {X: cx, Y: float32(h - pad/2)}},
		})
		var curve []f32.Point
		amp := float32(h/2 - pad)
		for i := 0; i <= 40; i++ {
			t := float64(i) / 40
			x := float32(pad) + float32(t)*float32(w-2*pad)
			y := cy - amp*float32(math.Sin((t-0.5)*3.2*math.Pi))
			curve = append(curve, f32.Pt(x, y))
		}
		canvas.DrawStroke(gtx.Ops, &document.Stroke{Color: cAccent, Width: float32(gtx.Dp(2.6)), Points: curve})

	case "graph3d":
		// 3D isometric axes + surface wave mesh.
		cx, cy := float32(w)/2, float32(h)*0.56
		ax := float32(gtx.Dp(54))
		ay := float32(gtx.Dp(26))
		az := float32(gtx.Dp(42))
		// X, Y, Z axes.
		for _, end := range []f32.Point{{X: cx - ax, Y: cy + ay*0.6}, {X: cx + ax, Y: cy + ay*0.6}, {X: cx, Y: cy - az}} {
			canvas.DrawStroke(gtx.Ops, &document.Stroke{Color: withAlpha(cMuted, 0x90), Width: float32(gtx.Dp(1.3)), Points: []f32.Point{{X: cx, Y: cy}, end}})
		}
		// 3D surface grid lines (5 ribbons).
		for row := -2; row <= 2; row++ {
			var ribbon []f32.Point
			rf := float64(row) * 0.55
			for col := 0; col <= 16; col++ {
				cf := (float64(col)/16 - 0.5) * 2.2
				z := math.Cos(math.Sqrt(cf*cf+rf*rf)*2.2) * float64(gtx.Dp(20))
				sx := cx + float32(cf)*float32(gtx.Dp(38)) - float32(rf)*float32(gtx.Dp(18))
				sy := cy + float32(rf)*float32(gtx.Dp(12)) + float32(cf)*float32(gtx.Dp(6)) - float32(z) - float32(gtx.Dp(8))
				ribbon = append(ribbon, f32.Pt(sx, sy))
			}
			canvas.DrawStroke(gtx.Ops, &document.Stroke{Color: cAccent, Width: float32(gtx.Dp(1.8)), Points: ribbon})
		}

	case "grid":
		// 4 miniature paper pages with ruled lines & ink, and page 2 lifted/reordered.
		pw, ph, gap := gtx.Dp(38), gtx.Dp(52), gtx.Dp(14)
		startX := (w - (4*pw + 3*gap)) / 2
		baseY := (h - ph) / 2
		paper := color.NRGBA{0xf8, 0xf7, 0xf2, 0xff}
		for i := 0; i < 4; i++ {
			x := startX + i*(pw+gap)
			y := baseY
			if i == 1 { // lifted page being dragged
				y -= gtx.Dp(6)
				x += gtx.Dp(4)
				// Dashed target slot underneath.
				slot := image.Rect(startX+2*(pw+gap)-gtx.Dp(4), baseY, startX+2*(pw+gap)+pw-gtx.Dp(4), baseY+ph)
				paint.FillShape(gtx.Ops, withAlpha(cAccent, 0x12), clip.UniformRRect(slot, gtx.Dp(4)).Op(gtx.Ops))
			}
			pr := image.Rect(x, y, x+pw, y+ph)
			paint.FillShape(gtx.Ops, paper, clip.UniformRRect(pr, gtx.Dp(4)).Op(gtx.Ops))
			border := cBorder
			bw := float32(gtx.Dp(1))
			if i == 1 {
				border = cAccent
				bw = float32(gtx.Dp(1.8))
			}
			paint.FillShape(gtx.Ops, border, clip.Stroke{Path: clip.UniformRRect(pr, gtx.Dp(4)).Path(gtx.Ops), Width: bw}.Op())
			for ly := pr.Min.Y + gtx.Dp(10); ly < pr.Max.Y-gtx.Dp(8); ly += gtx.Dp(8) {
				paint.FillShape(gtx.Ops, color.NRGBA{0x94, 0xa3, 0xb8, 0x70}, clip.Rect{Min: image.Pt(pr.Min.X+gtx.Dp(5), ly), Max: image.Pt(pr.Max.X-gtx.Dp(5), ly+1)}.Op())
			}
			// Tiny ink stroke on each page.
			canvas.DrawStroke(gtx.Ops, &document.Stroke{
				Color: color.NRGBA{0x1e, 0x40, 0xaf, 0xcc}, Width: float32(gtx.Dp(1.3)),
				Points: []f32.Point{{X: float32(pr.Min.X + gtx.Dp(7)), Y: float32(pr.Min.Y + gtx.Dp(18))}, {X: float32(pr.Max.X - gtx.Dp(9)), Y: float32(pr.Min.Y + gtx.Dp(15))}},
			})
		}
		// Curved reorder arrow from page 2 to page 3.
		ax0 := float32(startX + pw + gap + pw/2)
		ax1 := float32(startX + 2*(pw+gap) + pw/2)
		ay := float32(baseY - gtx.Dp(2))
		canvas.DrawStroke(gtx.Ops, &document.Stroke{
			Color: cAccent, Width: float32(gtx.Dp(1.6)),
			Points: ink.Build(ink.Arrow, f32.Pt(ax0, ay), f32.Pt(ax1, ay+float32(gtx.Dp(6)))),
		})

	case "media":
		// Left: framed landscape photo with crop corner handles. Right: colourful stickers.
		pad := gtx.Dp(10)
		// Photo card.
		imgBox := image.Rect(w/2-gtx.Dp(88), pad, w/2-gtx.Dp(10), h-pad)
		paint.FillShape(gtx.Ops, color.NRGBA{0x38, 0xbd, 0xf8, 0x55}, clip.UniformRRect(imgBox, gtx.Dp(5)).Op(gtx.Ops))
		// Mountains inside photo.
		mtn := []f32.Point{
			{X: float32(imgBox.Min.X + 4), Y: float32(imgBox.Max.Y - 4)},
			{X: float32(imgBox.Min.X + imgBox.Dx()/3), Y: float32(imgBox.Min.Y + imgBox.Dy()/2)},
			{X: float32(imgBox.Min.X + imgBox.Dx()*2/3), Y: float32(imgBox.Max.Y - 12)},
			{X: float32(imgBox.Max.X - 6), Y: float32(imgBox.Min.Y + imgBox.Dy()*2/5)},
			{X: float32(imgBox.Max.X - 4), Y: float32(imgBox.Max.Y - 4)},
			{X: float32(imgBox.Min.X + 4), Y: float32(imgBox.Max.Y - 4)},
		}
		canvas.DrawStroke(gtx.Ops, &document.Stroke{Color: color.NRGBA{0x02, 0x84, 0xc7, 0xff}, Width: float32(gtx.Dp(1.3)), Fill: color.NRGBA{0x0e, 0xa5, 0xe9, 0x44}, Points: mtn})
		// Sun.
		sunR := gtx.Dp(5)
		sunC := image.Pt(imgBox.Min.X+gtx.Dp(14), imgBox.Min.Y+gtx.Dp(14))
		paint.FillShape(gtx.Ops, color.NRGBA{0xfb, 0xbf, 0x24, 0xff}, clip.Ellipse(image.Rect(sunC.X-sunR, sunC.Y-sunR, sunC.X+sunR, sunC.Y+sunR)).Op(gtx.Ops))
		// Crop frame + corner handles.
		paint.FillShape(gtx.Ops, cAccent, clip.Stroke{Path: clip.UniformRRect(imgBox, gtx.Dp(5)).Path(gtx.Ops), Width: float32(gtx.Dp(1.5))}.Op())
		hs := gtx.Dp(3)
		for _, pt := range []image.Point{imgBox.Min, {X: imgBox.Max.X, Y: imgBox.Min.Y}, {X: imgBox.Min.X, Y: imgBox.Max.Y}, imgBox.Max} {
			paint.FillShape(gtx.Ops, cWhite, clip.Rect{Min: pt.Sub(image.Pt(hs, hs)), Max: pt.Add(image.Pt(hs, hs))}.Op())
		}

		// Right: Stickers (golden star + pink badge).
		st1 := f32.Pt(float32(w/2+gtx.Dp(26)), float32(h/2-gtx.Dp(2)))
		sr := float32(gtx.Dp(18))
		canvas.DrawStroke(gtx.Ops, &document.Stroke{
			Color: color.NRGBA{0xf5, 0x9e, 0x0b, 0xff}, Width: float32(gtx.Dp(1.8)), Fill: color.NRGBA{0xfb, 0xbf, 0x24, 0xcc},
			Points: ink.Build(ink.Star, f32.Pt(st1.X-sr, st1.Y-sr), f32.Pt(st1.X+sr, st1.Y+sr)),
		})
		st2 := image.Pt(w/2+gtx.Dp(66), h/2+gtx.Dp(4))
		br := gtx.Dp(14)
		badge := image.Rect(st2.X-br, st2.Y-br, st2.X+br, st2.Y+br)
		paint.FillShape(gtx.Ops, color.NRGBA{0xec, 0x48, 0x99, 0xdd}, clip.Ellipse(badge).Op(gtx.Ops))
		paint.FillShape(gtx.Ops, cWhite, clip.Stroke{Path: clip.Ellipse(badge).Path(gtx.Ops), Width: float32(gtx.Dp(1.8))}.Op())
	}
	return D{Size: r.Max}
}

func (a *App) guideBadge(gtx C, text string) D {
	m := recordWidget(gtx, func(gtx C) D {
		return layout.Inset{Top: 2, Bottom: 2, Left: 7, Right: 7}.Layout(gtx, func(gtx C) D {
			return a.text(gtx, text, cText, 11)
		})
	})
	r := image.Rectangle{Max: m.dims.Size}
	paint.FillShape(gtx.Ops, withAlpha(cAccent, 0x26), clip.UniformRRect(r, gtx.Dp(5)).Op(gtx.Ops))
	m.call.Add(gtx.Ops)
	return D{Size: r.Max}
}

// Keep unused color import satisfied when no direct NRGBA literal is used.
var _ color.NRGBA
