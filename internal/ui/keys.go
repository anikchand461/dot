package ui

import (
	"runtime"
	"strings"
	"sync"

	"gioui.org/io/key"
)

// Keyboard shortcuts people can change. Each action has one key (or
// none); a key belongs to at most one action. Keys that stay fixed
// (copy/paste, zoom, Esc…) are reserved, so nothing can take them.

type action string

const (
	actHome        action = "home"
	actFind        action = "find"
	actNew         action = "new"
	actNewWindow   action = "newWindow"
	actOpen        action = "open"
	actSave        action = "save"
	actSaveAs      action = "saveAs"
	actExport      action = "export"
	actUndo        action = "undo"
	actRedo        action = "redo"
	actRedoAlt     action = "redoAlt"
	actDuplicate   action = "duplicate"
	actGroup       action = "group"
	actUngroup     action = "ungroup"
	actFront       action = "front"
	actBack        action = "back"
	actLock        action = "lock"
	actLink        action = "link"
	actSelect      action = "toolSelect"
	actArrow       action = "toolObjects"
	actPen         action = "toolPen"
	actHighlighter action = "toolHighlighter"
	actEraser      action = "toolEraser"
	actShapes      action = "toolShapes"
	actFill        action = "toolFill"
	actText        action = "toolText"
	actLaser       action = "toolLaser"
	actHand        action = "toolHand"
	actEyedropper  action = "eyedropper"
	actZoomWin     action = "zoomWindow"
	actThinner     action = "thinner"
	actThicker     action = "thicker"
	actFocus       action = "focus"
	actHelp        action = "shortcuts"
	actSettings    action = "settings"
)

// binding is a key with its modifiers. The zero binding means no key.
type binding struct {
	Mods key.Modifiers
	Name key.Name
}

// keyMods are the modifiers a binding can use.
const keyMods = key.ModCtrl | key.ModCommand | key.ModShift | key.ModAlt | key.ModSuper

func kb(mods key.Modifiers, name key.Name) binding { return binding{mods, name} }

const (
	kSC    = key.ModShortcut
	kShift = key.ModShift
)

type actionDef struct {
	id    action
	group string
	label string
	def   binding
}

var actionDefs = []actionDef{
	{actHome, "Notebooks", "Go to Home (saves first)", kb(kSC, "H")},
	{actFind, "Notebooks", "Find in the PDF · search notebooks on Home", kb(kSC, "F")},
	{actNew, "Notebooks", "New notebook", kb(kSC, "N")},
	{actNewWindow, "Notebooks", "New window", kb(kSC|kShift, "N")},
	{actOpen, "Notebooks", "Open…", kb(kSC, "O")},
	{actSave, "Notebooks", "Save", kb(kSC, "S")},
	{actSaveAs, "Notebooks", "Save as…", kb(kSC|kShift, "S")},
	{actExport, "Notebooks", "Export PDF", kb(kSC, "E")},

	{actUndo, "Edit", "Undo", kb(kSC, "Z")},
	{actRedo, "Edit", "Redo", kb(kSC|kShift, "Z")},
	{actRedoAlt, "Edit", "Redo (second key)", kb(kSC, "Y")},
	{actDuplicate, "Edit", "Duplicate selection", kb(kSC, "D")},
	{actGroup, "Edit", "Group selection", kb(kSC, "G")},
	{actUngroup, "Edit", "Ungroup", kb(kSC|kShift, "G")},
	{actFront, "Edit", "Bring to front", kb(kSC, "]")},
	{actBack, "Edit", "Send to back", kb(kSC, "[")},
	{actLock, "Edit", "Lock in place", kb(kSC|kShift, "L")},
	{actLink, "Edit", "Link…", kb(kSC, "K")},

	{actSelect, "Tools", "Select (lasso)", kb(0, "V")},
	{actArrow, "Tools", "Select objects", kb(0, "A")},
	{actPen, "Tools", "Pen", kb(0, "P")},
	{actHighlighter, "Tools", "Highlighter", kb(0, "H")},
	{actEraser, "Tools", "Eraser", kb(0, "E")},
	{actShapes, "Tools", "Shapes", kb(0, "S")},
	{actFill, "Tools", "Fill", kb(0, "B")},
	{actText, "Tools", "Text", kb(0, "T")},
	{actLaser, "Tools", "Laser pointer", kb(0, "L")},
	{actHand, "Tools", "Pan", kb(0, "G")},
	{actEyedropper, "Tools", "Eyedropper", kb(0, "I")},
	{actThinner, "Tools", "Thinner", kb(0, "[")},
	{actThicker, "Tools", "Thicker", kb(0, "]")},

	{actZoomWin, "View", "Zoom writing window", kb(0, "Z")},
	{actFocus, "View", "Focus mode", kb(0, "F")},
	{actHelp, "View", "Keyboard shortcuts", kb(kShift, "/")},
	{actSettings, "View", "Settings", kb(kSC, ",")},
}

