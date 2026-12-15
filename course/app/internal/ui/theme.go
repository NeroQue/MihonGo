package ui

import "strings"

// Theme is the visual language of the app. The values are plain hex strings so
// the model can be tested without a display; the Fyne layer converts them to
// color.NRGBA.
type Theme struct {
	Name       string
	Background string
	Surface    string
	Ink        string
	Muted      string
	Accent     string
	Danger     string
	Radius     int
	Gap        int
}

// LightTheme is warm paper, not pure white. One teal accent carries selection
// and progress; red is kept for destructive actions only.
func LightTheme() Theme {
	return Theme{
		Name:       "light",
		Background: "#F7F3EA",
		Surface:    "#FFFFFF",
		Ink:        "#1E1B16",
		Muted:      "#6F6A61",
		Accent:     "#2F6F62",
		Danger:     "#A33A2A",
		Radius:     12,
		Gap:        16,
	}
}

// DarkTheme keeps the same accent family and raises contrast without using
// pure black or pure white.
func DarkTheme() Theme {
	return Theme{
		Name:       "dark",
		Background: "#14120F",
		Surface:    "#1E1B17",
		Ink:        "#F4EFE6",
		Muted:      "#A8A094",
		Accent:     "#7BC4B2",
		Danger:     "#E07A66",
		Radius:     12,
		Gap:        16,
	}
}

// ThemeByName returns the named theme. Unknown or empty names fall back to
// light so a bad settings file cannot leave the app unstyled.
func ThemeByName(name string) Theme {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "dark":
		return DarkTheme()
	default:
		return LightTheme()
	}
}
