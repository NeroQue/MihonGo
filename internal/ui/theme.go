package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

type MihonTheme struct {
	fyne.Theme
}

func NewMihonTheme() *MihonTheme {
	return &MihonTheme{theme.DefaultTheme()}
}

// NewMihonThemeWithVariant creates a MihonTheme that always uses the specified variant
func NewMihonThemeWithVariant(variant fyne.ThemeVariant) *MihonThemeWithVariant {
	return &MihonThemeWithVariant{
		MihonTheme: *NewMihonTheme(),
		variant:    variant,
	}
}

// MihonThemeWithVariant is a theme that always uses a specific variant
type MihonThemeWithVariant struct {
	MihonTheme
	variant fyne.ThemeVariant
}

func (t *MihonThemeWithVariant) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	// Always use the specified variant regardless of the parameter
	return t.MihonTheme.Color(name, t.variant)
}

func (t *MihonTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		if variant == theme.VariantDark {
			return color.NRGBA{R: 18, G: 18, B: 18, A: 255}
		}
		return color.NRGBA{R: 250, G: 250, B: 250, A: 255}
	case theme.ColorNameForeground:
		if variant == theme.VariantDark {
			return color.NRGBA{R: 240, G: 240, B: 240, A: 255}
		}
		return color.NRGBA{R: 33, G: 33, B: 33, A: 255}
	case theme.ColorNamePrimary:
		return color.NRGBA{R: 0, G: 120, B: 215, A: 255}
	case theme.ColorNameHover:
		return color.NRGBA{R: 0, G: 100, B: 180, A: 255}
	case theme.ColorNamePressed:
		return color.NRGBA{R: 0, G: 80, B: 150, A: 255}
	case theme.ColorNameScrollBar:
		return color.NRGBA{R: 200, G: 200, B: 200, A: 255}
	case theme.ColorNameShadow:
		return color.NRGBA{R: 0, G: 0, B: 0, A: 25}
	}
	return t.Theme.Color(name, variant)
}

func (t *MihonTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNamePadding:
		return 8
	case theme.SizeNameScrollBar:
		return 8
	case theme.SizeNameScrollBarSmall:
		return 4
	case theme.SizeNameText:
		return 14
	case theme.SizeNameInputBorder:
		return 1
	}
	return t.Theme.Size(name)
}

func (t *MihonTheme) Font(style fyne.TextStyle) fyne.Resource {
	if style.Bold {
		return theme.DefaultTheme().Font(style)
	}
	return theme.DefaultTheme().Font(style)
}

func (t *MihonTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return t.Theme.Icon(name)
}
