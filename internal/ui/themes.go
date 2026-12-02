package ui

import (
	"image/color"

	"gioui.org/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"

	"dot/internal/canvas"
	"dot/internal/settings"
)

var (
	gSun  = iconGlyph(icons.ImageWBSunny)
	gMoon = iconGlyph(icons.ImageBrightness3)
)

// toggleTheme switches between light and dark everywhere, and keeps it.
func (a *App) toggleTheme() {
	applyTheme(!lightTheme, a.th)
	a.cfg.Theme = themeName(lightTheme)
	settings.Save(a.collectSettings())
	if a.pane != nil { // a split view's other side shares the window
		a.pane.cfg.Theme = a.cfg.Theme
	}
}

// Light and dark themes. Every screen draws with the colours below
// (cText, cardBG, …), read fresh each frame, so switching the theme
// changes the whole app at once: Home, Analytics, the toolbar, panels,
// dialogs, the desk around the pages. Paper keeps the colour it was given.

type palette struct {
	surface, surface2, border, text, muted, shadow        color.NRGBA
	homeBG, cardBG, cardHover, cardLine, cardLineHi, well color.NRGBA
	desk                                                  color.NRGBA
}

var darkPalette = palette{
	surface: rgb(0x222329), surface2: rgb(0x2e2f38), border: rgb(0x3a3b45),
	text: rgb(0xececf1), muted: rgb(0x9a9ba8), shadow: color.NRGBA{0, 0, 0, 0x55},
	homeBG: rgb(0x141519), cardBG: rgb(0x1c1d23), cardHover: rgb(0x212229),
	cardLine: rgb(0x2a2b33), cardLineHi: rgb(0x4a4b58), well: rgb(0x17181d),
	desk: rgb(0x17181c),
}

var lightPalette = palette{
	surface: rgb(0xffffff), surface2: rgb(0xf0eff5), border: rgb(0xdedde8),
	text: rgb(0x1d1c26), muted: rgb(0x6c6b7b), shadow: color.NRGBA{0x20, 0x1c, 0x40, 0x26},
	homeBG: rgb(0xf6f5fa), cardBG: rgb(0xffffff), cardHover: rgb(0xfaf9ff),
	cardLine: rgb(0xe6e4ef), cardLineHi: rgb(0xc9c5dd), well: rgb(0xefeef5),
	desk: rgb(0xe4e3ea),
}

func rgb(v uint32) color.NRGBA {
	return color.NRGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 0xff}
}

// lightTheme is true while the light theme is on.
var lightTheme bool

// applyTheme switches every colour of the app to the light or dark theme.
func applyTheme(light bool, th *material.Theme) {
	p := darkPalette
	if light {
		p = lightPalette
	}
	lightTheme = light
	cSurface, cSurface2, cBorder, cText, cMuted, cShadow = p.surface, p.surface2, p.border, p.text, p.muted, p.shadow
	homeBG, cardBG, cardHover, cardLine, cardLineHi, previewWell = p.homeBG, p.cardBG, p.cardHover, p.cardLine, p.cardLineHi, p.well
	canvas.SetLightDesk(light, p.desk)
	if th != nil {
		th.Palette.Fg, th.Palette.Bg = cText, cSurface
	}
}

// themeName is how settings keep it.
func themeName(light bool) string {
	if light {
		return "light"
	}
	return "dark"
}