// fixedKey is a key that can't be changed, shown in the shortcuts sheet.
type fixedKey struct {
	keys  []binding
	label string
}

var fixedKeys = []fixedKey{
	{[]binding{kb(kSC, "C"), kb(kSC, "X"), kb(kSC, "V")}, "Copy · cut · paste"},
	{[]binding{kb(kSC, "A")}, "Select all on page"},
	{[]binding{kb(kSC, "="), kb(kSC, "-"), kb(kSC, "0")}, "Zoom in · out · fit"},
	{[]binding{kb(kSC, key.NameLeftArrow), kb(kSC, key.NameUpArrow), kb(kSC, key.NameRightArrow), kb(kSC, key.NameDownArrow)}, "Add a connected box next to the selected one"},
	{[]binding{kb(0, "1"), kb(0, "8")}, "Favourite pens 1 … 8"},
	{[]binding{kb(0, key.NamePageUp), kb(0, key.NamePageDown)}, "Previous / next page"},
	{[]binding{kb(0, key.NameDeleteBackward)}, "Delete the selection"},
	{[]binding{kb(0, key.NameSpace)}, "Hold to pan with any tool"},
	{[]binding{kb(0, key.NameEscape)}, "Close panels · clear the selection"},
	{[]binding{kb(0, key.NameReturn), kb(kSC, "G"), kb(kSC|kShift, "G")}, "Next / previous match while the find bar is open"},
}

// reserved says what a key is kept for, or "" if it is free to use.
func reserved(b binding) string {
	m, n := b.Mods, b.Name
	switch {
	case m == kSC && (n == "C" || n == "X" || n == "V"):
		return map[key.Name]string{"C": "Copy", "X": "Cut", "V": "Paste"}[n]
	case m == kSC && n == "A":
		return "Select all"
	case (m == kSC || m == kSC|kShift) && (n == "=" || n == "+" || n == "-" || n == "0"):
		return "Zoom"
	case m == kSC && (n == key.NameLeftArrow || n == key.NameRightArrow || n == key.NameUpArrow || n == key.NameDownArrow):
		return "Add a connected box"
	case m == 0 && len(n) == 1 && n[0] >= '1' && n[0] <= '8':
		return "Favourite pen " + string(n)
	case m == 0 && (n == key.NamePageUp || n == key.NamePageDown):
		return "Previous / next page"
	case m == 0 && (n == key.NameDeleteBackward || n == key.NameDeleteForward):
		return "Delete the selection"
	case m == 0 && (n == key.NameSpace || n == key.NameEscape || n == key.NameReturn || n == key.NameEnter || n == key.NameTab):
		return map[key.Name]string{key.NameSpace: "Pan", key.NameEscape: "Close / cancel", key.NameReturn: "Confirm",
			key.NameEnter: "Confirm", key.NameTab: "Moving between fields"}[n]
	case n == key.NameTab || n == key.NameSpace && m == kSC:
		return "the system"
	case runtime.GOOS == "darwin" && m == key.ModCommand && (n == "Q" || n == "W" || n == "M" || n == "`"):
		return map[key.Name]string{"Q": "Quit", "W": "Close window", "M": "Minimise", "`": "Switch windows"}[n]
	case runtime.GOOS != "darwin" && m == key.ModAlt && n == key.NameF4:
		return "Close window"
	}
	return ""
}

