package ui

import (
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func TestServerSearchSpinnerShowsDuringRequestWithoutMovingContent(t *testing.T) {
	m := newTrackListTestModel(routeAlbums)
	m.albums.Set([]*mediaprovider.Album{{ID: "album", Name: "Visible Album"}})
	m.extras.pageQuery.Set("no-match")
	tt := mygoUI.NewTester(func() { m.albumCollection(m.albums) }, 700, 400)
	defer tt.Close()
	before, ok := tt.Find("Visible Album")
	if !ok {
		t.Fatal("initial album is missing")
	}
	if _, ok := tt.AccessByRole(mygoUI.RoleProgress, "Loading"); ok {
		t.Fatal("spinner is visible before the server request starts")
	}

	m.loading.Set(true)
	tt.Frame()
	progress, ok := tt.AccessByRole(mygoUI.RoleProgress, "Loading")
	if !ok {
		t.Fatal("spinner is missing during the server request")
	}
	if progress.Bounds.W != 20 || progress.Bounds.H != 20 {
		t.Fatalf("spinner size = %vx%v, want 20x20", progress.Bounds.W, progress.Bounds.H)
	}
	if !tt.HasText("Loading…") {
		t.Fatal("loading text is missing beside the spinner")
	}
	if !tt.HasText("Visible Album") {
		t.Fatal("existing album disappeared behind the spinner")
	}
	after, _ := tt.Find("Visible Album")
	if after.X != before.X || after.Y != before.Y {
		t.Fatalf("content moved when spinner appeared: before=%+v after=%+v", before, after)
	}
	if tt.HasText("No albums found") {
		t.Fatal("empty message is visible while the server request is running")
	}

	m.loading.Set(false)
	tt.Frame()
	if _, ok := tt.AccessByRole(mygoUI.RoleProgress, "Loading"); ok {
		t.Fatal("spinner remained after the server request finished")
	}
	m.albums.Set(nil)
	tt.Frame()
	if !tt.HasText("No albums found") {
		t.Fatal("empty result did not appear after the server answered")
	}
}

func TestServerPageSearchLoadingRouteClassification(t *testing.T) {
	m := newTrackListTestModel(routeAlbums)
	m.extras.pageQuery.Set("rock")
	m.loading.Set(true)
	for _, test := range []struct {
		route string
		tab   int
		want  bool
	}{
		{route: routeAlbums, want: true},
		{route: routeArtists, want: true},
		{route: routeTracks, want: true},
		{route: "genre:1", want: true},
		{route: routeFavorites, tab: 0, want: true},
		{route: routeFavorites, tab: 1, want: false},
		{route: routeFavorites, tab: 2, want: false},
		{route: "album:1", want: false},
		{route: "artist:1", want: false},
		{route: "playlist:1", want: false},
		{route: routeGenres, want: false},
		{route: routeRadios, want: false},
		{route: routePlaylists, want: false},
		{route: routeSearch, want: false},
		{route: routeNowPlaying, want: false},
	} {
		m.route.Set(test.route)
		m.detailTab.Set(test.tab)
		if got := m.serverPageSearchLoading(); got != test.want {
			t.Errorf("route %q tab %d: serverPageSearchLoading=%v, want %v", test.route, test.tab, got, test.want)
		}
	}

	m.route.Set(routeAlbums)
	m.extras.pageQuery.Set("")
	if m.serverPageSearchLoading() {
		t.Error("empty query activated the search spinner")
	}
	m.extras.pageQuery.Set("rock")
	m.loading.Set(false)
	if m.serverPageSearchLoading() {
		t.Error("inactive request activated the search spinner")
	}
}

func TestGlobalStatusDoesNotDuplicateServerSearchSpinner(t *testing.T) {
	m := newTrackListTestModel(routeAlbums)
	m.extras.pageQuery.Set("rock")
	m.loading.Set(true)
	if m.globalStatusNeeded() {
		t.Fatal("bottom loading status duplicates the centered search spinner")
	}
	if _, right := m.globalStatusText(); right != "" {
		t.Fatalf("bottom loading text = %q, want empty while spinner is visible", right)
	}

	m.status.Set("Working")
	if !m.globalStatusNeeded() {
		t.Fatal("independent status message was hidden by the search spinner")
	}
	if left, right := m.globalStatusText(); left != "Working" || right != "" {
		t.Fatalf("status with spinner = %q/%q, want Working/empty", left, right)
	}

	m.status.Set("")
	m.extras.pageQuery.Set("")
	if !m.globalStatusNeeded() {
		t.Fatal("ordinary loading status disappeared")
	}
	if _, right := m.globalStatusText(); right != "Loading…" {
		t.Fatalf("ordinary loading text = %q, want Loading…", right)
	}

	m.route.Set("artist:1")
	m.extras.pageQuery.Set("rock")
	if m.serverPageSearchLoading() {
		t.Fatal("local detail filter activated the server spinner")
	}
	if _, right := m.globalStatusText(); right != "Loading…" {
		t.Fatalf("local-route loading text = %q, want Loading…", right)
	}
}

func TestFavoritesSearchSpinnerIsNotDuplicated(t *testing.T) {
	for _, withItems := range []bool{false, true} {
		t.Run(map[bool]string{false: "empty", true: "with-items"}[withItems], func(t *testing.T) {
			m := newTrackListTestModel(routeFavorites)
			m.detailTab.Set(0)
			if withItems {
				m.albums.Set([]*mediaprovider.Album{{ID: "album", Name: "Visible Album"}})
			}
			m.extras.pageQuery.Set("rock")
			m.loading.Set(true)
			tt := mygoUI.NewTester(func() { m.routeContent(routeFavorites) }, 700, 500)
			defer tt.Close()
			spinners := 0
			for _, access := range tt.AccessAll() {
				if access.Role == mygoUI.RoleProgress {
					spinners++
				}
			}
			if spinners != 1 {
				t.Fatalf("spinner count = %d, want exactly one", spinners)
			}
		})
	}
}
