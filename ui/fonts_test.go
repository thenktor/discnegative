package ui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/thenktor/discnegative/backend"
	"golang.org/x/image/font/gofont/gomono"
)

func TestMonoFontFallbackAndRegistration(t *testing.T) {
	app := &backend.App{Config: backend.DefaultConfig("dev")}
	app.Config.Application.FontMonoTTF = filepath.Join(t.TempDir(), "missing.ttf")
	model := &Model{App: app}
	model.initMonoFont()
	if model.monoFamily != "monospace" {
		t.Fatalf("missing font did not fall back to system monospace: %q", model.monoFamily)
	}

	path := filepath.Join(t.TempDir(), "mono.ttf")
	if err := os.WriteFile(path, gomono.TTF, 0o600); err != nil {
		t.Fatal(err)
	}
	app.Config.Application.FontMonoTTF = path
	registered := &Model{App: app}
	registered.initMonoFont()
	if registered.monoFamily != customMonoFamily {
		t.Fatalf("configured font was not registered: %q", registered.monoFamily)
	}
}
