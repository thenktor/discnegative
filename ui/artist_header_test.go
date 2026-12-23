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

func TestDetailHeaderTitleAlignsWithCoverAndCompactButtonIsSmall(t *testing.T) {
	m := newArtistHeaderTestModel(t)
	m.detailTitle.Set("Paradise Lost")
	tt := mygoUI.NewTester(func() { m.detailHeader("artist:1") }, 1000, 500)
	cover, ok := tt.Find("detail-cover")
	if !ok {
		t.Fatal("detail cover is missing")
	}
	title, ok := tt.Find("Paradise Lost")
	if !ok {
		t.Fatal("detail title is missing")
	}
	if diff := title.Y - cover.Y; diff < -1 || diff > 1 {
		t.Fatalf("title y = %v, cover y = %v; title wastes vertical space", title.Y, cover.Y)
	}

	header, _ := tt.Find("detail-header")
	tt.MoveTo(mygoUI.Point{X: header.X + 20, Y: header.Y + 20})
	tt.Frame()
	button, ok := tt.Find("Compact header")
	if !ok {
		t.Fatal("compact header button is missing on hover")
	}
	if button.W > 20 || button.H > 20 {
		t.Fatalf("compact header button is too large: %+v", button)
	}
	if button.X < header.X || button.X+button.W > header.X+header.W+1 {
		t.Fatalf("compact header button lies outside the header: button %+v header %+v", button, header)
	}
	topGap := button.Y - header.Y
	rightGap := header.X + header.W - (button.X + button.W)
	if diff := topGap - rightGap; diff < -1 || diff > 1 {
		t.Fatalf("compact header insets differ: top %v, right %v (button %+v header %+v)", topGap, rightGap, button, header)
	}
	if diff := topGap - compactHeaderInset; diff < -1 || diff > 1 {
		t.Fatalf("compact header top inset = %v, want %v", topGap, compactHeaderInset)
	}
	if button.X+button.W > 1000 {
		t.Fatalf("compact header button protrudes past the page: button %+v header %+v", button, header)
	}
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
