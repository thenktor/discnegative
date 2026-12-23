package ui

import (
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func TestQuickSearchRendersCoverAndSubtitle(t *testing.T) {
	m := newPlaylistViewTestModel()
	artist := &mediaprovider.SearchResult{ID: "artist", Type: mediaprovider.ContentTypeArtist, Name: "Artist", Size: 1}
	playlist := &mediaprovider.SearchResult{ID: "playlist", Type: mediaprovider.ContentTypePlaylist, Name: "Playlist", Size: 2}
	m.setQuickResults([]*mediaprovider.SearchResult{artist, playlist})
	m.extras.quickOpen.Set(true)
	tt := mygoUI.NewTester(m.quickSearchDialog, 800, 600)

	if !tt.HasText("1 album") || !tt.HasText("2 tracks") {
		t.Fatal("quick search does not use the full search subtitles")
	}
	if m.extras.quickSelected.Peek() != searchResultKey(artist) {
		t.Fatal("first quick search result is not selected")
	}
	for _, result := range []*mediaprovider.SearchResult{artist, playlist} {
		count := 0
		for _, info := range tt.AccessAll() {
			if info.Name == result.Name {
				count++
			}
		}
		if count < 2 {
			t.Errorf("result %q does not have separate cover and text elements", result.Name)
		}
	}
}

func TestQuickSearchKeyboardOpensSelectedResult(t *testing.T) {
	m := newPlaylistViewTestModel()
	first := &mediaprovider.SearchResult{ID: "first", Type: mediaprovider.ContentTypeAlbum, Name: "First"}
	second := &mediaprovider.SearchResult{ID: "second", Type: mediaprovider.ContentTypeAlbum, Name: "Second"}
	m.setQuickResults([]*mediaprovider.SearchResult{first, second})
	m.extras.quickOpen.Set(true)
	var opened *mediaprovider.SearchResult
	m.openSearchResultFunc = func(result *mediaprovider.SearchResult) { opened = result }
	tt := mygoUI.NewTester(m.quickSearchDialog, 800, 600)

	tt.Key(0, mygoUI.KeyDown)
	if got := m.extras.quickSelected.Peek(); got != searchResultKey(second) {
		t.Fatalf("down selected %q, want second result", got)
	}
	tt.Key(0, mygoUI.KeyEnter)
	if opened != second {
		t.Fatal("enter did not open the selected result")
	}
	if m.extras.quickOpen.Peek() {
		t.Fatal("quick search stayed open after opening a result")
	}
}

func TestMoveQuickSelectionClamps(t *testing.T) {
	m := newPageStateTestModel()
	first := &mediaprovider.SearchResult{ID: "first", Type: mediaprovider.ContentTypeAlbum}
	second := &mediaprovider.SearchResult{ID: "second", Type: mediaprovider.ContentTypeAlbum}
	m.setQuickResults([]*mediaprovider.SearchResult{first, second})
	m.moveQuickSelection(-1)
	if got := m.extras.quickSelected.Peek(); got != searchResultKey(first) {
		t.Fatal("up moved before the first result")
	}
	m.moveQuickSelection(1)
	m.moveQuickSelection(1)
	if got := m.extras.quickSelected.Peek(); got != searchResultKey(second) {
		t.Fatal("down moved past the last result")
	}
}

func TestQuickSearchEscapeClosesDialog(t *testing.T) {
	m := newPlaylistViewTestModel()
	m.extras.quickOpen.Set(true)
	tt := mygoUI.NewTester(m.quickSearchDialog, 800, 600)
	tt.Key(0, mygoUI.KeyEscape)
	if m.extras.quickOpen.Peek() {
		t.Fatal("escape did not close quick search")
	}
}
