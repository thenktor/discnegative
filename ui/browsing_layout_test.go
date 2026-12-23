package ui

import (
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
)

func TestAlbumViewControlsAlignRight(t *testing.T) {
	for _, mode := range []string{"grid", "list"} {
		m := newPageStateTestModel()
		m.route.Set(routeAlbums)
		m.extras.settingsPlayInOrder = mygoUI.NewSignal(false)
		m.extras.viewMode.Set(mode)
		tt := mygoUI.NewTester(func() { m.browsingControls(routeAlbums) }, 1200, 160)
		controls, ok := tt.Find("view-mode-buttons")
		if !ok {
			t.Fatalf("%s mode: view-mode controls are missing", mode)
		}
		rightEdge := float32(1200 - 16)
		if mode == "list" {
			if difference := controls.X + controls.W - rightEdge; difference < -1 || difference > 1 {
				t.Errorf("list mode: view controls right edge = %v, want %v (controls %+v)", controls.X+controls.W, rightEdge, controls)
			}
		}
		filter, filterOK := tt.Find("Album filters")
		sort, sortOK := tt.Find("Sort")
		if !filterOK || !sortOK {
			t.Fatalf("%s mode: missing filter/sort geometry: filter %+v/%v sort %+v/%v", mode, filter, filterOK, sort, sortOK)
		}
		if sort.X < filter.X+filter.W {
			t.Errorf("%s mode: sort did not move right of the album filter: filter %+v sort %+v", mode, filter, sort)
		}
		if gap := sort.X - (filter.X + filter.W); gap <= 6 {
			t.Errorf("%s mode: no flexible space between album filter and right group: gap %v", mode, gap)
		}
		if gap := controls.X - (sort.X + sort.W); gap < 5 || gap > 7 {
			t.Errorf("%s mode: sort and view controls are not adjacent in the right group: gap %v", mode, gap)
		}

		if mode == "grid" {
			slider, sliderOK := tt.Find("Card size")
			if !sliderOK {
				t.Fatal("grid mode: card-size slider is missing")
			}
			if difference := slider.X + slider.W - rightEdge; difference < -1 || difference > 1 {
				t.Errorf("grid mode: card-size right edge = %v, want %v (slider %+v)", slider.X+slider.W, rightEdge, slider)
			}
			if slider.X < controls.X+controls.W {
				t.Errorf("grid mode: card-size slider does not follow the view controls: controls %+v slider %+v", controls, slider)
			}
		}
		tt.Close()
	}
}

func TestBrowsingControlsAlignRightOnOtherRoutes(t *testing.T) {
	for _, test := range []struct {
		name  string
		route string
		last  string
		tab   int
	}{
		{name: "artists", route: routeArtists, last: "Sort"},
		{name: "tracks", route: routeTracks, last: "Columns"},
		{name: "album detail", route: "album:1", last: "Columns"},
		{name: "playlist detail", route: "playlist:1", last: "Columns"},
		{name: "playlists", route: routePlaylists, last: "view-mode-buttons"},
		{name: "artist detail", route: "artist:1", last: "view-mode-buttons"},
		{name: "favorite tracks", route: routeFavorites, last: "Columns", tab: 2},
		{name: "favorite albums", route: routeFavorites, last: "view-mode-buttons", tab: 0},
		{name: "genre detail", route: "genre:1", last: "view-mode-buttons"},
	} {
		t.Run(test.name, func(t *testing.T) {
			m := newPageStateTestModel()
			m.route.Set(test.route)
			m.detailTab.Set(test.tab)
			m.extras.settingsPlayInOrder = mygoUI.NewSignal(false)
			m.extras.viewMode.Set("list")
			tt := mygoUI.NewTester(func() { m.browsingControls(test.route) }, 1200, 160)
			last, ok := tt.Find(test.last)
			if !ok {
				t.Fatalf("last right-group control %q is missing", test.last)
			}
			rightEdge := float32(1200 - 16)
			if difference := last.X + last.W - rightEdge; difference < -1 || difference > 1 {
				t.Errorf("right edge of %q = %v, want %v (bounds %+v)", test.last, last.X+last.W, rightEdge, last)
			}
			tt.Close()
		})
	}
}
