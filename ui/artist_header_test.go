package ui

import (
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func newArtistHeaderTestModel(t *testing.T) *Model {
	m := newNowPlayingLayoutModel(t)
	m.App = &backend.App{Config: backend.DefaultConfig("test")}
	m.route = mygoUI.NewSignal("artist:1")
	m.detailTitle = mygoUI.NewSignal("")
	m.detailSubtitle = mygoUI.NewSignal("")
	m.detailCoverID = mygoUI.NewSignal("")
	m.detailKind = mygoUI.NewSignal("")
	m.extras.detailArtist = mygoUI.NewSignal[*mediaprovider.Artist](nil)
	m.extras.detailArtistInfo = mygoUI.NewSignal[*mediaprovider.ArtistInfo](nil)
	m.extras.detailArtistImage = mygoUI.NewSignal[mygoUI.ImageSource](nil)
	m.extras.detailFavorite = mygoUI.NewSignal(false)
	m.extras.compactHeader = mygoUI.NewSignal(false)
	m.extras.viewMode = mygoUI.NewSignal("grid")
	m.extras.discographySort = mygoUI.NewSignal("Year (descending)")
	m.extras.trackSort = mygoUI.NewSignal("")
	m.extras.columns = mygoUI.NewSignalFunc([]string(nil), nil)
	m.extras.pageQuery = mygoUI.NewSignal("")
	m.extras.settingsDisableFavorites = mygoUI.NewSignal(false)
	m.extras.settingsDisableRatings = mygoUI.NewSignal(false)
	return m
}

func TestArtistHeaderPlaceholderPreventsLoadShift(t *testing.T) {
	m := newArtistHeaderTestModel(t)
	tt := mygoUI.NewTester(func() {
		mygoUI.Column().Children(func() {
			m.detailOrCollectionHeader("artist:1")
			mygoUI.Text("Actions").Label("actions")
		})
	}, 800, 600)

	if _, ok := tt.Find("artist-byline"); !ok {
		t.Fatal("artist information placeholder is not visible while loading")
	}
	if !tt.HasText("Loading") {
		t.Fatal("loading title placeholder is missing")
	}
	action, ok := tt.AccessNamed("Play Discography")
	if !ok || !action.Disabled {
		t.Fatal("artist action was not disabled before artist data arrived")
	}
	actionsBefore, _ := tt.Find("actions")

	m.detailTitle.Set("Artist")
	m.detailSubtitle.Set("1 Album")
	m.detailKind.Set("artist")
	m.extras.detailArtist.Set(&mediaprovider.Artist{ID: "1", Name: "Artist"})
	m.extras.detailArtistInfo.Set(&mediaprovider.ArtistInfo{Biography: "<p>Biography</p>"})
	tt.Frame()

	actionsAfter, _ := tt.Find("actions")
	if actionsAfter.Y != actionsBefore.Y {
		t.Fatalf("actions moved from y=%v to y=%v when artist information arrived", actionsBefore.Y, actionsAfter.Y)
	}
	action, ok = tt.AccessNamed("Play Discography")
	if !ok || action.Disabled {
		t.Fatal("artist action remained disabled after artist data arrived")
	}
}
