package ui

import "testing"

func TestLightAndDarkThemes(t *testing.T) {
	light := LightTheme()
	if light.Name != "light" {
		t.Fatalf("light name = %q", light.Name)
	}
	if light.Background == "" || light.Surface == "" || light.Ink == "" ||
		light.Muted == "" || light.Accent == "" || light.Danger == "" {
		t.Fatal("light theme has an empty color")
	}
	if light.Radius <= 0 || light.Gap <= 0 {
		t.Fatalf("light spacing = %d/%d, want positive", light.Radius, light.Gap)
	}

	dark := DarkTheme()
	if dark.Name != "dark" {
		t.Fatalf("dark name = %q", dark.Name)
	}
	if dark.Background == dark.Surface {
		t.Fatal("dark background and surface must differ")
	}
	if dark.Ink == light.Ink {
		t.Fatal("dark ink must differ from light ink")
	}
	if dark.Radius != light.Radius || dark.Gap != light.Gap {
		t.Fatal("themes must share the spacing scale")
	}
}

func TestThemeByName(t *testing.T) {
	if got := ThemeByName("dark").Name; got != "dark" {
		t.Fatalf("ThemeByName(dark) = %q", got)
	}
	if got := ThemeByName(" DARK ").Name; got != "dark" {
		t.Fatalf("ThemeByName( DARK ) = %q", got)
	}
	if got := ThemeByName("sepia").Name; got != "light" {
		t.Fatalf("ThemeByName(sepia) = %q, want light", got)
	}
	if got := ThemeByName("").Name; got != "light" {
		t.Fatalf("ThemeByName(empty) = %q, want light", got)
	}
}
