package ui

import (
	"testing"
	"time"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func waitForRouteCount(t *testing.T, tt *mygoUI.Tester, m *Model, want int, count func() int) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for (count() != want || m.loading.Peek()) && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
		tt.Frame()
	}
	if count() != want {
		t.Fatalf("item count = %d, want %d", count(), want)
	}
}

func primeFavoritesRoute(m *Model, tab int) {
	state := m.pageState(routeFavorites)
	state.loaded = true
	state.tab = tab
	m.detailTab.Set(tab)
	m.route.Set(routeFavorites)
}

func TestFavoritesAlbumsUseFilteredDemandIterator(t *testing.T) {
	m := newPageStateTestModel()
	provider := &routeMockProvider{albums: []*mediaprovider.Album{{ID: "a0"}, {ID: "a1"}}}
	m.App.ServerManager = &backend.ServerManager{Server: provider}
	primeFavoritesRoute(m, 0)
	m.extras.filterGenres.Set([]string{"Rock"})
	m.extras.filterMinYear.Set("2000")
	m.extras.filterFavorites.Set("unfavorite")

	tt := mygoUI.NewTester(func() {
		m.ctx = mygoUI.Current()
		m.loadRoute(routeFavorites)
	}, 500, 400)
	waitForRouteCount(t, tt, m, 2, func() int { return len(m.albums.Peek()) })

	options, ok := provider.lastFilter.Load().(mediaprovider.AlbumFilterOptions)
	if !ok {
		t.Fatal("album filter was not captured")
	}
	if !options.ExcludeUnfavorited || options.ExcludeFavorited {
		t.Fatalf("favorites filter = %+v, want only ExcludeUnfavorited", options)
	}
	if len(options.Genres) != 1 || options.Genres[0] != "Rock" || options.MinYear != 2000 {
		t.Fatalf("album filters were not applied: %+v", options)
	}
	if provider.iterateCalls.Load() != 1 || provider.searchCalls.Load() != 0 || provider.favoritesCalls.Load() != 0 {
		t.Fatalf("unexpected load calls: iterate=%d search=%d favorites=%d", provider.iterateCalls.Load(), provider.searchCalls.Load(), provider.favoritesCalls.Load())
	}
}

func TestFavoritesAlbumSearchUsesFilteredSearchIterator(t *testing.T) {
	m := newPageStateTestModel()
	provider := &routeMockProvider{
		albums:        []*mediaprovider.Album{{ID: "ordinary"}},
		searchResults: []*mediaprovider.Album{{ID: "search-result"}},
	}
	m.App.ServerManager = &backend.ServerManager{Server: provider}
	primeFavoritesRoute(m, 0)
	m.extras.pageQuery.Set("rock")

	tt := mygoUI.NewTester(func() {
		m.ctx = mygoUI.Current()
		m.loadRoute(routeFavorites)
	}, 500, 400)
	waitForRouteCount(t, tt, m, 1, func() int { return len(m.albums.Peek()) })

	if got := m.albums.Peek()[0].ID; got != "search-result" {
		t.Fatalf("search result = %q", got)
	}
	if provider.searchCalls.Load() != 1 || provider.iterateCalls.Load() != 0 || provider.favoritesCalls.Load() != 0 {
		t.Fatalf("unexpected search calls: iterate=%d search=%d favorites=%d", provider.iterateCalls.Load(), provider.searchCalls.Load(), provider.favoritesCalls.Load())
	}
	options := provider.lastFilter.Load().(mediaprovider.AlbumFilterOptions)
	if !options.ExcludeUnfavorited {
		t.Fatal("favorite album search did not retain ExcludeUnfavorited")
	}
}

func TestFavoritesArtistsAndSongsLoadOnDemand(t *testing.T) {
	for _, test := range []struct {
		name string
		tab  int
	}{
		{name: "artists", tab: 1},
		{name: "songs", tab: 2},
	} {
		t.Run(test.name, func(t *testing.T) {
			m := newPageStateTestModel()
			provider := &routeMockProvider{favorites: mediaprovider.Favorites{
				Albums:  []*mediaprovider.Album{{ID: "album"}},
				Artists: []*mediaprovider.Artist{{ID: "artist"}},
				Tracks:  []*mediaprovider.Track{{ID: "track"}},
			}}
			m.App.ServerManager = &backend.ServerManager{Server: provider}
			primeFavoritesRoute(m, test.tab)

			tt := mygoUI.NewTester(func() {
				m.ctx = mygoUI.Current()
				m.loadRoute(routeFavorites)
			}, 500, 400)
			if test.tab == 1 {
				waitForRouteCount(t, tt, m, 1, func() int { return len(m.artists.Peek()) })
				if len(m.tracks.Peek()) != 0 {
					t.Fatal("songs were loaded eagerly with artists")
				}
			} else {
				waitForRouteCount(t, tt, m, 1, func() int { return len(m.tracks.Peek()) })
				if len(m.artists.Peek()) != 0 {
					t.Fatal("artists were loaded eagerly with songs")
				}
			}
			if len(m.albums.Peek()) != 0 {
				t.Fatal("albums were loaded eagerly for a non-album tab")
			}
			if provider.favoritesCalls.Load() != 1 || provider.iterateCalls.Load() != 0 {
				t.Fatalf("unexpected load calls: favorites=%d iterate=%d", provider.favoritesCalls.Load(), provider.iterateCalls.Load())
			}
		})
	}
}

