package ui

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
)

func newBundledThemeTestManager(t *testing.T, filename string) (*themeManager, *backend.App) {
	t.Helper()
	previous := currentThemeManager
	t.Cleanup(func() { currentThemeManager = previous })
	app := &backend.App{Config: backend.DefaultConfig("test")}
	app.Config.Theme.ThemeFile = filename
	m := newThemeManager(app)
	m.dir = t.TempDir()
	m.load()
	return m, app
}

func requireThemeColor(t *testing.T, got s.Color, want string) {
	t.Helper()
	expected, ok := parseThemeColor(want)
	if !ok {
		t.Fatalf("invalid test color %q", want)
	}
	if got.R != expected.R || got.G != expected.G || got.B != expected.B || got.A != expected.A {
		t.Fatalf("color = #%02x%02x%02x%02x, want %s", got.R, got.G, got.B, got.A, want)
	}
}

func TestBundledThemeAccentsAndScrollbars(t *testing.T) {
	tests := []struct {
		name         string
		filename     string
		darkPrimary  string
		lightPrimary string
		darkScroll   string
		lightScroll  string
	}{
		{name: "Green", filename: "", darkPrimary: "#8bc34a", lightPrimary: "#33691e", darkScroll: "#8bc34a", lightScroll: "#33691e"},
		{name: "Blue", filename: "blue.toml", darkPrimary: "#3737FB", lightPrimary: "#3737FB", darkScroll: "#3737FB", lightScroll: "#3737FB"},
		{name: "Type-O", filename: "type-o.toml", darkPrimary: "#3dff1f", lightPrimary: "#2e7d32", darkScroll: "#3dff1f", lightScroll: "#388e3c"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			m, _ := newBundledThemeTestManager(t, test.filename)
			for _, dark := range []bool{true, false} {
				primary := test.lightPrimary
				scroll := test.lightScroll
				theme := m.light
				if dark {
					primary = test.darkPrimary
					scroll = test.darkScroll
					theme = m.dark
				}
				requireThemeColor(t, m.color("Primary", dark), primary)
				requireThemeColor(t, theme.Accent, primary)
				requireThemeColor(t, m.color("ScrollBar", dark), scroll)
				requireThemeColor(t, theme.Scrollbar, scroll)
			}
		})
	}
}

func TestBlueThemeDoesNotInheritGreenAccents(t *testing.T) {
	m, _ := newBundledThemeTestManager(t, "blue.toml")
	for _, dark := range []bool{true, false} {
		requireThemeColor(t, m.color("Primary", dark), "#3737FB")
		requireThemeColor(t, m.color("Hyperlink", dark), "#3737FB")
		requireThemeColor(t, m.color("Focus", dark), "#3737FB2a")
		requireThemeColor(t, m.color("Selection", dark), "#3737FB3f")
	}
	requireThemeColor(t, m.color("OverlayBackground", true), "#181d25")
	requireThemeColor(t, m.color("MenuBackground", true), "#28292e")
	requireThemeColor(t, m.color("OverlayBackground", false), "#ffffff")
	requireThemeColor(t, m.color("MenuBackground", false), "#f5f5f5")
}

func TestDecodeThemeFileValidation(t *testing.T) {
	for _, test := range []struct {
		name    string
		content string
	}{
		{name: "invalid TOML", content: "not toml"},
		{name: "missing name", content: "[SupersonicTheme]\nVersion=\"0.2\"\nSupportsDark=true\nSupportsLight=true\n"},
		{name: "invalid version", content: "[SupersonicTheme]\nName=\"Test\"\nVersion=\"9.9\"\nSupportsDark=true\nSupportsLight=true\n"},
		{name: "no variants", content: "[SupersonicTheme]\nName=\"Test\"\nVersion=\"0.2\"\nSupportsDark=false\nSupportsLight=false\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := DecodeThemeFile(strings.NewReader(test.content)); err == nil {
				t.Fatal("invalid theme file was accepted")
			}
		})
	}

	file, err := DecodeThemeFile(strings.NewReader("[SupersonicTheme]\nName=\"Legacy\"\nVersion=\"0.1\"\nSupportsDark=true\nSupportsLight=false\n[DarkColors]\nPrimary=\"#112233\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	if file.DarkColors.Hyperlink != "#112233" {
		t.Fatalf("legacy hyperlink = %q, want primary color", file.DarkColors.Hyperlink)
	}
	if file.SupersonicTheme.SupportsLight {
		t.Fatal("light support changed while decoding")
	}
}

