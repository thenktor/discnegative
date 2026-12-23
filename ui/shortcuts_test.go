package ui

import (
	"slices"
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func TestShortcutRoutesMatchToolbar(t *testing.T) {
	want := []string{
		routeNowPlaying, routeFavorites, routeAlbums, routeArtists,
		routeGenres, routePlaylists, routeTracks, routeRadios,
	}
	if !slices.Equal(shortcutRoutes, want) {
		t.Fatalf("shortcut routes = %v, want %v", shortcutRoutes, want)
	}
}

func TestCmdFFocusesDetailPageSearch(t *testing.T) {
	m := newNowPlayingLayoutModel(t)
	m.route = mygoUI.NewSignal("playlist:1")
	m.detailTitle = mygoUI.NewSignal("Playlist")
	m.detailSubtitle = mygoUI.NewSignal("")
	m.detailCoverID = mygoUI.NewSignal("")
	m.extras.compactHeader = mygoUI.NewSignal(false)
	m.extras.detailArtistImage = mygoUI.NewSignal[mygoUI.ImageSource](nil)
	m.extras.detailPlaylist = mygoUI.NewSignal[*mediaprovider.Playlist](nil)
	m.extras.pageQuery = mygoUI.NewSignal("")
	tt := mygoUI.NewTester(func() {
		m.detailHeader("playlist:1")
		m.installAllShortcuts()
	}, 600, 400)
	tt.Key(mygoUI.Cmd, mygoUI.KeyF)
	if !tt.Focused("Search page") {
		t.Fatal("Cmd+F did not focus the detail page search field")
	}
}

func TestCmdFFocusesCurrentPageSearch(t *testing.T) {
	m := &Model{
		tr:    newTranslator("en"),
		route: mygoUI.NewSignal(routePlaylists),
		query: mygoUI.NewSignal(""),
		extras: &modelExtras{
			pageQuery: mygoUI.NewSignal(""),
			viewMode:  mygoUI.NewSignal("list"),
		},
	}
	tt := mygoUI.NewTester(func() {
		mygoUI.TextInput(m.query).Label("Search Everywhere").Ref(&m.searchInput)
		m.browsingControls(routePlaylists)
		m.installAllShortcuts()
	}, 500, 200)

	tt.Key(mygoUI.Cmd, mygoUI.KeyF)
	if !tt.Focused("Search page") {
		t.Fatal("Cmd+F did not focus the current page search field")
	}

	m.route.Set(routeAlbums)
	tt.Key(mygoUI.Cmd, mygoUI.KeyF)
	if tt.Focused("Search Everywhere") {
		t.Fatal("Cmd+F incorrectly fell back to the global search field")
	}
}
