package ui

import (
	"image/color"

	"gioui.org/unit"
)

// Material 3 compact metrics used by the phone UI. These are deliberately
// phone-only: the desktop and tablet copies keep their existing spacing.
const (
	m3TouchTarget      = unit.Dp(48)
	m3RadiusExtraSmall = unit.Dp(4)
	m3RadiusSmall      = unit.Dp(8)
	m3RadiusMedium     = unit.Dp(12)
	m3RadiusLarge      = unit.Dp(16)
	m3RadiusExtraLarge = unit.Dp(28)
)

// m3PrimaryContainer is the tonal container used for selected navigation,
// buttons and cards. It follows the active light/dark theme and accent.
func m3PrimaryContainer() color.NRGBA {
	return blend(cSurface2, cAccent, 0.32)
}

// m3SecondaryContainer is a quieter tonal surface for drawers and cards.
func m3SecondaryContainer() color.NRGBA {
	return blend(cSurface2, cText, 0.10)
}

// m3SurfaceContainerHigh is the elevated surface used by search and sheets.
func m3SurfaceContainerHigh() color.NRGBA {
	return blend(cSurface2, cText, 0.06)
}

// m3OnPrimary chooses a readable foreground for the active accent.
func m3OnPrimary(bg color.NRGBA) color.NRGBA {
	y := 0.2126*float32(bg.R) + 0.7152*float32(bg.G) + 0.0722*float32(bg.B)
	if y > 180 {
		return color.NRGBA{0x1b, 0x1b, 0x1f, 0xff}
	}
	return cWhite
}

// m3StateLayer applies Material's hover and pressed tonal overlays.
func m3StateLayer(base color.NRGBA, hover, press float32) color.NRGBA {
	return blend(base, cText, 0.08*hover+0.12*press)
}