func TestFavoritesArtistsFilterIsLocal(t *testing.T) {
	m := newPageStateTestModel()
	m.route.Set(routeFavorites)
	m.detailTab.Set(0)
	if m.isLocalFilterRoute(routeFavorites) {
		t.Fatal("favorite albums must retain server search")
	}
	m.detailTab.Set(2)
	if m.isLocalFilterRoute(routeFavorites) {
		t.Fatal("favorite tracks unexpectedly became a local filter route")
	}
	m.detailTab.Set(1)
	m.artists.Set([]*mediaprovider.Artist{{ID: "alpha", Name: "Alpha"}, {ID: "beta", Name: "Beta"}})
	m.extras.pageQuery.Set("Alpha")
	calls := 0
	m.loadRouteFunc = func(string) { calls++ }
	m.pageSearchChanged(routeFavorites)
	if m.extras.pageSearchTimer != nil {
		m.extras.pageSearchTimer.Stop()
		t.Fatal("local artist filter started a reload timer")
	}
	if calls != 0 {
		t.Fatalf("local artist filter reloaded %d times", calls)
	}
	filtered := m.filteredArtists()()
	if len(filtered) != 1 || filtered[0].Name != "Alpha" {
		t.Fatalf("filtered artists = %+v, want only Alpha", filtered)
	}

	tt := mygoUI.NewTester(func() { m.browsingControls(routeFavorites) }, 900, 250)
	if !tt.HasText("Search page") {
		t.Fatal("artist tab search field is missing")
	}
	tt.Focus("Search page")
	tt.Key(0, mygoUI.KeyEnter)
	tt.Frame()
	if calls != 0 {
		t.Fatalf("artist filter submit reloaded %d times", calls)
	}
}

func TestFavoritesTabMapping(t *testing.T) {
	for input, want := range map[string]int{"Albums": 0, "Artists": 1, "Songs": 2, "Tracks": 2, "invalid": 0} {
		if got := favoritesInitialTab(input); got != want {
			t.Errorf("favoritesInitialTab(%q) = %d, want %d", input, got, want)
		}
	}
	for tab, want := range map[int]string{0: "Albums", 1: "Artists", 2: "Songs"} {
		if got := favoritesInitialView(tab); got != want {
			t.Errorf("favoritesInitialView(%d) = %q, want %q", tab, got, want)
		}
	}
}

func TestFavoritesSelectAllOnlySongs(t *testing.T) {
	m := newPageStateTestModel()
	m.route.Set(routeFavorites)
	m.tracks.Set([]*mediaprovider.Track{{ID: "one"}, {ID: "two"}})
	m.detailTab.Set(0)
	m.selectAllCurrent()
	if got := m.extras.trackSelection.Len(); got != 0 {
		t.Fatalf("album tab selected %d tracks", got)
	}
	m.detailTab.Set(1)
	m.selectAllCurrent()
	if got := m.extras.trackSelection.Len(); got != 0 {
		t.Fatalf("artist tab selected %d tracks", got)
	}
	m.detailTab.Set(2)
	m.selectAllCurrent()
	if got := m.extras.trackSelection.Len(); got != 2 {
		t.Fatalf("songs tab selected %d tracks, want 2", got)
	}
}

func TestFavoritesArtistGridRendersCards(t *testing.T) {
	m := newPageStateTestModel()
	m.route.Set(routeFavorites)
	m.detailTab.Set(1)
	m.selectedArtist = mygoUI.NewSignal("")
	m.covers = make(map[string]*coverImage)
	m.coverVersion = mygoUI.NewSignal(0)
	m.extras.settingsRoundedCorners = mygoUI.NewSignal(false)
	m.themes = newThemeManager(m.App)
	m.themes.rebuild()
	m.artists.Set([]*mediaprovider.Artist{{ID: "artist", Name: "Artist", AlbumCount: 1}})

	tt := mygoUI.NewTester(m.artistGrid, 500, 400)
	if !tt.HasText("Artist") || !tt.HasText("1 album") {
		t.Fatal("artist grid did not render the card and singular album count")
	}
	if _, ok := tt.Find("Play"); !ok {
		t.Fatal("artist grid cover has no play control")
	}
}

func TestFavoritesHeaderControlsFollowTab(t *testing.T) {
	m := newPageStateTestModel()
	m.route.Set(routeFavorites)
	m.detailTab.Set(0)
	tt := mygoUI.NewTester(func() { m.browsingControls(routeFavorites) }, 900, 250)
	_, albumFilterOK := tt.Find("Filter albums")
	if !albumFilterOK || tt.HasText("Shuffle") {
		t.Fatal("album tab does not have the expected album controls")
	}
	if _, ok := tt.Find("Search page"); !ok {
		t.Fatal("album tab search field is missing")
	}

	m.detailTab.Set(1)
	tt.Frame()
	_, albumFilterOK = tt.Find("Filter albums")
	if albumFilterOK || tt.HasText("Shuffle") {
		t.Fatal("artist tab retains album or shuffle controls")
	}
	if _, ok := tt.Find("Search page"); !ok {
		t.Fatal("artist tab search field is missing")
	}

	m.detailTab.Set(2)
	tt.Frame()
	_, albumFilterOK = tt.Find("Filter albums")
	if !tt.HasText("Shuffle") || albumFilterOK {
		t.Fatal("songs tab does not have the expected track controls")
	}
	if _, ok := tt.Find("Search page"); ok {
		t.Fatal("songs tab unexpectedly shows a search field")
	}
}
