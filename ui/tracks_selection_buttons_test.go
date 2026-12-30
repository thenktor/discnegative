package ui

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
	"github.com/thenktor/discnegative/res"
)

func TestTracksSelectionButtonsLimitQueueTo250(t *testing.T) {
	scratch, manager, changed := newShuffleTestModel(t)
	m := newTrackListTestModel(routeTracks)
	m.App.Config = scratch.App.Config
	m.App.PlaybackManager = manager
	m.App.ServerManager = scratch.App.ServerManager
	tracks := make([]*mediaprovider.Track, 1005)
	allowed := make(map[string]bool, 250)
	for i := range tracks {
		id := fmt.Sprintf("track-%04d", i)
		tracks[i] = &mediaprovider.Track{ID: id, Title: id}
		if i < 250 {
			allowed[id] = true
		}
	}
	m.tracks.Set(tracks)
	tt := mygoUI.NewTester(func() {
		m.ctx = mygoUI.Current()
		m.browsingControls(routeTracks)
	}, 1200, 160)
	defer tt.Close()

	if _, ok := tt.Find("Play selection"); !ok {
		t.Fatal("Play selection button is missing")
	}
	if _, ok := tt.Find("Shuffle selection"); !ok {
		t.Fatal("Shuffle selection button is missing")
	}
	if _, ok := tt.AccessNamed("Play"); ok {
		t.Fatal("old Play label is still present on the tracks page")
	}
	if _, ok := tt.AccessNamed("Shuffle"); ok {
		t.Fatal("old Shuffle label is still present on the tracks page")
	}

	if err := tt.Click("Play selection"); err != nil {
		t.Fatal(err)
	}
	waitForQueueChange(t, changed)
	queue := manager.GetActivePlayQueue()
	if len(queue) != 250 {
		t.Fatalf("Play selection queue length = %d, want 250", len(queue))
	}
	if got := queue[0].Metadata().ID; got != "track-0000" {
		t.Fatalf("first track = %q, want track-0000", got)
	}
	if got := queue[249].Metadata().ID; got != "track-0249" {
		t.Fatalf("last track = %q, want track-0249", got)
	}

	drainQueueChanges(changed)
	if err := tt.Click("Shuffle selection"); err != nil {
		t.Fatal(err)
	}
	waitForQueueChange(t, changed)
	queue = manager.GetActivePlayQueue()
	if len(queue) != 250 {
		t.Fatalf("Shuffle selection queue length = %d, want 250", len(queue))
	}
	for _, item := range queue {
		if !allowed[item.Metadata().ID] {
			t.Fatalf("track outside the first 250 was queued: %q", item.Metadata().ID)
		}
	}
	if manager.IsShuffle() {
		t.Fatal("Shuffle selection changed the global shuffle state")
	}
}

func TestTracksSelectionButtonGermanLabels(t *testing.T) {
	m := newPageStateTestModel()
	m.tr = newTranslator("de")
	m.route.Set(routeTracks)
	tt := mygoUI.NewTester(func() { m.browsingControls(routeTracks) }, 1200, 160)
	defer tt.Close()
	if !tt.HasText("Auswahl abspielen") {
		t.Fatal("German Play selection label is missing")
	}
	if !tt.HasText("Auswahl zufällig abspielen") {
		t.Fatal("German Shuffle selection label is missing")
	}
}

func TestFavoritesTracksKeepsOriginalButtonLabels(t *testing.T) {
	m := newPageStateTestModel()
	m.route.Set(routeFavorites)
	m.detailTab.Set(2)
	tt := mygoUI.NewTester(func() { m.browsingControls(routeFavorites) }, 1200, 160)
	defer tt.Close()
	if _, ok := tt.Find("Play"); !ok {
		t.Fatal("Favorites lost its original Play label")
	}
	if _, ok := tt.Find("Shuffle"); !ok {
		t.Fatal("Favorites lost its original Shuffle label")
	}
	if tt.HasText("Play selection") || tt.HasText("Shuffle selection") {
		t.Fatal("Tracks-only labels leaked into Favorites")
	}
}

func TestSelectionLabelTranslationsExist(t *testing.T) {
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
		for _, key := range []string{"Play selection", "Shuffle selection"} {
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
	if got := newTranslator("en").L("Play selection"); got != "Play selection" {
		t.Fatalf("English Play selection = %q", got)
	}
	if got := newTranslator("en").L("Shuffle selection"); got != "Shuffle selection" {
		t.Fatalf("English Shuffle selection = %q", got)
	}
	if got := newTranslator("de").L("Play selection"); got != "Auswahl abspielen" {
		t.Fatalf("German Play selection = %q", got)
	}
	if got := newTranslator("de").L("Shuffle selection"); got != "Auswahl zufällig abspielen" {
		t.Fatalf("German Shuffle selection = %q", got)
	}
}
