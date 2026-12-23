package ui

import (
	"slices"
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func newInitialAlbumReloadModel(route string) (*Model, *routeMockProvider) {
	m := newPageStateTestModel()
	provider := &routeMockProvider{albums: []*mediaprovider.Album{{ID: "album"}}}
	m.App.ServerManager = &backend.ServerManager{Server: provider}
	m.route.Set(route)
	m.detailTab.Set(0)
	m.loading.Set(true)
	m.extras.filterOpen = mygoUI.NewSignal(true)
	m.genres.Set([]*mediaprovider.Genre{{Name: "Rock"}, {Name: "Jazz"}})
	return m, provider
}

func albumReloadFilterOptions(t *testing.T, provider *routeMockProvider) mediaprovider.AlbumFilterOptions {
	t.Helper()
	options, ok := provider.lastFilter.Load().(mediaprovider.AlbumFilterOptions)
	if !ok {
		t.Fatal("album filter options were not captured")
	}
	return options
}

func TestAlbumFilterApplyDuringInitialLoadPreservesControls(t *testing.T) {
	for _, route := range []string{routeAlbums, routeFavorites} {
		t.Run(route, func(t *testing.T) {
			m, provider := newInitialAlbumReloadModel(route)
			m.extras.albumSort.Set(mediaprovider.AlbumSortTitleAZ)
			m.extras.viewMode.Set("list")
			m.extras.cardSize.Set(333)
			wantFavorite := "all"
			if route == routeAlbums {
				wantFavorite = "favorite"
				m.extras.filterFavorites.Set(wantFavorite)
			}
			tt := mygoUI.NewTester(func() {
				m.ctx = mygoUI.Current()
				m.filterDialog()
			}, 500, 650)
			defer tt.Close()

			if err := tt.Click("Rock"); err != nil {
				t.Fatalf("select Rock checkbox: %v", err)
			}
			m.extras.filterMinYear.Set("2000")
			m.extras.filterMaxYear.Set("2020")
			if err := tt.Click("Apply"); err != nil {
				t.Fatalf("apply album filters: %v", err)
			}
			waitForRouteCount(t, tt, m, 1, func() int { return len(m.albums.Peek()) })

			if got := m.extras.filterGenres.Peek(); !slices.Equal(got, []string{"Rock"}) {
				t.Errorf("filter genres = %v, want Rock", got)
			}
			if m.extras.filterMinYear.Peek() != "2000" || m.extras.filterMaxYear.Peek() != "2020" {
				t.Errorf("year filters were reset: min=%q max=%q", m.extras.filterMinYear.Peek(), m.extras.filterMaxYear.Peek())
			}
			if m.extras.filterFavorites.Peek() != wantFavorite {
				t.Errorf("favorite filter = %q, want %q", m.extras.filterFavorites.Peek(), wantFavorite)
			}
			if m.extras.albumSort.Peek() != mediaprovider.AlbumSortTitleAZ || m.extras.viewMode.Peek() != "list" || m.extras.cardSize.Peek() != 333 {
				t.Errorf("unrelated controls were reset: sort=%q view=%q cardSize=%v", m.extras.albumSort.Peek(), m.extras.viewMode.Peek(), m.extras.cardSize.Peek())
			}

			options := albumReloadFilterOptions(t, provider)
			if !slices.Equal(options.Genres, []string{"Rock"}) || options.MinYear != 2000 || options.MaxYear != 2020 {
				t.Errorf("provider received reset filters: %+v", options)
			}
			if !options.ExcludeUnfavorited || options.ExcludeFavorited {
				t.Errorf("provider favorite options = %+v, want only ExcludeUnfavorited", options)
			}
			if provider.iterateCalls.Load() != 1 || provider.searchCalls.Load() != 0 {
				t.Errorf("unexpected provider calls: iterate=%d search=%d", provider.iterateCalls.Load(), provider.searchCalls.Load())
			}
		})
	}
}

func TestAlbumFilterResetDuringInitialLoadPreservesOtherControls(t *testing.T) {
	for _, route := range []string{routeAlbums, routeFavorites} {
		t.Run(route, func(t *testing.T) {
			m, provider := newInitialAlbumReloadModel(route)
			m.extras.pageQuery.Set("rock")
			m.extras.albumSort.Set(mediaprovider.AlbumSortTitleAZ)
			m.extras.viewMode.Set("list")
			m.extras.cardSize.Set(333)
			m.extras.filterGenres.Set([]string{"Rock"})
			m.extras.filterMinYear.Set("1900")
			m.extras.filterMaxYear.Set("2000")
			if route == routeAlbums {
				m.extras.filterFavorites.Set("favorite")
			}
			tt := mygoUI.NewTester(func() {
				m.ctx = mygoUI.Current()
				m.filterDialog()
			}, 500, 650)
			defer tt.Close()

			if err := tt.Click("Reset"); err != nil {
				t.Fatalf("reset album filters: %v", err)
			}
			waitForRouteCount(t, tt, m, 1, func() int { return len(m.albums.Peek()) })

			if len(m.extras.filterGenres.Peek()) != 0 || m.extras.filterMinYear.Peek() != "" || m.extras.filterMaxYear.Peek() != "" || m.extras.filterFavorites.Peek() != "all" {
				t.Errorf("filters were not reset: genres=%v min=%q max=%q favorite=%q", m.extras.filterGenres.Peek(), m.extras.filterMinYear.Peek(), m.extras.filterMaxYear.Peek(), m.extras.filterFavorites.Peek())
			}
			if m.extras.pageQuery.Peek() != "rock" || m.extras.albumSort.Peek() != mediaprovider.AlbumSortTitleAZ || m.extras.viewMode.Peek() != "list" || m.extras.cardSize.Peek() != 333 {
				t.Errorf("reset changed unrelated controls: query=%q sort=%q view=%q cardSize=%v", m.extras.pageQuery.Peek(), m.extras.albumSort.Peek(), m.extras.viewMode.Peek(), m.extras.cardSize.Peek())
			}

			options := albumReloadFilterOptions(t, provider)
			if len(options.Genres) != 0 || options.MinYear != 0 || options.MaxYear != 0 {
				t.Errorf("provider did not receive reset filters: %+v", options)
			}
			if route == routeFavorites && !options.ExcludeUnfavorited {
				t.Error("favorites reload lost its fixed ExcludeUnfavorited baseline")
			}
			if route == routeAlbums && (options.ExcludeUnfavorited || options.ExcludeFavorited) {
				t.Errorf("albums reset retained a favorite filter: %+v", options)
			}
			if provider.searchCalls.Load() != 1 || provider.iterateCalls.Load() != 0 {
				t.Errorf("reset did not preserve the server query: search=%d iterate=%d", provider.searchCalls.Load(), provider.iterateCalls.Load())
			}
		})
	}
}

func TestInitialAlbumLoadStillResetsInheritedControls(t *testing.T) {
	for _, route := range []string{routeAlbums, routeFavorites} {
		t.Run(route, func(t *testing.T) {
			m, provider := newInitialAlbumReloadModel(route)
			m.extras.filterOpen.Set(false)
			m.extras.pageQuery.Set("stale")
			m.extras.filterGenres.Set([]string{"Rock"})
			m.extras.filterMinYear.Set("1900")
			m.extras.filterMaxYear.Set("2000")
			m.extras.filterFavorites.Set("favorite")
			m.extras.viewMode.Set("list")
			m.extras.cardSize.Set(333)
			wantCardSize := m.App.Config.GridView.CardSize
			if wantCardSize <= 0 {
				wantCardSize = 200
			}
			tt := mygoUI.NewTester(func() {
				m.ctx = mygoUI.Current()
				mygoUI.Text("test")
			}, 500, 400)
			defer tt.Close()

			m.loadRoute(route)
			waitForRouteCount(t, tt, m, 1, func() int { return len(m.albums.Peek()) })

			if m.extras.pageQuery.Peek() != "" || len(m.extras.filterGenres.Peek()) != 0 || m.extras.filterMinYear.Peek() != "" || m.extras.filterMaxYear.Peek() != "" || m.extras.filterFavorites.Peek() != "all" {
				t.Errorf("initial load inherited controls: query=%q genres=%v min=%q max=%q favorite=%q", m.extras.pageQuery.Peek(), m.extras.filterGenres.Peek(), m.extras.filterMinYear.Peek(), m.extras.filterMaxYear.Peek(), m.extras.filterFavorites.Peek())
			}
			if m.extras.viewMode.Peek() != "grid" || m.extras.cardSize.Peek() != wantCardSize {
				t.Errorf("initial load inherited view controls: view=%q cardSize=%v, want grid/%v", m.extras.viewMode.Peek(), m.extras.cardSize.Peek(), wantCardSize)
			}
			options := albumReloadFilterOptions(t, provider)
			if len(options.Genres) != 0 || options.MinYear != 0 || options.MaxYear != 0 {
				t.Errorf("initial provider request inherited filters: %+v", options)
			}
			if provider.iterateCalls.Load() != 1 || provider.searchCalls.Load() != 0 {
				t.Errorf("initial load retained the stale query: iterate=%d search=%d", provider.iterateCalls.Load(), provider.searchCalls.Load())
			}
		})
	}
}
