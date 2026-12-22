package ui

import (
	"image/color"
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func newQueueLayoutModel(t *testing.T) (*Model, []queueItem, *themeManager) {
	t.Helper()
	m := newCoverTestModel()
	previous := currentThemeManager
	t.Cleanup(func() { currentThemeManager = previous })
	themes := newThemeManager(&backend.App{Config: backend.DefaultConfig("test")})
	themes.rebuild()
	m.themes = themes
	m.nowPlaying = mygoUI.NewSignalFunc[mediaprovider.MediaItem](nil, nil)
	m.covers["one"] = &coverImage{signal: mygoUI.NewSignal[mygoUI.ImageSource](
		mygoUI.NewBitmap(solidNowPlayingTestImage(color.RGBA{R: 255, A: 255})),
	)}
	m.covers["two"] = &coverImage{signal: mygoUI.NewSignal[mygoUI.ImageSource](
		mygoUI.NewBitmap(solidNowPlayingTestImage(color.RGBA{B: 255, A: 255})),
	)}
	items := []queueItem{
		{Index: 0, Item: &mediaprovider.Track{ID: "one", Title: "One", CoverArtID: "one", ArtistNames: []string{"Artist"}, ArtistIDs: []string{"artist"}}},
		{Index: 1, Item: &mediaprovider.Track{ID: "two", Title: "Two", CoverArtID: "two", ArtistNames: []string{"Artist"}, ArtistIDs: []string{"artist"}}},
	}
	return m, items, themes
}

func requireQueuePixelNear(t *testing.T, tt *mygoUI.Tester, x, y int, want color.RGBA) {
	t.Helper()
	got := tt.Image().RGBAAt(x, y)
	if colorChannelDistance(got, want) > 3 {
		t.Fatalf("pixel (%d,%d) = %#v, want near %#v", x, y, got, want)
	}
}

func TestQueueRowsHaveCoverGapAndAlignedSelection(t *testing.T) {
	m, items, themes := newQueueLayoutModel(t)
	selected := mygoUI.NewSet[int](0)
	tt := mygoUI.NewTester(func() {
		mygoUI.Current().SetTheme(themes.dark)
		list := mygoUI.List(items, func(item queueItem) int { return item.Index },
			func(item queueItem, row mygoUI.ListRow) { m.queueRow(item, row, false) }).
			RowHeight(queueRowHeight).SelectMany(selected)
		withTrackSelection(list)
	}, 400, 140)

	red := color.RGBA{R: 255, A: 255}
	blue := color.RGBA{B: 255, A: 255}
	pageBackground := themes.color("PageBackground", true)
	backgroundRGBA := color.RGBA{R: pageBackground.R, G: pageBackground.G, B: pageBackground.B, A: 255}
	selectionRGBA := compositeSelectionColor(themes.color("Selection", true), pageBackground)

	// The first cover starts after 4 DIP padding and is 52 DIP high.
	requireQueuePixelNear(t, tt, 60, 2, selectionRGBA)
	requireQueuePixelNear(t, tt, 60, 10, red)
	// Row two starts at 60, but its cover starts at 64: an 8 DIP gap.
	requireQueuePixelNear(t, tt, 60, 60, backgroundRGBA)
	requireQueuePixelNear(t, tt, 60, 70, blue)
	// The selection rectangle covers the full 60 DIP row, not only 52 DIP.
	requireQueuePixelNear(t, tt, 12, 59, selectionRGBA)
	requireQueuePixelNear(t, tt, 12, 61, backgroundRGBA)
}
