package ui

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

type filterBlockingProvider struct {
	mediaprovider.MediaProvider
	albumStarted chan struct{}
	genreStarted chan struct{}
	release      chan struct{}
	albumOnce    sync.Once
	genreOnce    sync.Once
	albumCalls   atomic.Int32
	genreCalls   atomic.Int32
}

func newFilterBlockingProvider() *filterBlockingProvider {
	return &filterBlockingProvider{
		albumStarted: make(chan struct{}),
		genreStarted: make(chan struct{}),
		release:      make(chan struct{}),
	}
}

func (p *filterBlockingProvider) AlbumSortOrders() []string {
	return []string{mediaprovider.AlbumSortRecentlyAdded, mediaprovider.AlbumSortRandom}
}

func (p *filterBlockingProvider) IterateAlbums(_ string, _ mediaprovider.AlbumFilter) mediaprovider.AlbumIterator {
	p.albumCalls.Add(1)
	return &filterBlockingAlbumIterator{provider: p}
}

func (p *filterBlockingProvider) GetAlbum(id string) (*mediaprovider.AlbumWithTracks, error) {
	return &mediaprovider.AlbumWithTracks{
		Album:  mediaprovider.Album{ID: id, Name: "Filtered Album"},
		Tracks: []*mediaprovider.Track{{ID: id + "-track", Title: "Track"}},
	}, nil
}

func (p *filterBlockingProvider) GetStreamURL(id string, _ *mediaprovider.TranscodeSettings, _ bool) (string, error) {
	return "test://" + id, nil
}

func (p *filterBlockingProvider) GetGenres() ([]*mediaprovider.Genre, error) {
	p.genreCalls.Add(1)
	p.genreOnce.Do(func() { close(p.genreStarted) })
	<-p.release
	return []*mediaprovider.Genre{{Name: "Rock"}}, nil
}

type filterBlockingAlbumIterator struct {
	provider *filterBlockingProvider
	served   bool
}

func (i *filterBlockingAlbumIterator) Next() *mediaprovider.Album {
	if i.served {
		return nil
	}
	i.served = true
	i.provider.albumOnce.Do(func() { close(i.provider.albumStarted) })
	<-i.provider.release
	return &mediaprovider.Album{ID: "album", Name: "Filtered Album"}
}

func spinnerCount(tt *mygoUI.Tester) int {
	count := 0
	for _, access := range tt.AccessAll() {
		if access.Role == mygoUI.RoleProgress {
			count++
		}
	}
	return count
}

func waitForSignal(t *testing.T, signal chan struct{}, description string) {
	t.Helper()
	select {
	case <-signal:
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for %s", description)
	}
}

func TestAlbumFilterActionsShowExactlyOneSpinner(t *testing.T) {
	for _, action := range []string{"Apply", "Reset"} {
		t.Run(action, func(t *testing.T) {
			provider := newFilterBlockingProvider()
			m := newTrackListTestModel(routeAlbums)
			m.App.ServerManager = &backend.ServerManager{Server: provider}
			m.extras.filterOpen = mygoUI.NewSignal(true)
			m.extras.filterLoading = mygoUI.NewSignal(false)
			m.extras.genresLoading = mygoUI.NewSignal(false)
			m.genres.Set([]*mediaprovider.Genre{{Name: "Rock"}})
			if action == "Reset" {
				m.extras.filterGenres.Set([]string{"Rock"})
			}
			tt := mygoUI.NewTester(func() {
				m.ctx = mygoUI.Current()
				m.filterDialog()
				m.albumCollection(m.albums)
			}, 700, 650)
			defer tt.Close()
			if got := spinnerCount(tt); got != 0 {
				t.Fatalf("spinner visible before filter action: %d", got)
			}

			if action == "Apply" {
				if err := tt.Click("Rock"); err != nil {
					t.Fatal(err)
				}
			}
			if err := tt.Click(action); err != nil {
				t.Fatalf("click %s: %v", action, err)
			}
			waitForSignal(t, provider.albumStarted, "album request")
			tt.Frame()
			if got := spinnerCount(tt); got != 1 {
				t.Fatalf("spinner count during %s = %d, want exactly one", action, got)
			}
			if action == "Apply" {
				if _, ok := tt.Find("collection-loading"); !ok {
					t.Fatal("Apply did not show the spinner in the page content")
				}
				if _, ok := tt.Find("filter-loading"); ok {
					t.Fatal("Apply left the dialog spinner visible after closing")
				}
			} else {
				if _, ok := tt.Find("filter-loading"); !ok {
					t.Fatal("Reset did not show the spinner inside the open dialog")
				}
				if _, ok := tt.Find("collection-loading"); ok {
					t.Fatal("Reset also showed a hidden spinner behind the dialog")
				}
			}

			close(provider.release)
			waitForRouteCount(t, tt, m, 1, func() int { return len(m.albums.Peek()) })
			tt.Frame()
			if got := spinnerCount(tt); got != 0 {
				t.Fatalf("spinner remained after %s completed: %d", action, got)
			}
		})
	}
}

func TestEnsureGenresShowsSpinnerAndCoalescesRequests(t *testing.T) {
	provider := newFilterBlockingProvider()
	m := newTrackListTestModel(routeAlbums)
	m.App.ServerManager = &backend.ServerManager{Server: provider}
	m.extras.filterOpen = mygoUI.NewSignal(false)
	m.extras.filterLoading = mygoUI.NewSignal(false)
	m.extras.genresLoading = mygoUI.NewSignal(false)
	tt := mygoUI.NewTester(func() {
		m.ctx = mygoUI.Current()
		m.albumFilterButton()
		m.filterDialog()
		m.albumCollection(m.albums)
	}, 700, 650)
	defer tt.Close()

	if err := tt.Click("Filter albums"); err != nil {
		t.Fatal(err)
	}
	waitForSignal(t, provider.genreStarted, "genre request")
	m.ensureGenres()
	tt.Frame()
	if got := provider.genreCalls.Load(); got != 1 {
		t.Fatalf("genre requests = %d, want one coalesced request", got)
	}
	if got := spinnerCount(tt); got != 1 {
		t.Fatalf("spinner count while loading genres = %d, want exactly one", got)
	}
	if _, ok := tt.Find("filter-loading"); !ok {
		t.Fatal("genre loading spinner is not visible inside the dialog")
	}
	if _, ok := tt.Find("collection-loading"); ok {
		t.Fatal("genre loading also shows a spinner behind the dialog")
	}

	close(provider.release)
	deadline := time.Now().Add(2 * time.Second)
	for len(m.genres.Peek()) == 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
		tt.Frame()
	}
	tt.Frame()
	if len(m.genres.Peek()) != 1 {
		t.Fatal("genres did not arrive")
	}
	if m.extras.genresLoading.Peek() {
		t.Fatal("genre loading flag remained set")
	}
	if got := spinnerCount(tt); got != 0 {
		t.Fatalf("spinner remained after genres arrived: %d", got)
	}
}
