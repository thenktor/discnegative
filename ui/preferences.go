package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/res"
)

func (m *Model) applyLanguage(value string) {
	m.extras.settingsLanguage.Set(value)
	m.App.Config.Application.Language = value
	m.restartRequired()
}

func (m *Model) languageSetting() {
	options := []string{"auto"}
	for _, info := range res.TranslationsInfo {
		options = append(options, info.Name)
	}
	m.settingRow(m.L("Language"), func() {
		mygoUI.SelectNamed(m.extras.settingsLanguage, options, func(value string) string {
			if value == "auto" {
				return m.L("Auto")
			}
			for _, info := range res.TranslationsInfo {
				if info.Name == value {
					return info.DisplayName
				}
			}
			return value
		}).Label(m.L("Language")).Style(s.Width(240)).OnChange(func() {
			m.applyLanguage(m.extras.settingsLanguage.Peek())
			m.App.SaveConfigFile()
		})
	})
}

func validateFontPath(path string) error {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil
	}
	if !strings.EqualFold(filepath.Ext(path), ".ttf") {
		return fmt.Errorf("only .ttf fonts supported")
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return fmt.Errorf("not a font file: %s", path)
	}
	return nil
}

func (m *Model) storeFontPath(label string, signal *mygoUI.Signal[string], target *string, path string) bool {
	path = strings.TrimSpace(path)
	signal.Set(path)
	if err := validateFontPath(path); err != nil {
		m.actionDone(label, err)
		return false
	}
	*target = path
	m.restartRequired()
	return true
}

func (m *Model) applyFontPath(label string, signal *mygoUI.Signal[string], target *string, path string) {
	if m.storeFontPath(label, signal, target, path) {
		m.App.SaveConfigFile()
	}
}

func (m *Model) fontSetting(label string, signal *mygoUI.Signal[string], target *string) {
	m.settingRow(label, func() {
		mygoUI.Row().Style(s.Gap(6), s.Grow(1), s.MinWidth(0)).Children(func() {
			mygoUI.TextInput(signal).Placeholder(m.L("path to .ttf or empty to use default")).
				OnSubmit(func() { m.applyFontPath(label, signal, target, signal.Peek()) }).
				OnChange(func() {
					if validateFontPath(signal.Peek()) == nil {
						m.applyFontPath(label, signal, target, signal.Peek())
					}
				}).
				Style(s.Grow(1), s.MinWidth(0))
			mygoUI.Button(m.L("Open")).OnClick(func() { m.chooseFont(label, signal, target) })
		})
	})
}

func (m *Model) chooseFont(label string, signal *mygoUI.Signal[string], target *string) {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:      mygo.CurrentWindow(),
			Title:       label,
			ButtonLabel: m.L("Open"),
			DefaultPath: signal.Peek(),
			Filters: []mygo.FileFilter{{
				Name:       "TrueType fonts",
				Extensions: []string{"ttf"},
				MIMETypes:  []string{"font/ttf"},
			}},
		})
		if err != nil {
			m.post(func() { m.actionDone(label, err) })
			return
		}
		if len(paths) == 0 {
			return
		}
		m.post(func() { m.applyFontPath(label, signal, target, paths[0]) })
	}()
}
