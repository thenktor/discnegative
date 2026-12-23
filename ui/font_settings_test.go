package ui

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
)

type fontRegistration struct {
	family string
	size   int
}

func newFontSettingsModel(normal, bold string) (*Model, *[]string, *[]fontRegistration) {
	app := &backend.App{Config: backend.DefaultConfig("test")}
	app.Config.Application.FontNormalTTF = normal
	app.Config.Application.FontBoldTTF = bold
	m := &Model{
		App: app,
		themes: &themeManager{
			lightBase: &mygoUI.Theme{},
			darkBase:  &mygoUI.Theme{},
		},
		tr:        newTranslator("en"),
		errorText: mygoUI.NewSignal(""),
	}
	reads := &[]string{}
	registrations := &[]fontRegistration{}
	m.readFontFile = func(path string) ([]byte, error) {
		*reads = append(*reads, path)
		switch path {
		case "normal.ttf":
			return goregular.TTF, nil
		case "bold.ttf":
			return gobold.TTF, nil
		case systemFontPath:
			return goregular.TTF, nil
		default:
			return nil, os.ErrNotExist
		}
	}
	m.registerFont = func(data []byte, family string) error {
		*registrations = append(*registrations, fontRegistration{family: family, size: len(data)})
		return nil
	}
	return m, reads, registrations
}

func TestInitFontsNormalAndBold(t *testing.T) {
	m, reads, registrations := newFontSettingsModel("normal.ttf", "bold.ttf")
	m.initFonts()
	if m.themes.lightBase.Font != customFontFamily || m.themes.darkBase.Font != customFontFamily {
		t.Fatalf("font family = %q/%q, want %q", m.themes.lightBase.Font, m.themes.darkBase.Font, customFontFamily)
	}
	if want := []string{"normal.ttf", "bold.ttf"}; !slices.Equal(*reads, want) {
		t.Fatalf("reads = %v, want %v", *reads, want)
	}
	want := []fontRegistration{{customFontFamily, len(goregular.TTF)}, {customFontFamily, len(gobold.TTF)}}
	if !slices.Equal(*registrations, want) {
		t.Fatalf("registrations = %v, want %v", *registrations, want)
	}
}

func TestInitFontsNormalOnly(t *testing.T) {
	m, reads, registrations := newFontSettingsModel("normal.ttf", "")
	m.initFonts()
	if m.themes.lightBase.Font != customFontFamily {
		t.Fatalf("font family = %q, want %q", m.themes.lightBase.Font, customFontFamily)
	}
	if want := []string{"normal.ttf"}; !slices.Equal(*reads, want) {
		t.Fatalf("reads = %v, want %v", *reads, want)
	}
	want := []fontRegistration{{customFontFamily, len(goregular.TTF)}}
	if !slices.Equal(*registrations, want) {
		t.Fatalf("registrations = %v, want %v", *registrations, want)
	}
}

func TestInitFontsBoldOnlyUsesSystemFallback(t *testing.T) {
	m, reads, registrations := newFontSettingsModel("", "bold.ttf")
	m.initFonts()
	if m.themes.lightBase.Font != customFontFamily {
		t.Fatalf("font family = %q, want %q", m.themes.lightBase.Font, customFontFamily)
	}
	if want := []string{"bold.ttf", systemFontPath}; !slices.Equal(*reads, want) {
		t.Fatalf("reads = %v, want %v", *reads, want)
	}
	want := []fontRegistration{{customFontFamily, len(gobold.TTF)}, {customFontFamily, len(goregular.TTF)}}
	if !slices.Equal(*registrations, want) {
		t.Fatalf("registrations = %v, want bold before system fallback %v", *registrations, want)
	}
}

func TestInitFontsWithoutCustomFonts(t *testing.T) {
	m, reads, registrations := newFontSettingsModel("", "")
	m.initFonts()
	if m.themes.lightBase.Font != "" || m.themes.darkBase.Font != "" {
		t.Fatal("default font family was replaced without custom fonts")
	}
	if len(*reads) != 0 || len(*registrations) != 0 {
		t.Fatalf("unexpected font I/O: reads=%v registrations=%v", *reads, *registrations)
	}
}

func TestInitFontsInvalidNormalDisablesCustomFamily(t *testing.T) {
	m, _, registrations := newFontSettingsModel("missing.ttf", "bold.ttf")
	m.initFonts()
	if m.themes.lightBase.Font != "" || m.themes.darkBase.Font != "" {
		t.Fatal("invalid normal font did not fall back to the default family")
	}
	if len(*registrations) != 0 {
		t.Fatalf("bold font was registered after normal font failed: %v", *registrations)
	}
}

