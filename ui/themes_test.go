package ui

import (
	"testing"

	s "github.com/egoist/mygo/style"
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
