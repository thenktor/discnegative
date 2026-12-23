package ui

import (
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
)

func TestAlbumViewControlsAlignRight(t *testing.T) {
	for _, route := range []string{routeAlbums, routeFavorites, "genre:1"} {
		for _, mode := range []string{"grid", "list"} {
			m := newPageStateTestModel()
			m.route.Set(route)
			m.detailTab.Set(0)
			m.extras.settingsPlayInOrder = mygoUI.NewSignal(false)
			m.extras.viewMode.Set(mode)
			tt := mygoUI.NewTester(func() { m.browsingControls(routeAlbums) }, 1200, 160)
			controls, controlsOK := tt.Find("view-mode-buttons")
			gridButton, gridOK := tt.Find("Grid")
			listButton, listOK := tt.Find("List")
			sort, sortOK := tt.Find("Sort")
			filter, filterOK := tt.Find("Album filters")
			if !controlsOK || !gridOK || !listOK || !sortOK || !filterOK {
				t.Fatalf("%s mode: missing control geometry: controls=%+v/%v grid=%+v/%v list=%+v/%v sort=%+v/%v filter=%+v/%v", mode, controls, controlsOK, gridButton, gridOK, listButton, listOK, sort, sortOK, filter, filterOK)
			}

			rightEdge := float32(1200 - 16)
			if difference := sort.X + sort.W - rightEdge; difference < -1 || difference > 1 {
				t.Errorf("%s mode: sort right edge = %v, want %v", mode, sort.X+sort.W, rightEdge)
			}
			if difference := gridButton.X - controls.X; difference < -1 || difference > 1 {
				t.Errorf("%s mode: Grid is not the first view button: controls %+v grid %+v", mode, controls, gridButton)
			}
			if difference := listButton.X - (gridButton.X + gridButton.W) - 2; difference < -1 || difference > 1 {
				t.Errorf("%s mode: Grid/List order or gap is wrong: grid %+v list %+v", mode, gridButton, listButton)
			}
			if difference := controls.X + controls.W - (listButton.X + listButton.W); difference < -1 || difference > 1 {
				t.Errorf("%s mode: List is not the last view button: controls %+v list %+v", mode, controls, listButton)
			}
			if gap := sort.X - (controls.X + controls.W); gap < 5 || gap > 7 {
				t.Errorf("%s mode: Sort does not follow Grid/List: gap %v", mode, gap)
			}

			firstRight := controls
			if mode == "grid" {
				slider, sliderOK := tt.Find("Card size")
				if !sliderOK || slider.W <= 0 {
					t.Fatal("grid mode: card-size slider is missing")
				}
				firstRight = slider
				if gap := controls.X - (slider.X + slider.W); gap < 5 || gap > 7 {
					t.Errorf("grid mode: slider does not precede Grid/List: gap %v", gap)
				}
			} else if slider, ok := tt.Find("Card size"); ok && slider.W > 0 {
				t.Errorf("list mode: optional slider is visible: %+v", slider)
			}
			if gap := firstRight.X - (filter.X + filter.W); gap <= 6 {
				t.Errorf("%s mode: no flexible space before the right group: gap %v", mode, gap)
			}
			tt.Close()
		}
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
		{name: "playlists", route: routePlaylists, last: "Sort"},
		{name: "artist detail", route: "artist:1", last: "Columns"},
		{name: "favorite tracks", route: routeFavorites, last: "Columns", tab: 2},
		{name: "favorite albums", route: routeFavorites, last: "Sort", tab: 0},
		{name: "genre detail", route: "genre:1", last: "Sort"},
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
