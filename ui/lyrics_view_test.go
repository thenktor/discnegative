package ui

import (
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func TestLyricsEmptyStateIsCenteredWithInfoIcon(t *testing.T) {
	m := newRightPanelTestModel(t)
	m.rightTab.Set("lyrics")
	tt := mygoUI.NewTester(m.lyricsView, 300, 400)
	message, ok := tt.Find("Lyrics not available")
	if !ok {
		t.Fatal("lyrics empty-state message is missing")
	}
	if message.W < 100 || message.H > 80 {
		t.Fatalf("empty-state message is laid out vertically: %+v", message)
	}
	container, ok := tt.Find("lyrics-empty")
	if !ok {
		t.Fatal("lyrics empty-state container is missing")
	}
	content, ok := tt.Find("lyrics-empty-content")
	if !ok {
		t.Fatal("lyrics empty-state content row is missing")
	}
	contentMiddle := content.X + content.W/2
	containerMiddle := container.X + container.W/2
	if diff := contentMiddle - containerMiddle; diff < -1 || diff > 1 {
		t.Fatalf("empty-state content is not centered: content %+v container %+v", content, container)
	}
	icon, ok := tt.Find("lyrics-empty-icon")
	if !ok {
		t.Fatal("lyrics empty-state info icon is missing")
	}
	if icon.W != 20 || icon.H != 20 {
		t.Fatalf("info icon size = %vx%v, want 20x20", icon.W, icon.H)
	}
	if icon.X+icon.W > message.X {
		t.Fatalf("info icon is not left of the message: icon %+v message %+v", icon, message)
	}
	if message.H < 20 {
		t.Fatalf("empty-state text is not enlarged: %+v", message)
	}
	if m.extras.lyricsListElement != nil {
		t.Fatal("empty state retained a stale lyrics list element")
	}

	m.lyricsLoad.Set(true)
	tt.Frame()
	if tt.HasText("Lyrics not available") {
		t.Fatal("empty-state message is visible while lyrics are loading")
	}
	m.lyricsLoad.Set(false)
	tt.Frame()
	if !tt.HasText("Lyrics not available") {
		t.Fatal("empty-state message did not return after loading")
	}
}

func TestLyricsLoadingStateIsVisible(t *testing.T) {
	m := newRightPanelTestModel(t)
	m.rightTab.Set("lyrics")
	m.lyricsLoad.Set(true)
	loadingLabel := m.L("Loading lyrics")
	tt := mygoUI.NewTester(m.lyricsView, 300, 400)
	if !tt.HasText(loadingLabel) {
		t.Fatal("lyrics loading state is not visible")
	}
	if tt.HasText("Lyrics not available") {
		t.Fatal("not-available state is visible while lyrics are loading")
	}
	if _, ok := tt.AccessByRole(mygoUI.RoleProgress, loadingLabel); !ok {
		t.Fatal("lyrics loading spinner is missing")
	}
	message, ok := tt.Find("lyrics-loading-message")
	if !ok {
		t.Fatal("lyrics loading message is missing")
	}
	if message.W < 100 || message.H > 80 {
		t.Fatalf("loading message is laid out vertically: %+v", message)
	}
	if m.extras.lyricsListElement != nil {
		t.Fatal("loading state retained a stale lyrics list element")
	}

	m.lyricsLoad.Set(false)
	tt.Frame()
	if tt.HasText(loadingLabel) {
		t.Fatal("loading state remained visible after loading finished")
	}
	if !tt.HasText("Lyrics not available") {
		t.Fatal("not-available state did not appear after loading finished")
	}
}

func TestLyricsLoadingStateGermanTranslation(t *testing.T) {
	tr := newTranslator("de")
	if got := tr.L("Loading lyrics"); got != "Songtext wird geladen…" {
		t.Fatalf("German loading label = %q", got)
	}
}

func TestLyricsLinesReserveScrollbarSpace(t *testing.T) {
	m := newRightPanelTestModel(t)
	m.rightTab.Set("lyrics")
	tt := mygoUI.NewTester(m.lyricsView, 300, 400)
	m.lyrics.Set(&mediaprovider.Lyrics{Synced: true, Lines: []mediaprovider.LyricLine{
		{Text: "First line", Start: 0},
		{Text: "Second line", Start: 2},
	}})
	tt.Frame()
	if m.extras.lyricsListElement == nil {
		t.Fatal("lyrics list element was not created")
	}
	list := m.extras.lyricsListElement.Bounds()
	line, ok := tt.AccessByRole(mygoUI.RoleText, "First line")
	if !ok {
		t.Fatal("first lyric line is missing")
	}
	remaining := list.X + list.W - (line.Bounds.X + line.Bounds.W)
	if remaining < contentScrollbarReserve {
		t.Fatalf("lyric text reaches into the scrollbar: only %v DIP remain, want %v (list %+v line %+v)", remaining, contentScrollbarReserve, list, line.Bounds)
	}
}

func TestLyricsLinesReplaceEmptyState(t *testing.T) {
	m := newRightPanelTestModel(t)
	m.rightTab.Set("lyrics")
	tt := mygoUI.NewTester(m.lyricsView, 300, 400)
	m.lyrics.Set(&mediaprovider.Lyrics{Synced: true, Lines: []mediaprovider.LyricLine{
		{Text: "First line", Start: 0},
		{Text: "Second line", Start: 2},
	}})
	tt.Frame()
	if !tt.HasText("First line") || !tt.HasText("Second line") {
		t.Fatal("lyrics lines are not shown")
	}
	if tt.HasText("Lyrics not available") {
		t.Fatal("empty-state message remains visible with lyrics lines")
	}
	if m.extras.lyricsListElement == nil {
		t.Fatal("lyrics list element was not created for lyric lines")
	}

	m.lyrics.Set(nil)
	tt.Frame()
	if !tt.HasText("Lyrics not available") {
		t.Fatal("empty state did not return after lyrics were cleared")
	}
	if m.extras.lyricsListElement != nil {
		t.Fatal("cleared lyrics retained a stale list element")
	}
}
