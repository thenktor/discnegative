package ui

import (
	"log"
	"os"

	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
)

const (
	customMonoFamily = "DiscNegative Mono"
	customFontFamily = "DiscNegative"
	systemFontPath   = "/System/Library/Fonts/SFNS.ttf"
)

func (m *Model) readFont(path string) ([]byte, error) {
	if m.readFontFile != nil {
		return m.readFontFile(path)
	}
	return os.ReadFile(path)
}

func (m *Model) registerFontData(data []byte, family string) error {
	if m.registerFont != nil {
		return m.registerFont(data, family)
	}
	return mygoUI.RegisterFont(data, family)
}

// initMonoFont honors the existing FontMonoTTF setting. Invalid or missing
// files fall back to the system monospace font.
func (m *Model) initMonoFont() {
	m.monoFamily = "monospace"
	path := m.App.Config.Application.FontMonoTTF
	if path == "" {
		return
	}
	data, err := m.readFont(path)
	if err != nil {
		log.Printf("could not read monospace font %s: %v", path, err)
		return
	}
	if err := m.registerFontData(data, customMonoFamily); err != nil {
		log.Printf("could not register monospace font %s: %v", path, err)
		return
	}
	m.monoFamily = customMonoFamily
}

// initFonts registers the optional normal and bold faces under one family.
// Font changes are applied at the next application start, matching Fyne's
// restart-required behavior.
func (m *Model) initFonts() {
	m.initMonoFont()
	if m.themes == nil {
		return
	}
	if !m.initFontFamily(customFontFamily, systemFontPath) {
		return
	}
	m.themes.lightBase.Font = customFontFamily
	m.themes.darkBase.Font = customFontFamily
}

// initFontFamily registers normal and bold faces independently. With only a
// bold face configured, the system font is registered as the regular fallback
// so ordinary text does not accidentally use the bold face.
func (m *Model) initFontFamily(family, systemPath string) bool {
	if m.App == nil || m.App.Config == nil {
		return false
	}
	normalPath := m.App.Config.Application.FontNormalTTF
	boldPath := m.App.Config.Application.FontBoldTTF
	if normalPath == "" && boldPath == "" {
		return false
	}

	if normalPath != "" {
		data, err := m.readFont(normalPath)
		if err != nil {
			log.Printf("could not read normal font %s: %v", normalPath, err)
			return false
		}
		if err := m.registerFontData(data, family); err != nil {
			log.Printf("could not register normal font %s: %v", normalPath, err)
			return false
		}
	}

	boldOK := false
	if boldPath != "" {
		data, err := m.readFont(boldPath)
		if err != nil {
			log.Printf("could not read bold font %s: %v", boldPath, err)
		} else if err := m.registerFontData(data, family); err != nil {
			log.Printf("could not register bold font %s: %v", boldPath, err)
		} else {
			boldOK = true
		}
	}

	if normalPath == "" && boldPath != "" {
		if !boldOK {
			return false
		}
		data, err := m.readFont(systemPath)
		if err != nil {
			log.Printf("could not read system fallback font %s: %v", systemPath, err)
			return false
		}
		if err := m.registerFontData(data, family); err != nil {
			log.Printf("could not register system fallback font %s: %v", systemPath, err)
			return false
		}
	}
	return true
}

func (m *Model) monoStyle() s.Attr {
	return s.Font(m.monoFamily)
}
