package ui

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"github.com/thenktor/discnegative/backend"
	"github.com/thenktor/discnegative/res"

	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
)

type ThemeFileHeader struct {
	Name          string
	Version       string
	SupportsDark  bool
	SupportsLight bool
}

type ThemeFile struct {
	SupersonicTheme ThemeFileHeader
	DarkColors      ThemeColors
	LightColors     ThemeColors
}

type ThemeColors struct {
	ListHeader        string
	PageBackground    string
	PageHeader        string
	Background        string
	Button            string
	DisabledButton    string
	Disabled          string
	Error             string
	Focus             string
	Foreground        string
	Hover             string
	Hyperlink         string
	InputBackground   string
	InputBorder       string
	MenuBackground    string
	OverlayBackground string
	Placeholder       string
	Pressed           string
	Primary           string
	ScrollBar         string
	Selection         string
	Separator         string
	Shadow            string
	Success           string
	Warning           string
}

type themeChoice struct {
	Filename string
	Name     string
}

type themeManager struct {
	app            *backend.App
	dir            string
	bundled        map[string]*ThemeFile
	defaultFile    *ThemeFile
	loadedFilename string
	loadedFile     *ThemeFile
	lightBase      *mygoUI.Theme
	darkBase       *mygoUI.Theme
	light          *mygoUI.Theme
	dark           *mygoUI.Theme
	revision       *mygoUI.Signal[int]
	choices        *mygoUI.Signal[[]themeChoice]
}

func newThemeManager(app *backend.App) *themeManager {
	light := *mygoUI.LightTheme()
	dark := *mygoUI.DarkTheme()
	m := &themeManager{
		app:       app,
		dir:       app.ThemesDir(),
		bundled:   make(map[string]*ThemeFile),
		lightBase: &light,
		darkBase:  &dark,
		revision:  mygoUI.NewSignal(0),
		choices:   mygoUI.NewSignalFunc([]themeChoice(nil), nil),
	}
	if content, err := res.ThemesFS.ReadFile("themes/default.toml"); err == nil {
		if file, err := DecodeThemeFile(bytes.NewReader(content)); err == nil {
			m.defaultFile = file
		} else {
			log.Printf("failed to decode default theme: %v", err)
		}
	} else {
		log.Printf("failed to read default theme: %v", err)
	}
	files, err := fs.Glob(res.ThemesFS, "themes/*.toml")
	if err != nil {
		log.Printf("failed to list bundled themes: %v", err)
	}
	for _, name := range files {
		if filepath.Base(name) == "default.toml" {
			continue
		}
		content, err := res.ThemesFS.ReadFile(name)
		if err != nil {
			log.Printf("failed to read bundled theme %s: %v", name, err)
			continue
		}
		file, err := DecodeThemeFile(bytes.NewReader(content))
		if err != nil {
			log.Printf("failed to decode bundled theme %s: %v", name, err)
			continue
		}
		m.bundled[filepath.Base(name)] = file
	}
	m.refreshChoices()
	currentThemeManager = m
	return m
}

func ReadThemeFile(path string) (*ThemeFile, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return DecodeThemeFile(f)
}

func DecodeThemeFile(reader io.Reader) (*ThemeFile, error) {
	file := &ThemeFile{}
	if err := toml.NewDecoder(reader).Decode(file); err != nil {
		return nil, err
	}
	if file.SupersonicTheme.Name == "" || !slices.Contains([]string{"0.1", "0.2"}, file.SupersonicTheme.Version) {
		return nil, errors.New("invalid theme file name or version")
	}
	if !file.SupersonicTheme.SupportsDark && !file.SupersonicTheme.SupportsLight {
		return nil, errors.New("invalid theme file: must support one or both of light/dark")
	}
	if file.SupersonicTheme.Version == "0.1" {
		file.DarkColors.Hyperlink = file.DarkColors.Primary
		file.LightColors.Hyperlink = file.LightColors.Primary
	}
	return file, nil
}

func (f *ThemeFile) supports(dark bool) bool {
	if f == nil {
		return false
	}
	if dark {
		return f.SupersonicTheme.SupportsDark
	}
	return f.SupersonicTheme.SupportsLight
}

func (c *ThemeColors) get(name string) string {
	if c == nil {
		return ""
	}
	switch name {
	case "ListHeader":
		return c.ListHeader
	case "PageBackground":
		return c.PageBackground
	case "PageHeader":
		return c.PageHeader
	case "Background":
		return c.Background
	case "Button":
		return c.Button
	case "DisabledButton":
		return c.DisabledButton
	case "Disabled":
		return c.Disabled
	case "Error":
		return c.Error
	case "Focus":
		return c.Focus
	case "Foreground":
		return c.Foreground
	case "Hover":
		return c.Hover
	case "Hyperlink":
		return c.Hyperlink
	case "InputBackground":
		return c.InputBackground
	case "InputBorder":
		return c.InputBorder
	case "MenuBackground":
		return c.MenuBackground
	case "OverlayBackground":
		return c.OverlayBackground
	case "Placeholder":
		return c.Placeholder
	case "Pressed":
		return c.Pressed
	case "Primary":
		return c.Primary
	case "ScrollBar":
		return c.ScrollBar
	case "Selection":
		return c.Selection
	case "Separator":
		return c.Separator
	case "Shadow":
		return c.Shadow
	case "Success":
		return c.Success
	case "Warning":
		return c.Warning
	default:
		return ""
	}
}

