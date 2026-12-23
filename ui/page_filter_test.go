package ui

import (
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func TestPageSearchFieldUsesSearchPageLabel(t *testing.T) {
	for _, route := range []string{
		routeAlbums, routeArtists, routeTracks, routeFavorites,
		routeGenres, routeRadios, routePlaylists, routeSearch,
		"album:1", "artist:1", "playlist:1", "genre:1",
	} {
		m := newPageStateTestModel()
		tt := mygoUI.NewTester(func() { m.pageSearchField(route) }, 500, 100)
		info, ok := tt.AccessByRole(mygoUI.RoleTextField, "Search page")
		if !ok {
			t.Errorf("route %q has no field labeled Search page", route)
			continue
		}
		if info.Placeholder != "Search page" {
			t.Errorf("route %q placeholder = %q, want Search page", route, info.Placeholder)
		}
		if _, ok := tt.AccessByRole(mygoUI.RoleTextField, "Filter"); ok {
			t.Errorf("route %q still uses the Filter label", route)
		}
	}
}

func TestPageSearchFieldGermanUsesSearchPage(t *testing.T) {
	for _, route := range []string{routeAlbums, routeArtists, routeTracks, routeFavorites, "genre:1", "album:1"} {
		m := newPageStateTestModel()
		m.tr = newTranslator("de")
		tt := mygoUI.NewTester(func() { m.pageSearchField(route) }, 500, 100)
		info, ok := tt.AccessByRole(mygoUI.RoleTextField, "Durchsuche Seite")
		if !ok || info.Placeholder != "Durchsuche Seite" {
			t.Errorf("German route %q does not use Durchsuche Seite: info=%+v present=%v", route, info, ok)
		}
		if tt.HasText("Suchseite") {
			t.Errorf("German route %q still shows Suchseite", route)
		}
		if _, ok := tt.AccessByRole(mygoUI.RoleTextField, "Filter"); ok {
			t.Errorf("German route %q still uses the Filter label", route)
		}
	}
}

func TestDetailFilterDoesNotReloadRoute(t *testing.T) {
	for _, route := range []string{"album:1", "artist:1", "playlist:1"} {
		t.Run(route, func(t *testing.T) {
			m := newPageStateTestModel()
			calls := 0
			m.loadRouteFunc = func(string) { calls++ }
			m.route.Set(route)
			m.pageState(route).loaded = true
			m.detailTitle.Set("Header")
			info := &mediaprovider.ArtistInfo{Biography: "Biography"}
			m.extras.detailArtistInfo.Set(info)
			m.tracks.Set([]*mediaprovider.Track{{Title: "Alpha"}, {Title: "Beta"}})
			m.albums.Set([]*mediaprovider.Album{{Name: "Alpha"}, {Name: "Beta"}})
			m.extras.pageQuery.Set("Alpha")

			m.pageSearchChanged(route)
			if m.extras.pageSearchTimer != nil {
				t.Fatal("local detail filter started a reload timer")
			}
			tt := mygoUI.NewTester(func() {
				m.ctx = mygoUI.Current()
				m.pageSearchField(route)
			}, 500, 100)
			tt.Focus("Search page")
			tt.Key(0, mygoUI.KeyEnter)
			tt.Frame()

			if calls != 0 {
				t.Fatalf("detail filter reloaded the route %d times", calls)
			}
			if m.detailTitle.Peek() != "Header" || m.extras.detailArtistInfo.Peek() != info {
				t.Fatal("detail header or artist info was reloaded")
			}
			if got := len(m.filteredTracks(m.tracks)()); got != 1 {
				t.Fatalf("filtered track count = %d, want 1", got)
			}
			if route == "artist:1" {
				if got := len(m.filteredAlbums(m.albums)()); got != 1 {
					t.Fatalf("filtered album count = %d, want 1", got)
				}
			}
		})
	}
}

func TestFilterFieldClearButtonAndEscape(t *testing.T) {
	m := newPageStateTestModel()
	calls := 0
	m.loadRouteFunc = func(string) { calls++ }
	m.route.Set("album:1")
	m.pageState("album:1").loaded = true
	m.tracks.Set([]*mediaprovider.Track{{Title: "Alpha"}, {Title: "Beta"}})
	m.extras.pageQuery.Set("Alpha")
	tt := mygoUI.NewTester(func() {
		m.ctx = mygoUI.Current()
		m.pageSearchField("album:1")
	}, 500, 100)
	tt.Focus("Search page")

	clear, ok := tt.Find("Clear")
	if !ok {
		t.Fatal("clear button is missing for a non-empty filter")
	}
	if clear.W != 16 || clear.H != 16 {
		t.Fatalf("clear button size = %vx%v, want 16x16", clear.W, clear.H)
	}
	if err := tt.Click("Clear"); err != nil {
		t.Fatalf("click filter clear button: %v", err)
	}
	if m.extras.pageQuery.Peek() != "" {
		t.Fatal("clear button did not empty the filter")
	}
	if _, ok := tt.Find("Clear"); ok {
		t.Fatal("clear button is still visible for an empty filter")
	}
	if !tt.Focused("Search page") {
		t.Fatal("clear button moved focus out of the search field")
	}
	if got := len(m.filteredTracks(m.tracks)()); got != 2 {
		t.Fatalf("cleared filter shows %d tracks, want 2", got)
	}

	m.extras.pageQuery.Set("Alpha")
	tt.Frame()
	tt.Key(0, mygoUI.KeyEscape)
	if m.extras.pageQuery.Peek() != "" {
		t.Fatal("Escape did not clear the focused filter")
	}
	if got := len(m.filteredTracks(m.tracks)()); got != 2 {
		t.Fatalf("Escape-cleared filter shows %d tracks, want 2", got)
	}
	if calls != 0 {
		t.Fatalf("clearing the filter reloaded the route %d times", calls)
	}
}

func TestServerBackedRouteStillLoadsOnSubmit(t *testing.T) {
	for _, route := range []string{routeAlbums, routeArtists} {
		m := newPageStateTestModel()
		calls := 0
		m.loadRouteFunc = func(string) { calls++ }
		m.route.Set(route)
		t.Cleanup(func() {
			if m.extras.pageSearchTimer != nil {
				m.extras.pageSearchTimer.Stop()
			}
		})
		tt := mygoUI.NewTester(func() { m.pageSearchField(route) }, 500, 100)
		tt.Focus("Search page")
		tt.Key(0, mygoUI.KeyEnter)
		if calls != 1 {
			t.Fatalf("server-backed route %q load calls = %d, want 1", route, calls)
		}
	}
}
