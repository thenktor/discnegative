package ui

import (
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
)

func TestGenreAndPlaylistSortControlsShareSearchRow(t *testing.T) {
	for _, route := range []string{routeGenres, routePlaylists} {
		t.Run(route, func(t *testing.T) {
			m := newTrackListTestModel(route)
			m.extras.viewMode.Set("list")
			tt := mygoUI.NewTester(func() {
				mygoUI.Column().Style(fillStyle).Children(func() {
					m.collectionHeader(route)
					m.routeContent(route)
				})
			}, 1200, 500)
			search, searchOK := tt.Find("Search page")
			sort, sortOK := tt.Find("Sort")
			if !searchOK || !sortOK {
				t.Fatalf("missing search/sort geometry: search=%+v/%v sort=%+v/%v", search, searchOK, sort, sortOK)
			}
			searchMiddle := search.Y + search.H/2
			sortMiddle := sort.Y + sort.H/2
			if difference := searchMiddle - sortMiddle; difference < -1 || difference > 1 {
				t.Errorf("sort icon is not in the search row: search %+v sort %+v", search, sort)
			}
			if sort.X < search.X+search.W {
				t.Errorf("sort icon is not right of the search field: search %+v sort %+v", search, sort)
			}
			sortIcons := 0
			for _, access := range tt.AccessAll() {
				if access.Name == "Sort" {
					sortIcons++
				}
			}
			if sortIcons != 1 {
				t.Errorf("sort icon count = %d, want exactly one in the browsing header", sortIcons)
			}

			if route == routePlaylists {
				controls, ok := tt.Find("view-mode-buttons")
				if !ok {
					t.Fatal("playlist view-mode controls are missing")
				}
				controlsMiddle := controls.Y + controls.H/2
				if difference := searchMiddle - controlsMiddle; difference < -1 || difference > 1 {
					t.Errorf("view controls are not in the search row: search %+v controls %+v", search, controls)
				}
				if gap := sort.X - (controls.X + controls.W); gap < 5 || gap > 7 {
					t.Errorf("Grid/List does not precede Sort: gap %v", gap)
				}
			}
			tt.Close()
		})
	}
}