func parseThemeColor(value string) (s.Color, bool) {
	// The original format accepts exactly #RRGGBB and #RRGGBBAA.
	if !strings.HasPrefix(value, "#") || !slices.Contains([]int{7, 9}, len(value)) {
		return s.Color{}, false
	}
	color, err := s.ParseHex(value)
	return color, err == nil
}

func colorOrDefault(value, fallback string, defaultColor s.Color) s.Color {
	if color, ok := parseThemeColor(value); ok {
		return color
	}
	if color, ok := parseThemeColor(fallback); ok {
		return color
	}
	return defaultColor
}

func (m *themeManager) refreshChoices() {
	choices := make(map[string]themeChoice)
	if m.defaultFile != nil {
		choices[""] = themeChoice{Name: m.defaultFile.SupersonicTheme.Name}
	} else {
		choices[""] = themeChoice{Name: "Green"}
	}
	for filename, file := range m.bundled {
		choices[filename] = themeChoice{Filename: filename, Name: file.SupersonicTheme.Name}
	}
	files, err := filepath.Glob(filepath.Join(m.dir, "*.toml"))
	if err != nil {
		log.Printf("failed to list user themes: %v", err)
	}
	for _, path := range files {
		file, err := ReadThemeFile(path)
		if err != nil {
			log.Printf("failed to load theme file %s: %v", path, err)
			continue
		}
		filename := filepath.Base(path)
		choices[filename] = themeChoice{Filename: filename, Name: file.SupersonicTheme.Name}
	}
	list := make([]themeChoice, 0, len(choices))
	for _, choice := range choices {
		list = append(list, choice)
	}
	slices.SortFunc(list, func(a, b themeChoice) int {
		if c := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); c != 0 {
			return c
		}
		return strings.Compare(a.Filename, b.Filename)
	})
	m.choices.Set(list)
}

func (m *themeManager) filenames() func() []string {
	return func() []string {
		choices := m.choices.Get()
		files := make([]string, len(choices))
		for i, choice := range choices {
			files[i] = choice.Filename
		}
		return files
	}
}

func (m *themeManager) displayName(filename string) string {
	for _, choice := range m.choices.Peek() {
		if choice.Filename == filename {
			return choice.Name
		}
	}
	if m.defaultFile != nil && filename == "" {
		return m.defaultFile.SupersonicTheme.Name
	}
	return filename
}

func (m *themeManager) load() {
	filename := m.app.Config.Theme.ThemeFile
	if m.loadedFile != nil && m.loadedFilename == filename {
		return
	}
	m.loadedFilename = filename
	m.loadedFile = nil
	if filename == "" {
		m.loadedFile = m.defaultFile
	} else if filepath.Base(filename) != filename {
		log.Printf("invalid theme filename %q", filename)
		m.loadedFile = m.defaultFile
	} else if file, err := ReadThemeFile(filepath.Join(m.dir, filename)); err == nil {
		// A user file on disk takes precedence over a bundled theme of the same name.
		m.loadedFile = file
	} else if file, ok := m.bundled[filename]; ok {
		m.loadedFile = file
	} else {
		log.Printf("failed to load theme file %q: %v", filename, err)
		m.loadedFile = m.defaultFile
	}
	m.rebuild()
}

func (m *themeManager) reload() {
	m.loadedFile = nil
	m.loadedFilename = ""
	m.refreshChoices()
	m.load()
	m.revision.Update(func(v int) int { return v + 1 })
}

func (m *themeManager) fileForVariant(dark bool) *ThemeFile {
	if m.loadedFile.supports(dark) {
		return m.loadedFile
	}
	return m.defaultFile
}

func (m *themeManager) rebuild() {
	m.light = m.makeTheme(false)
	m.dark = m.makeTheme(true)
}

