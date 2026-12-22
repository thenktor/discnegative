package ui

import (
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
	"github.com/thenktor/discnegative/backend/player"
)

func newNowPlayingStatusTestModel() *Model {
	return &Model{
		tr:          newTranslator("en"),
		extras:      &modelExtras{playbackState: mygoUI.NewSignal(int(player.Stopped))},
		position:    mygoUI.NewSignal(0.0),
		duration:    mygoUI.NewSignal(0.0),
		detailTab:   mygoUI.NewSignal(0),
		lyricsLoad:  mygoUI.NewSignal(false),
		relatedLoad: mygoUI.NewSignal(false),
	}
}

func TestNowPlayingLoadingUsesActiveTab(t *testing.T) {
	m := newNowPlayingStatusTestModel()
	m.lyricsLoad.Set(true)
	m.relatedLoad.Set(true)
	if !m.nowPlayingLoading() {
		t.Fatal("lyrics loading is not shown on the lyrics tab")
	}
	m.lyricsLoad.Set(false)
	if m.nowPlayingLoading() {
		t.Fatal("related loading is shown while the lyrics tab is active")
	}
	m.detailTab.Set(1)
	if !m.nowPlayingLoading() {
		t.Fatal("related loading is not shown on the related tab")
	}
	m.relatedLoad.Set(false)
	m.lyricsLoad.Set(true)
	if m.nowPlayingLoading() {
		t.Fatal("lyrics loading is shown while the related tab is active")
	}
}

func TestNowPlayingStatusLoadingDoesNotChangeLayout(t *testing.T) {
	m := newNowPlayingStatusTestModel()
	tt := mygoUI.NewTester(m.nowPlayingStatusBar, 400, 40)
	before, ok := tt.Find("now-playing-status")
	if !ok {
		t.Fatal("status bar not found")
	}

	m.lyricsLoad.Set(true)
	tt.Frame()
	after, ok := tt.Find("now-playing-status")
	if !ok {
		t.Fatal("status bar disappeared while loading")
	}
	if after != before {
		t.Fatalf("status bar changed from %+v to %+v while loading", before, after)
	}
	loading, ok := tt.Find("Loading…")
	if !ok {
		t.Fatal("loading text is not visible")
	}
	wantRight := after.X + after.W - 16
	if difference := loading.X + loading.W - wantRight; difference < -1 || difference > 1 {
		t.Fatalf("loading text right edge = %v, want %v", loading.X+loading.W, wantRight)
	}

	m.lyricsLoad.Set(false)
	tt.Frame()
	hidden, _ := tt.Find("now-playing-status")
	if hidden != before {
		t.Fatalf("status bar changed from %+v to %+v after loading", before, hidden)
	}
}

func TestUpdateRelatedWithoutItemPreservesToolbarStatus(t *testing.T) {
	status := mygoUI.NewSignal("server status")
	relatedLoad := mygoUI.NewSignal(true)
	m := &Model{
		nowPlaying:  mygoUI.NewSignalFunc[mediaprovider.MediaItem](nil, nil),
		relatedLoad: relatedLoad,
		status:      status,
		extras: &modelExtras{
			related: mygoUI.NewSignalFunc([]mediaprovider.MediaItem(nil), nil),
		},
	}
	m.updateRelated()
	if got := status.Peek(); got != "server status" {
		t.Fatalf("toolbar status changed to %q", got)
	}
	if relatedLoad.Peek() {
		t.Fatal("related loading remained active without a current item")
	}
}
