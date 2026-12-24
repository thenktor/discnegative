package ui

import (
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func TestServerBackedPagesDoNotPrefilterLoadedItems(t *testing.T) {
	for _, test := range []struct {
		name     string
		route    string
		tab      int
		empty    string
		visible  string
		render   func(*Model)
		setItems func(*Model, bool)
		count    func(*Model) int
	}{
		{
			name: "albums", route: routeAlbums, empty: "No albums found", visible: "Visible Album",
			render: func(m *Model) { m.albumCollection(m.albums) },
			setItems: func(m *Model, empty bool) {
				if empty {
					m.albums.Set(nil)
				} else {
					m.albums.Set([]*mediaprovider.Album{{ID: "album", Name: "Visible Album"}})
				}
			},
			count: func(m *Model) int { return len(m.filteredAlbums(m.albums)()) },
		},
		{
			name: "artists", route: routeArtists, empty: "No artists found", visible: "Visible Artist",
			render: func(m *Model) { m.artistsPage() },
			setItems: func(m *Model, empty bool) {
				if empty {
					m.artists.Set(nil)
				} else {
					m.artists.Set([]*mediaprovider.Artist{{ID: "artist", Name: "Visible Artist"}})
				}
			},
			count: func(m *Model) int { return len(m.filteredArtists()()) },
		},
		{
			name: "tracks", route: routeTracks, empty: "No tracks found", visible: "Visible Track",
			render: func(m *Model) { m.tracksPage() },
			setItems: func(m *Model, empty bool) {
				if empty {
					m.tracks.Set(nil)
				} else {
					m.tracks.Set([]*mediaprovider.Track{{ID: "track", Title: "Visible Track"}})
				}
			},
			count: func(m *Model) int { return len(m.filteredTracks(m.tracks)()) },
		},
		{
			name: "favorite-albums", route: routeFavorites, tab: 0, empty: "No albums found", visible: "Visible Album",
			render: func(m *Model) { m.albumCollection(m.albums) },
			setItems: func(m *Model, empty bool) {
				if empty {
					m.albums.Set(nil)
				} else {
					m.albums.Set([]*mediaprovider.Album{{ID: "album", Name: "Visible Album"}})
				}
			},
			count: func(m *Model) int { return len(m.filteredAlbums(m.albums)()) },
		},
		{
			name: "genre-detail", route: "genre:1", empty: "No albums found", visible: "Visible Album",
			render: func(m *Model) { m.albumCollection(m.albums) },
			setItems: func(m *Model, empty bool) {
				if empty {
					m.albums.Set(nil)
				} else {
					m.albums.Set([]*mediaprovider.Album{{ID: "album", Name: "Visible Album"}})
				}
			},
			count: func(m *Model) int { return len(m.filteredAlbums(m.albums)()) },
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			m := newTrackListTestModel(test.route)
			m.detailTab.Set(test.tab)
			test.setItems(m, false)
			tt := mygoUI.NewTester(func() { test.render(m) }, 700, 400)
			defer tt.Close()
			if !tt.HasText(test.visible) {
				t.Fatal("initial content is missing")
			}

			m.extras.pageQuery.Set("no-match")
			tt.Frame()
			if got := test.count(m); got != 1 {
				t.Fatalf("server-backed page prefiltered loaded items: count=%d, want 1", got)
			}
			if !tt.HasText(test.visible) {
				t.Fatal("loaded content disappeared while the server search was pending")
			}
			if tt.HasText(test.empty) {
				t.Fatal("empty message appeared before the server answered")
			}

			test.setItems(m, true)
			tt.Frame()
			if !tt.HasText(test.empty) {
				t.Fatal("empty message did not appear after the server returned no items")
			}
		})
	}
}
