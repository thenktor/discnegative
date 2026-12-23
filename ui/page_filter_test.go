package ui

import (
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func TestPageSearchFieldLabelMatchesRouteType(t *testing.T) {
	for _, test := range []struct {
		route string
		want  string
	}{
		{route: "album:1", want: "Filter"},
		{route: "artist:1", want: "Filter"},
		{route: "playlist:1", want: "Filter"},
		{route: routeAlbums, want: "Search page"},
		{route: routeArtists, want: "Search page"},
		{route: routeTracks, want: "Search page"},
	} {
		m := newPageStateTestModel()
		tt := mygoUI.NewTester(func() { m.pageSearchField(test.route) }, 500, 100)
		info, ok := tt.AccessByRole(mygoUI.RoleTextField, test.want)
		if !ok {
			t.Errorf("route %q has no field labeled %q", test.route, test.want)
			continue
		}
		if info.Placeholder != test.want {
			t.Errorf("route %q placeholder = %q, want %q", test.route, info.Placeholder, test.want)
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
			tt.Focus("Filter")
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
	tt.Focus("Filter")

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
	if !tt.Focused("Filter") {
		t.Fatal("clear button moved focus out of the filter field")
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

func TestServerSearchRouteStillLoadsOnSubmit(t *testing.T) {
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
			t.Fatalf("server search route %q load calls = %d, want 1", route, calls)
		}
	}
}
