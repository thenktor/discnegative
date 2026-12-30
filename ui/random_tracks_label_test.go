package ui

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
	"github.com/thenktor/discnegative/res"
)

func TestGenreMenuUsesDistinctRandomLabels(t *testing.T) {
	for _, test := range []struct {
		language string
		tracks   string
		albums   string
	}{
		{language: "en", tracks: "Play random tracks", albums: "Play random albums"},
		{language: "de", tracks: "Zufällige Titel abspielen", albums: "Zufällige Alben abspielen"},
	} {
		t.Run(test.language, func(t *testing.T) {
			m := newPageStateTestModel()
			m.tr = newTranslator(test.language)
			tt := mygoUI.NewTester(func() {
				mygoUI.MenuButton("Actions", func(menu *mygoUI.Menu) {
					m.genreMenu(menu, &mediaprovider.Genre{Name: "Rock"})
				})
			}, 400, 120)
			defer tt.Close()
			if err := tt.Click("Actions"); err != nil {
				t.Fatal(err)
			}
			items := tt.Menu()
			for _, want := range []string{test.tracks, test.albums} {
				if !slices.Contains(items, want) {
					t.Errorf("menu item %q is missing: %v", want, items)
				}
			}
			for _, unwanted := range []string{"Play random – Tracks", "Play random – Albums", "Zufällig abspielen – Titel", "Zufällig abspielen – Alben"} {
				if slices.Contains(items, unwanted) {
					t.Errorf("old duplicated label %q is still present: %v", unwanted, items)
				}
			}
		})
	}
}

func TestGenreDetailRandomButtonFollowsShuffleMode(t *testing.T) {
	m := newPageStateTestModel()
	m.extras.settingsShuffleMode = mygoUI.NewSignal("Tracks")
	tt := mygoUI.NewTester(func() { m.genreDetailActions("Rock") }, 500, 120)
	defer tt.Close()
	if !tt.HasText("Play random tracks") {
		t.Fatal("tracks-mode label is missing")
	}
	m.extras.settingsShuffleMode.Set("Albums")
	tt.Frame()
	if !tt.HasText("Play random albums") {
		t.Fatal("albums-mode label is missing")
	}
	if tt.HasText("Play random tracks") {
		t.Fatal("tracks-mode label remained after switching to albums")
	}
}

func TestRandomTrackLabelsInEveryCatalog(t *testing.T) {
	entries, err := res.Translations.ReadDir("translations")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		data, err := res.Translations.ReadFile("translations/" + entry.Name())
		if err != nil {
			t.Errorf("read %s: %v", entry.Name(), err)
			continue
		}
		var messages map[string]json.RawMessage
		if err := json.Unmarshal(data, &messages); err != nil {
			t.Errorf("parse %s: %v", entry.Name(), err)
			continue
		}
		for _, key := range []string{"Play random", "Play random albums"} {
			raw, ok := messages[key]
			if !ok {
				t.Errorf("%s has no %q translation", entry.Name(), key)
				continue
			}
			var value string
			if err := json.Unmarshal(raw, &value); err != nil || strings.TrimSpace(value) == "" {
				t.Errorf("%s %q translation is empty or invalid: %s", entry.Name(), key, raw)
			}
		}
	}
	if got := newTranslator("en").L("Play random"); got != "Play random tracks" {
		t.Fatalf("English random tracks label = %q", got)
	}
	if got := newTranslator("de").L("Play random"); got != "Zufällige Titel abspielen" {
		t.Fatalf("German random tracks label = %q", got)
	}
}
