package ui

import (
	"testing"
	"time"

	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func TestTranslatorLoadsCatalogsWithPluralObjects(t *testing.T) {
	english := newTranslator("en")
	if got := english.L("Albums"); got != "Albums" {
		t.Fatalf("English catalog was not loaded: Albums = %q", got)
	}
	if len(english.messages) < 300 {
		t.Fatalf("only %d English messages loaded", len(english.messages))
	}
	if _, exists := english.messages["playlist.addedtracks"]; exists {
		t.Fatal("plural object was incorrectly loaded as a string message")
	}

	german := newTranslator("de")
	if got := german.L("Albums"); got != "Alben" {
		t.Fatalf("German translation = %q, want Alben", got)
	}
	if got := german.L("untranslated test key"); got != "untranslated test key" {
		t.Fatalf("missing key did not fall back to its source text: %q", got)
	}
}

func TestTrackSorting(t *testing.T) {
	a := &mediaprovider.Track{Title: "Alpha", Duration: 2 * time.Minute, PlayCount: 2, Rating: 3}
	b := &mediaprovider.Track{Title: "Beta", Duration: time.Minute, PlayCount: 5, Rating: 5}
	if !lessTrack(a, b, "Title (A-Z)") || lessTrack(b, a, "Title (A-Z)") {
		t.Fatal("title sorting is incorrect")
	}
	if !lessTrack(b, a, "Duration (shortest)") {
		t.Fatal("duration sorting is incorrect")
	}
	if !lessTrack(b, a, "Play count") || !lessTrack(b, a, "Rating") {
		t.Fatal("play count or rating sorting is incorrect")
	}
}

func TestFormatBytes(t *testing.T) {
	for size, want := range map[int64]string{
		0: "0.00 B", 1000: "1000 B", 1001: "1.00 KB", 1024: "1.02 KB",
		1048576: "1.05 MB", 1000000000: "1000 MB", 1000000001: "1.00 GB",
	} {
		if got := formatBytes(size); got != want {
			t.Errorf("formatBytes(%d) = %q, want %q", size, got, want)
		}
	}
}

func TestPlainTextHTML(t *testing.T) {
	if got := plainTextHTML("<p>Hello <strong>world</strong></p>"); got != "Hello world" {
		t.Fatalf("plainTextHTML = %q", got)
	}
}

func TestFormatTotalTime(t *testing.T) {
	m := &Model{tr: newTranslator("en")}
	for seconds, want := range map[float64]string{
		0: "0:00", 65: "1:05", 3599: "59:59", 3600: "1 hr",
		3661: "1 hr 1 min 1 sec", 90061: "1 day 1 hr 1 min 1 sec",
	} {
		if got := m.formatTotalTime(seconds); got != want {
			t.Errorf("formatTotalTime(%v) = %q, want %q", seconds, got, want)
		}
	}
}

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		seconds float64
		want    string
	}{
		{-1, "0:00"},
		{0, "0:00"},
		{42, "0:42"},
		{65, "1:05"},
		{3599, "59:59"},
		{3600, "60:00"},
		{3661, "61:01"},
	}
	for _, test := range tests {
		if got := formatDuration(test.seconds); got != test.want {
			t.Errorf("formatDuration(%v) = %q, want %q", test.seconds, got, test.want)
		}
	}
}
