package ui

import (
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
)

func TestGermanShuffleActionsUseAbspielen(t *testing.T) {
	translator := newTranslator("de")
	for key, want := range map[string]string{
		"Shuffle":        "Zufällig abspielen",
		"Shuffle albums": "Alben zufällig abspielen",
		"Shuffle tracks": "Titel zufällig abspielen",
	} {
		if got := translator.L(key); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
}

func TestGermanPlaybackNounsRemainUnchanged(t *testing.T) {
	translator := newTranslator("de")
	for key, want := range map[string]string{
		"Play Queue":   "Wiedergabeliste",
		"Playback":     "Wiedergabe",
		"Play count":   "Anzahl der Wiedergaben",
		"Plays":        "Wiedergaben",
		"Endless play": "Endlose Wiedergabe",
		"Now Playing":  "Aktuelle Wiedergabe",
		"Shuffled":     "Zufällig gemischt",
	} {
		if got := translator.L(key); got != want {
			t.Errorf("%s = %q, want unchanged %q", key, got, want)
		}
	}
}

func TestGermanShuffleButtonUsesAbspielen(t *testing.T) {
	m := newPageStateTestModel()
	m.tr = newTranslator("de")
	m.route.Set(routeFavorites)
	m.detailTab.Set(2)
	tt := mygoUI.NewTester(func() { m.browsingControls(routeFavorites) }, 1200, 160)
	defer tt.Close()
	if !tt.HasText("Zufällig abspielen") {
		t.Fatal("shuffle button does not use abspielen")
	}
	if tt.HasText("Zufallswiedergabe") {
		t.Fatal("old Zufallswiedergabe label is still visible")
	}
}
