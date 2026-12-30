package ui

import (
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func TestAlbumFilterActionClearsDisplayedAlbumsImmediately(t *testing.T) {
	for _, action := range []string{"Apply", "Reset"} {
		t.Run(action, func(t *testing.T) {
			provider := newFilterBlockingProvider()
			m := newTrackListTestModel(routeAlbums)
			m.App.ServerManager = &backend.ServerManager{Server: provider}
			m.extras.filterOpen = mygoUI.NewSignal(true)
			m.extras.filterLoading = mygoUI.NewSignal(false)
			m.extras.genresLoading = mygoUI.NewSignal(false)
			m.genres.Set([]*mediaprovider.Genre{{Name: "Rock"}})
			m.albums.Set([]*mediaprovider.Album{{ID: "old", Name: "Old Album"}})
			m.extras.albumSelection.Replace("old")
			m.selectedAlbum = mygoUI.NewSignal("old")
			state := m.pageState(routeAlbums)
			state.scroll.ScrollTo(0, 200)
			if action == "Reset" {
				m.extras.filterGenres.Set([]string{"Rock"})
			}
			tt := mygoUI.NewTester(func() {
				m.ctx = mygoUI.Current()
				m.filterDialog()
				m.albumCollection(m.albums)
			}, 700, 650)
			defer tt.Close()
			if !tt.HasText("Old Album") {
				t.Fatal("old album is not visible before the filter action")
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

			if got := len(m.albums.Peek()); got != 0 {
				t.Fatalf("albums were not cleared when %s started: %d", action, got)
			}
			if tt.HasText("Old Album") {
				t.Fatal("old album remained visible while the filtered request was running")
			}
			if tt.HasText("No albums found") {
				t.Fatal("empty message appeared instead of the loading spinner")
			}
			if got := spinnerCount(tt); got != 1 {
				t.Fatalf("spinner count after clearing = %d, want one", got)
			}
			if got := m.extras.albumSelection.Len(); got != 0 {
				t.Fatalf("album selection was not cleared: %d", got)
			}
			if got := m.selectedAlbum.Peek(); got != "" {
				t.Fatalf("selected album = %q, want empty", got)
			}
			if x, y := state.scroll.X(), state.scroll.Y(); x != 0 || y != 0 {
				t.Fatalf("scroll position = %v/%v, want 0/0", x, y)
			}

			close(provider.release)
			waitForRouteCount(t, tt, m, 1, func() int { return len(m.albums.Peek()) })
			tt.Frame()
			if !tt.HasText("Filtered Album") || tt.HasText("Old Album") {
				t.Fatal("filtered result did not replace the cleared list correctly")
			}
		})
	}
}