// isModifierKey: pressing Shift alone etc. is not a shortcut.
func isModifierKey(n key.Name) bool {
	return n == key.NameShift || n == key.NameCtrl || n == key.NameAlt || n == key.NameSuper || n == key.NameCommand || n == ""
}

// String is how a binding is stored: "Shortcut Shift G". Shortcut is ⌘ on
// macOS and Ctrl elsewhere, so settings carry over between the two.
func (b binding) String() string {
	if b.Name == "" {
		return ""
	}
	var p []string
	m := b.Mods
	if m.Contain(key.ModShortcut) {
		p, m = append(p, "Shortcut"), m&^key.ModShortcut
	}
	for _, x := range []struct {
		m key.Modifiers
		s string
	}{{key.ModCtrl, "Ctrl"}, {key.ModCommand, "Cmd"}, {key.ModAlt, "Alt"}, {key.ModShift, "Shift"}, {key.ModSuper, "Super"}} {
		if m.Contain(x.m) {
			p = append(p, x.s)
		}
	}
	return strings.Join(append(p, string(b.Name)), " ")
}

func parseBinding(s string) (binding, bool) {
	f := strings.Fields(s)
	if len(f) == 0 {
		return binding{}, s == ""
	}
	var b binding
	for _, t := range f[:len(f)-1] {
		m, ok := map[string]key.Modifiers{"Shortcut": key.ModShortcut, "Ctrl": key.ModCtrl, "Cmd": key.ModCommand,
			"Alt": key.ModAlt, "Shift": key.ModShift, "Super": key.ModSuper}[t]
		if !ok {
			return binding{}, false
		}
		b.Mods |= m
	}
	b.Name = key.Name(f[len(f)-1])
	return b, !isModifierKey(b.Name)
}

// label shows a binding the platform's way: ⇧⌘G on a Mac, Ctrl+Shift+G
// elsewhere.
func (b binding) label() string {
	if b.Name == "" {
		return "—"
	}
	name := map[key.Name]string{key.NameReturn: "↵", key.NameEnter: "↵", key.NameEscape: "Esc",
		key.NamePageUp: "PgUp", key.NamePageDown: "PgDn", key.NameDeleteBackward: "⌫", key.NameDeleteForward: "⌦",
		key.NameHome: "Home", key.NameEnd: "End"}[b.Name]
	if name == "" {
		name = string(b.Name)
	}
	if b.Name == "/" && b.Mods == key.ModShift {
		return "?"
	}
	if runtime.GOOS == "darwin" {
		var s string
		for _, x := range []struct {
			m key.Modifiers
			s string
		}{{key.ModCtrl, "⌃"}, {key.ModAlt, "⌥"}, {key.ModShift, "⇧"}, {key.ModCommand, "⌘"}, {key.ModSuper, "◆"}} {
			if b.Mods.Contain(x.m) {
				s += x.s
			}
		}
		return s + name
	}
	var p []string
	for _, x := range []struct {
		m key.Modifiers
		s string
	}{{key.ModCtrl, "Ctrl"}, {key.ModAlt, "Alt"}, {key.ModShift, "Shift"}, {key.ModSuper, "Win"}, {key.ModCommand, "Cmd"}} {
		if b.Mods.Contain(x.m) {
			p = append(p, x.s)
		}
	}
	return strings.Join(append(p, name), "+")
}

// keymap is shared by all windows (they are one process).
var keymap struct {
	sync.RWMutex
	m    map[action]binding
	once sync.Once
}

func defaultKey(id action) binding {
	for _, d := range actionDefs {
		if d.id == id {
			return d.def
		}
	}
	return binding{}
}