func (m *themeManager) makeTheme(dark bool) *mygoUI.Theme {
	base := m.lightBase
	if dark {
		base = m.darkBase
	}
	t := *base
	t.Dark = dark
	t.FontSize = fyneTextSize
	t.Background = m.color("PageBackground", dark)
	t.Surface = m.color("Background", dark)
	t.SurfaceHover = m.color("Hover", dark)
	t.SurfacePressed = m.color("Pressed", dark)
	t.Border = m.color("InputBorder", dark)
	t.Text = m.color("Foreground", dark)
	t.TextMuted = m.color("Placeholder", dark)
	t.Danger = m.color("Error", dark)
	t.Warning = m.color("Warning", dark)
	t.Success = m.color("Success", dark)
	t.Selection = m.color("Selection", dark)
	t.Focus = m.color("Focus", dark)
	t.Scrollbar = m.color("ScrollBar", dark)
	t.ScrollbarWidth = 14
	t.BorderStrong = m.color("InputBorder", dark)
	t.Inverse = m.color("OverlayBackground", dark)
	t.InverseText = m.color("Foreground", dark)

	primary := m.color("Primary", dark)
	t.Accent = primary
	white, black := s.RGB(255, 255, 255), s.RGB(0, 0, 0)
	if dark {
		t.AccentHover = primary.Mix(white, 0.2)
		t.AccentPressed = primary.Mix(black, 0.15)
	} else {
		t.AccentHover = primary.Mix(black, 0.12)
		t.AccentPressed = primary.Mix(black, 0.25)
	}
	t.AccentText = base.WithAccent(primary).AccentText
	return &t
}

const inactiveLyricForegroundFraction = 0.65

func (m *themeManager) color(name string, dark bool) s.Color {
	switch name {
	case "InactiveLyric":
		return blendThemeColors(m.color("Foreground", dark), m.color("Disabled", dark), inactiveLyricForegroundFraction)
	case "IconButton":
		foreground := m.color("Foreground", dark)
		if dark {
			return darkenThemeColor(foreground, 0.05)
		}
		return brightenThemeColor(foreground, 0.2)
	case "HoveredIconButton":
		foreground := m.color("Foreground", dark)
		if dark {
			return brightenThemeColor(foreground, 0.33)
		}
		return darkenThemeColor(foreground, 0.33)
	}
	file := m.fileForVariant(dark)
	base := m.lightBase
	fallbackFile := m.defaultFile
	if dark {
		base = m.darkBase
	}
	fallback := fallbackThemeColor(name, dark, base)
	var selected, fallbackValue string
	if file != nil {
		if dark {
			selected = file.DarkColors.get(name)
		} else {
			selected = file.LightColors.get(name)
		}
	}
	if fallbackFile != nil {
		if dark {
			fallbackValue = fallbackFile.DarkColors.get(name)
		} else {
			fallbackValue = fallbackFile.LightColors.get(name)
		}
	}
	color := colorOrDefault(selected, fallbackValue, fallback)
	if name == "NowPlayingPanel" {
		color.A = 180
	}
	return color
}

func fallbackThemeColor(name string, dark bool, base *mygoUI.Theme) s.Color {
	defaults := fyneLightDefaults
	if dark {
		defaults = fyneDarkDefaults
	}
	if color, ok := parseThemeColor(defaults.get(name)); ok {
		return color
	}
	switch name {
	case "PageBackground":
		return base.Background
	case "PageHeader", "ListHeader", "NowPlayingPanel", "Background", "Button", "InputBackground", "MenuBackground":
		return base.Surface
	case "DisabledButton", "Disabled", "Placeholder":
		return base.TextMuted
	case "Error":
		return base.Danger
	case "Focus":
		return base.Focus
	case "Foreground":
		return base.Text
	case "Hover":
		return base.SurfaceHover
	case "Hyperlink", "Primary":
		return base.Accent
	case "InputBorder", "Separator", "Shadow":
		return base.Border
	case "OverlayBackground":
		if base.Inverse.IsSet() {
			return base.Inverse
		}
		return base.Text
	case "Pressed":
		return base.SurfacePressed
	case "ScrollBar":
		return base.Scrollbar
	case "Selection":
		return base.Selection
	case "Success":
		return base.Success
	case "Warning":
		return base.Warning
	default:
		return base.Text
	}
}

var fyneDarkDefaults = ThemeColors{
	PageBackground: "#171718", PageHeader: "#1b1b1b", Background: "#171718",
	Button: "#28292e", DisabledButton: "#28292e", Disabled: "#39393a", Error: "#f44336",
	Focus: "#006cff2a", Foreground: "#f3f3f3", Hover: "#ffffff0f", InputBackground: "#202023",
	InputBorder: "#39393a", MenuBackground: "#28292e", OverlayBackground: "#181d25",
	Placeholder: "#b2b2b2", Pressed: "#ffffff66", ScrollBar: "#ffffff99", Separator: "#000000",
	Shadow: "#00000077", Success: "#43f436", Warning: "#ff9800",
}

var fyneLightDefaults = ThemeColors{
	PageBackground: "#ffffff", PageHeader: "#f9f9f9", Background: "#ffffff",
	Button: "#f5f5f5", DisabledButton: "#f5f5f5", Disabled: "#e3e3e3", Error: "#f44336",
	Focus: "#006cff2a", Foreground: "#565656", Hover: "#0000000f", InputBackground: "#f3f3f3",
	InputBorder: "#e3e3e3", MenuBackground: "#f5f5f5", OverlayBackground: "#ffffff",
	Placeholder: "#888888", Pressed: "#00000019", ScrollBar: "#00000099", Separator: "#e3e3e3",
	Shadow: "#00000044", Success: "#43f436", Warning: "#ff9800",
}