func TestInitFontsInvalidBoldKeepsNormal(t *testing.T) {
	m, _, registrations := newFontSettingsModel("normal.ttf", "missing.ttf")
	m.initFonts()
	if m.themes.lightBase.Font != customFontFamily {
		t.Fatalf("font family = %q, want normal fallback %q", m.themes.lightBase.Font, customFontFamily)
	}
	want := []fontRegistration{{customFontFamily, len(goregular.TTF)}}
	if !slices.Equal(*registrations, want) {
		t.Fatalf("registrations = %v, want only normal font %v", *registrations, want)
	}
}

func TestValidateFontPath(t *testing.T) {
	dir := t.TempDir()
	valid := filepath.Join(dir, "font.ttf")
	if err := os.WriteFile(valid, gobold.TTF, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := validateFontPath(""); err != nil {
		t.Fatalf("empty path: %v", err)
	}
	if err := validateFontPath(valid); err != nil {
		t.Fatalf("valid TTF: %v", err)
	}
	wrongExtension := filepath.Join(dir, "font.otf")
	if err := os.WriteFile(wrongExtension, gobold.TTF, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := validateFontPath(wrongExtension); err == nil {
		t.Fatal("non-TTF extension was accepted")
	}
	if err := validateFontPath(filepath.Join(dir, "missing.ttf")); err == nil {
		t.Fatal("missing font was accepted")
	}
	if err := validateFontPath(dir); err == nil {
		t.Fatal("directory was accepted as font")
	}
}

func TestStoreFontPath(t *testing.T) {
	app := &backend.App{Config: backend.DefaultConfig("test")}
	signal := mygoUI.NewSignal("")
	m := &Model{App: app, tr: newTranslator("en"), errorText: mygoUI.NewSignal(""), extras: &modelExtras{}}
	path := filepath.Join(t.TempDir(), "font.ttf")
	if err := os.WriteFile(path, gobold.TTF, 0o600); err != nil {
		t.Fatal(err)
	}
	target := &app.Config.Application.FontNormalTTF
	if !m.storeFontPath("Normal font", signal, target, "  "+path+"  ") {
		t.Fatal("valid font path was rejected")
	}
	if *target != path || signal.Peek() != path {
		t.Fatalf("stored path = %q/%q, want %q", *target, signal.Peek(), path)
	}
	if m.storeFontPath("Normal font", signal, target, filepath.Join(t.TempDir(), "missing.ttf")) {
		t.Fatal("missing font path was accepted")
	}
	if *target != path {
		t.Fatal("invalid path overwrote the previous valid setting")
	}
}

func TestPreferencePickersExist(t *testing.T) {
	m := &Model{tr: newTranslator("en"), extras: &modelExtras{settingsLanguage: mygoUI.NewSignal("auto")}}
	signal := mygoUI.NewSignal("")
	target := ""
	tt := mygoUI.NewTester(func() {
		m.languageSetting()
		m.fontSetting("Normal font", signal, &target)
	}, 600, 300)
	for _, label := range []string{"Language", "Normal font", "Open"} {
		if _, ok := tt.Find(label); !ok {
			t.Errorf("control %q not found", label)
		}
	}
	if err := tt.Click("Language"); err != nil {
		t.Fatalf("open language selector: %v", err)
	}
	text := strings.Join(tt.Texts(), "|")
	for _, want := range []string{"Auto", "Deutsch", "English"} {
		if !strings.Contains(text, want) {
			t.Errorf("language options do not contain %q: %s", want, text)
		}
	}
	tt.Key(0, mygoUI.KeyEscape)
}

func TestApplyLanguage(t *testing.T) {
	app := &backend.App{Config: backend.DefaultConfig("test")}
	m := &Model{
		App:       app,
		tr:        newTranslator("en"),
		errorText: mygoUI.NewSignal(""),
		extras:    &modelExtras{settingsLanguage: mygoUI.NewSignal("auto")},
	}
	m.applyLanguage("de")
	if app.Config.Application.Language != "de" || m.extras.settingsLanguage.Peek() != "de" {
		t.Fatalf("language = %q/%q, want de", app.Config.Application.Language, m.extras.settingsLanguage.Peek())
	}
	if got := newTranslator(app.Config.Application.Language).L("Albums"); got != "Alben" {
		t.Fatalf("translator after restart = %q, want Alben", got)
	}
}
