package ui

import (
	"log"
	"os"

	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
)

const customMonoFamily = "DiscNegative Mono"

// initMonoFont honors the existing FontMonoTTF setting without adding a new
// font picker. Invalid or missing files fall back to the system monospace font.
func (m *Model) initMonoFont() {
	m.monoFamily = "monospace"
	path := m.App.Config.Application.FontMonoTTF
	if path == "" {
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		log.Printf("could not read monospace font %s: %v", path, err)
		return
	}
	if err := mygoUI.RegisterFont(data, customMonoFamily); err != nil {
		log.Printf("could not register monospace font %s: %v", path, err)
		return
	}
	m.monoFamily = customMonoFamily
}

func (m *Model) monoStyle() s.Attr {
	return s.Font(m.monoFamily)
}
