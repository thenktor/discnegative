package ui

import (
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
)

func TestToolbarGroupsCenterNavigation(t *testing.T) {
	for _, width := range []float32{1200, 1600} {
		m := newPageStateTestModel()
		tt := mygoUI.NewTester(m.toolbar, width, 140)
		toolbar, ok := tt.Find("toolbar")
		if !ok {
			t.Fatal("toolbar is missing")
		}
		left, ok := tt.Find("toolbar-left")
		if !ok {
			t.Fatal("left toolbar group is missing")
		}
		center, ok := tt.Find("toolbar-center")
		if !ok {
			t.Fatal("center toolbar group is missing")
		}
		right, ok := tt.Find("toolbar-right")
		if !ok {
			t.Fatal("right toolbar group is missing")
		}

		middle := center.X + center.W/2
		if diff := middle - width/2; diff < -1 || diff > 1 {
			t.Errorf("navigation midpoint at width %v = %v, want %v (center %+v)", width, middle, width/2, center)
		}
		if diff := left.X - toolbar.X - 12; diff < -1 || diff > 1 {
			t.Errorf("left group starts at %v, want toolbar x+12 (%+v)", left.X, toolbar)
		}
		if diff := right.X + right.W - toolbar.X - toolbar.W + 12; diff < -1 || diff > 1 {
			t.Errorf("right group ends at %v, want toolbar right-12 (right %+v, toolbar %+v)", right.X+right.W, right, toolbar)
		}
	}
}

func TestToolbarHeightIsCompact(t *testing.T) {
	m := newPageStateTestModel()
	tt := mygoUI.NewTester(m.toolbar, 1200, 140)
	toolbar, ok := tt.Find("toolbar")
	if !ok {
		t.Fatal("toolbar is missing")
	}
	if toolbar.H != 40 {
		t.Fatalf("toolbar height = %v, want 40", toolbar.H)
	}
	center, ok := tt.Find("toolbar-center")
	if !ok {
		t.Fatal("center toolbar group is missing")
	}
	toolbarMiddle := toolbar.Y + toolbar.H/2
	centerMiddle := center.Y + center.H/2
	if diff := centerMiddle - toolbarMiddle; diff < -1 || diff > 1 {
		t.Fatalf("center group is not vertically centered: toolbar middle %v, group middle %v", toolbarMiddle, centerMiddle)
	}
}

func TestToolbarHasNoGlobalSearchInput(t *testing.T) {
	m := newPageStateTestModel()
	tt := mygoUI.NewTester(m.toolbar, 1400, 140)
	if _, ok := tt.AccessByRole(mygoUI.RoleTextField, "Search Everywhere"); ok {
		t.Fatal("global search text field is still present in the toolbar")
	}
	if _, ok := tt.Find("Search Everywhere"); !ok {
		t.Fatal("quick search icon is missing")
	}
}

func TestToolbarButtonOrder(t *testing.T) {
	m := newPageStateTestModel()
	tt := mygoUI.NewTester(m.toolbar, 1400, 140)
	home, _ := tt.Find("Home")
	back, _ := tt.Find("Back")
	forward, _ := tt.Find("Forward")
	refresh, _ := tt.Find("Refresh")
	nowPlaying, _ := tt.Find("Now Playing")
	favorites, _ := tt.Find("Favorites")
	albums, _ := tt.Find("Albums")
	artists, _ := tt.Find("Artists")

	if !(home.X < back.X && back.X < forward.X && forward.X < refresh.X) {
		t.Fatal("history buttons are not ordered Home, Back, Forward, Refresh")
	}
	if refresh.X >= nowPlaying.X {
		t.Fatal("history group is not left of the navigation group")
	}
	if !(nowPlaying.X < favorites.X && favorites.X < albums.X && albums.X < artists.X) {
		t.Fatal("navigation buttons are not in the expected order")
	}
}