func TestThemeFallbackOrder(t *testing.T) {
	light := *mygoUI.LightTheme()
	dark := *mygoUI.DarkTheme()
	dark.Surface = s.RGB(1, 2, 3)
	m := &themeManager{
		loadedFile: &ThemeFile{
			SupersonicTheme: ThemeFileHeader{SupportsDark: true, SupportsLight: true},
			DarkColors:      ThemeColors{Primary: "#111111"},
			LightColors:     ThemeColors{Primary: "#111111"},
		},
		defaultFile: &ThemeFile{
			SupersonicTheme: ThemeFileHeader{SupportsDark: true, SupportsLight: true},
			DarkColors:      ThemeColors{Primary: "#222222", ScrollBar: "#333333"},
			LightColors:     ThemeColors{Primary: "#222222", ScrollBar: "#333333"},
		},
		lightBase: &light,
		darkBase:  &dark,
	}
	requireThemeColor(t, m.color("Primary", true), "#111111")
	requireThemeColor(t, m.color("ScrollBar", true), "#333333")
	requireThemeColor(t, m.color("Button", true), "#28292e")
	requireThemeColor(t, m.color("ListHeader", true), "#010203")
}

func TestUserThemeOverridesBundledFile(t *testing.T) {
	m, _ := newBundledThemeTestManager(t, "blue.toml")
	content := `[SupersonicTheme]
Name = "User Blue"
Version = "0.2"
SupportsDark = true
SupportsLight = true
[DarkColors]
Primary = "#112233"
[LightColors]
Primary = "#445566"
`
	if err := os.WriteFile(filepath.Join(m.dir, "blue.toml"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	m.reload()
	requireThemeColor(t, m.color("Primary", true), "#112233")
	requireThemeColor(t, m.color("Primary", false), "#445566")
	if m.loadedFile.SupersonicTheme.Name != "User Blue" {
		t.Fatalf("loaded theme = %q, want User Blue", m.loadedFile.SupersonicTheme.Name)
	}
}

func TestInvalidUserThemeFallsBackToBundled(t *testing.T) {
	m, _ := newBundledThemeTestManager(t, "blue.toml")
	if err := os.WriteFile(filepath.Join(m.dir, "blue.toml"), []byte("not toml"), 0o600); err != nil {
		t.Fatal(err)
	}
	m.reload()
	requireThemeColor(t, m.color("Primary", true), "#3737FB")
	if m.loadedFile.SupersonicTheme.Name != "Blue" {
		t.Fatalf("fallback theme = %q, want bundled Blue", m.loadedFile.SupersonicTheme.Name)
	}
}

func luminanceChannel(value uint8) float64 {
	channel := float64(value) / 255
	if channel <= 0.04045 {
		return channel / 12.92
	}
	return math.Pow((channel+0.055)/1.055, 2.4)
}

func relativeLuminance(color s.Color) float64 {
	return 0.2126*luminanceChannel(color.R) + 0.7152*luminanceChannel(color.G) + 0.0722*luminanceChannel(color.B)
}

func contrastRatio(a, b s.Color) float64 {
	la, lb := relativeLuminance(a), relativeLuminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

func TestInactiveLyricContrast(t *testing.T) {
	m, _ := newBundledThemeTestManager(t, "")
	for _, dark := range []bool{true, false} {
		foreground := m.color("Foreground", dark)
		disabled := m.color("Disabled", dark)
		background := m.color("PageBackground", dark)
		before := blendThemeColors(foreground, disabled, 0.33)
		after := m.color("InactiveLyric", dark)
		beforeRatio := contrastRatio(before, background)
		afterRatio := contrastRatio(after, background)
		if afterRatio <= beforeRatio {
			t.Errorf("dark=%v: contrast did not improve: before %v, after %v", dark, beforeRatio, afterRatio)
		}
		if afterRatio < 4.5 {
			t.Errorf("dark=%v: contrast = %v, want at least 4.5", dark, afterRatio)
		}
	}
}

func TestSwitchingToBlueRebuildsTheme(t *testing.T) {
	m, app := newBundledThemeTestManager(t, "")
	requireThemeColor(t, m.dark.Accent, "#8bc34a")
	requireThemeColor(t, m.dark.Scrollbar, "#8bc34a")

	app.Config.Theme.ThemeFile = "blue.toml"
	m.reload()
	requireThemeColor(t, m.dark.Accent, "#3737FB")
	requireThemeColor(t, m.light.Accent, "#3737FB")
	requireThemeColor(t, m.color("Hyperlink", true), "#3737FB")
	if m.loadedFilename != "blue.toml" {
		t.Fatalf("loaded filename = %q, want blue.toml", m.loadedFilename)
	}
}