// buildKeymap is the defaults with saved changes on top. A saved key that
// is no longer usable is ignored; where a saved key lands on another
// action's default, the default gives way (that action has no key).
func buildKeymap(saved map[string]string) map[action]binding {
	m := map[action]binding{}
	custom := map[action]bool{}
	for _, d := range actionDefs {
		m[d.id] = d.def
		if s, ok := saved[string(d.id)]; ok {
			if b, ok := parseBinding(s); ok && (b.Name == "" || reserved(b) == "") {
				m[d.id], custom[d.id] = b, true
			}
		}
	}
	owner := map[binding]action{}
	for _, d := range actionDefs { // custom keys first: they win
		if b := m[d.id]; custom[d.id] && b.Name != "" {
			if _, taken := owner[b]; taken {
				m[d.id] = binding{}
				continue
			}
			owner[b] = d.id
		}
	}
	for _, d := range actionDefs {
		if b := m[d.id]; !custom[d.id] && b.Name != "" {
			if _, taken := owner[b]; taken {
				m[d.id] = binding{}
				continue
			}
			owner[b] = d.id
		}
	}
	return m
}

// initKeymap loads the saved shortcuts, once per process.
func initKeymap(saved map[string]string) {
	keymap.once.Do(func() {
		m := buildKeymap(saved)
		keymap.Lock()
		keymap.m = m
		keymap.Unlock()
	})
}

func keyOf(id action) binding {
	keymap.RLock()
	defer keymap.RUnlock()
	if keymap.m == nil {
		return defaultKey(id)
	}
	return keymap.m[id]
}

// keyLabel is the key for id as shown in menus and tooltips ("" if none).
func keyLabel(id action) string {
	if b := keyOf(id); b.Name != "" {
		return b.label()
	}
	return ""
}

// tip adds id's key to a tooltip: "Undo  ⌘Z".
func tip(text string, id action) string {
	if l := keyLabel(id); l != "" {
		return text + "  " + l
	}
	return text
}

// actionFor finds the action a key press is for.
func actionFor(b binding) (action, bool) {
	if b.Name == "" {
		return "", false
	}
	keymap.RLock()
	defer keymap.RUnlock()
	for _, d := range actionDefs {
		bb, ok := keymap.m[d.id]
		if keymap.m == nil {
			bb, ok = d.def, true
		}
		if ok && bb == b {
			return d.id, true
		}
	}
	return "", false
}

// keyOwner is the action other than id that uses b, if any.
func keyOwner(b binding, id action) (action, bool) {
	a, ok := actionFor(b)
	return a, ok && a != id
}

func setKey(id action, b binding) {
	keymap.Lock()
	defer keymap.Unlock()
	if keymap.m == nil {
		keymap.m = buildKeymap(nil)
	}
	keymap.m[id] = b
}

// resetKeys puts every shortcut back to its default.
func resetKeys() {
	keymap.Lock()
	keymap.m = buildKeymap(nil)
	keymap.Unlock()
}

// keyChanges is what settings store: only the keys changed from the
// defaults ("" for an action whose key was removed).
func keyChanges() map[string]string {
	keymap.RLock()
	defer keymap.RUnlock()
	if keymap.m == nil {
		return nil
	}
	out := map[string]string{}
	for _, d := range actionDefs {
		if b := keymap.m[d.id]; b != d.def {
			out[string(d.id)] = b.String()
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func actionLabel(id action) string {
	for _, d := range actionDefs {
		if d.id == id {
			return d.label
		}
	}
	return string(id)
}

// keyFilters asks for every key a shortcut uses.
func keyFilters() []key.Filter {
	keymap.RLock()
	defer keymap.RUnlock()
	var out []key.Filter
	for _, d := range actionDefs {
		b := d.def
		if keymap.m != nil {
			b = keymap.m[d.id]
		}
		if b.Name != "" {
			out = append(out, key.Filter{Required: b.Mods, Name: b.Name})
		}
	}
	return out
}

// modName is the shortcut modifier's name for prose: "⌘" or "Ctrl".
func modName() string {
	if runtime.GOOS == "darwin" {
		return "⌘"
	}
	return "Ctrl"
}
