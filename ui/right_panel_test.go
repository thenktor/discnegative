package ui

import (
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func newRightPanelTestModel(t *testing.T) *Model {
	t.Helper()
	previous := currentThemeManager
	t.Cleanup(func() { currentThemeManager = previous })
	m := newPageStateTestModel()
	m.route = mygoUI.NewSignal(routeNowPlaying)
	m.rightTab = mygoUI.NewSignal("queue")
	m.nowPlaying = mygoUI.NewSignalFunc[mediaprovider.MediaItem](nil, nil)
	m.queue = mygoUI.NewSignalFunc([]queueItem(nil), nil)
	m.selectedQueue = mygoUI.NewSignal(-1)
	m.lyrics = mygoUI.NewSignal[*mediaprovider.Lyrics](nil)
	m.lyricsLoad = mygoUI.NewSignal(false)
	m.extras.queueSelection = mygoUI.NewSet[int]()
	m.extras.queueScroll = mygoUI.NewScrollState()
	m.extras.lyricsScroll = mygoUI.NewScrollState()
	m.themes = newThemeManager(m.App)
	m.themes.rebuild()
	return m
}

func TestRightPanelUsesRealTabs(t *testing.T) {
	m := newRightPanelTestModel(t)
	tt := mygoUI.NewTester(m.rightPanel, 500, 400)
	for _, label := range []string{"Play Queue", "Lyrics"} {
		if _, ok := tt.AccessByRole(mygoUI.RoleTab, label); !ok {
			t.Errorf("tab %q is missing", label)
		}
		if _, ok := tt.AccessByRole(mygoUI.RoleLink, label); ok {
			t.Errorf("tab %q is still implemented as a text link", label)
		}
	}
	if _, ok := tt.AccessByRole(mygoUI.RoleTabPanel, ""); !ok {
		t.Fatal("tab panel is missing")
	}

	if err := tt.Click("Lyrics"); err != nil {
		t.Fatalf("select lyrics tab: %v", err)
	}
	if m.rightTab.Peek() != "lyrics" {
		t.Fatal("lyrics tab did not update rightTab")
	}
	if !tt.Checked("Lyrics") {
		t.Fatal("lyrics tab is not checked after selection")
	}
	if !tt.HasText("Lyrics not available") {
		t.Fatal("lyrics panel is not shown after selecting its tab")
	}

	if err := tt.Click("Play Queue"); err != nil {
		t.Fatalf("select queue tab: %v", err)
	}
	if m.rightTab.Peek() != "queue" {
		t.Fatal("queue tab did not restore rightTab")
	}
	if !tt.HasText("Play queue is empty") {
		t.Fatal("queue panel is not shown after selecting its tab")
	}
}

func TestRightTabIndexForName(t *testing.T) {
	if got := rightTabIndexForName("queue"); got != 0 {
		t.Fatalf("queue index = %d, want 0", got)
	}
	if got := rightTabIndexForName("lyrics"); got != 1 {
		t.Fatalf("lyrics index = %d, want 1", got)
	}
	if got := rightTabIndexForName("other"); got != 0 {
		t.Fatalf("fallback index = %d, want 0", got)
	}
}
