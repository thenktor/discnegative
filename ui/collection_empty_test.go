package ui

import (
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func TestCollectionEmptyStatesStayHorizontalAndClear(t *testing.T) {
	for _, test := range []struct {
		name    string
		route   string
		mode    string
		empty   string
		visible string
		render  func(*Model)
		setItem func(*Model, bool)
	}{
		{
			name: "artists", route: routeArtists, empty: "No artists found", visible: "Visible Artist",
			render: func(m *Model) { m.artistsPage() },
			setItem: func(m *Model, empty bool) {
				if empty {
					m.artists.Set(nil)
				} else {
					m.artists.Set([]*mediaprovider.Artist{{ID: "artist", Name: "Visible Artist"}})
				}
			},
		},
		{
			name: "tracks", route: routeTracks, empty: "No tracks found", visible: "Visible Track",
			render: func(m *Model) { m.tracksPage() },
			setItem: func(m *Model, empty bool) {
				if empty {
					m.tracks.Set(nil)
				} else {
					m.tracks.Set([]*mediaprovider.Track{{ID: "track", Title: "Visible Track"}})
				}
			},
		},
		{
			name: "playlists-grid", route: routePlaylists, mode: "grid", empty: "No playlists found", visible: "Visible Playlist",
			render: func(m *Model) { m.playlistCollection() },
			setItem: func(m *Model, empty bool) {
				if empty {
					m.playlists.Set(nil)
				} else {
					m.playlists.Set([]*mediaprovider.Playlist{{ID: "playlist", Name: "Visible Playlist"}})
				}
			},
		},
		{
			name: "playlists-list", route: routePlaylists, mode: "list", empty: "No playlists found", visible: "Visible Playlist",
			render: func(m *Model) { m.playlistCollection() },
			setItem: func(m *Model, empty bool) {
				if empty {
					m.playlists.Set(nil)
				} else {
					m.playlists.Set([]*mediaprovider.Playlist{{ID: "playlist", Name: "Visible Playlist"}})
				}
			},
		},
		{
			name: "genres", route: routeGenres, empty: "No genres found", visible: "Visible Genre",
			render: func(m *Model) { m.genreList() },
			setItem: func(m *Model, empty bool) {
				if empty {
					m.genres.Set(nil)
				} else {
					m.genres.Set([]*mediaprovider.Genre{{Name: "Visible Genre"}})
				}
			},
		},
		{
			name: "radio", route: routeRadios, empty: "No radio stations available", visible: "Visible Radio",
			render: func(m *Model) { m.radioList() },
			setItem: func(m *Model, empty bool) {
				if empty {
					m.radios.Set(nil)
				} else {
					m.radios.Set([]*mediaprovider.RadioStation{{ID: "radio", StationName: "Visible Radio"}})
				}
			},
		},
		{
			name: "search", route: routeSearch, empty: "No results found", visible: "Visible Result",
			render: func(m *Model) { m.searchResultList() },
			setItem: func(m *Model, empty bool) {
				if empty {
					m.results.Set(nil)
				} else {
					m.results.Set([]*mediaprovider.SearchResult{{Type: mediaprovider.ContentTypeAlbum, ID: "result", Name: "Visible Result"}})
				}
			},
		},
		{
			name: "artist-discography", route: "artist:1", empty: "No albums found", visible: "Visible Album",
			render: func(m *Model) { m.artistAlbumsView() },
			setItem: func(m *Model, empty bool) {
				if empty {
					m.albums.Set(nil)
				} else {
					m.albums.Set([]*mediaprovider.Album{{ID: "album", Name: "Visible Album"}})
				}
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			m := newTrackListTestModel(test.route)
			if test.mode != "" {
				m.extras.viewMode.Set(test.mode)
			}
			tt := mygoUI.NewTester(func() { test.render(m) }, 700, 400)
			defer tt.Close()

			requireHorizontalEmptyMessage := func() {
				t.Helper()
				empty, ok := tt.Find(test.empty)
				if !ok {
					t.Fatal("empty message is missing")
				}
				if empty.W < 100 || empty.H > 60 {
					t.Fatalf("empty message is wrapped vertically: %+v", empty)
				}
			}
			requireHorizontalEmptyMessage()

			test.setItem(m, false)
			tt.Frame()
			if tt.HasText(test.empty) {
				t.Fatal("empty message remained visible after content arrived")
			}
			if !tt.HasText(test.visible) {
				t.Fatal("content is not visible after loading")
			}

			m.loading.Set(true)
			tt.Frame()
			if !tt.HasText(test.visible) {
				t.Fatal("existing content disappeared during append loading")
			}
			if tt.HasText(test.empty) {
				t.Fatal("empty message appeared during append loading")
			}

			test.setItem(m, true)
			tt.Frame()
			if tt.HasText(test.empty) {
				t.Fatal("empty message is visible while loading")
			}
			m.loading.Set(false)
			tt.Frame()
			requireHorizontalEmptyMessage()
		})
	}
}

func TestArtistGroupedDiscographyEmptyStateClearsWithFilter(t *testing.T) {
	m := newTrackListTestModel("artist:1")
	m.albums.Set([]*mediaprovider.Album{{ID: "ep", Name: "Visible EP", ReleaseTypes: mediaprovider.ReleaseTypeEP}})
	m.extras.pageQuery.Set("no-match")
	tt := mygoUI.NewTester(func() { m.artistAlbumsView() }, 700, 400)
	defer tt.Close()

	empty, ok := tt.Find("No albums found")
	if !ok || empty.W < 100 || empty.H > 60 {
		t.Fatalf("grouped discography empty message is missing or vertical: %+v, %v", empty, ok)
	}
	m.extras.pageQuery.Set("")
	tt.Frame()
	if tt.HasText("No albums found") {
		t.Fatal("grouped discography empty message remained behind the albums")
	}
	if !tt.HasText("Visible EP") {
		t.Fatal("grouped EP did not reappear after clearing the filter")
	}

	m.extras.pageQuery.Set("no-match")
	tt.Frame()
	if empty, ok := tt.Find("No albums found"); !ok || empty.W < 100 || empty.H > 60 {
		t.Fatalf("grouped discography empty message did not return horizontally: %+v, %v", empty, ok)
	}
}

func TestQueueAndRelatedEmptyStatesUseExternalOverlay(t *testing.T) {
	t.Run("queue", func(t *testing.T) {
		m := newRightPanelTestModel(t)
		m.covers = make(map[string]*coverImage)
		m.coverVersion = mygoUI.NewSignal(0)
		tt := mygoUI.NewTester(m.queueList, 500, 400)
		defer tt.Close()
		if empty, ok := tt.Find("Play queue is empty"); !ok || empty.W < 100 || empty.H > 60 {
			t.Fatalf("queue empty message is missing or vertical: %+v, %v", empty, ok)
		}

		m.queue.Set([]queueItem{{Item: &mediaprovider.Track{ID: "queued", Title: "Visible Queue"}, Index: 0}})
		tt.Frame()
		if tt.HasText("Play queue is empty") || !tt.HasText("Visible Queue") {
			t.Fatal("queue empty message did not clear when an item arrived")
		}
		m.queue.Set(nil)
		tt.Frame()
		if empty, ok := tt.Find("Play queue is empty"); !ok || empty.W < 100 || empty.H > 60 {
			t.Fatalf("queue empty message did not return horizontally: %+v, %v", empty, ok)
		}
	})

	t.Run("related", func(t *testing.T) {
		m := newRightPanelTestModel(t)
		m.covers = make(map[string]*coverImage)
		m.coverVersion = mygoUI.NewSignal(0)
		m.relatedLoad = mygoUI.NewSignal(true)
		m.extras.relatedScroll = mygoUI.NewScrollState()
		tt := mygoUI.NewTester(m.relatedList, 500, 400)
		defer tt.Close()
		if tt.HasText("No related tracks found") {
			t.Fatal("related empty message is visible while related tracks load")
		}

		m.relatedLoad.Set(false)
		tt.Frame()
		if empty, ok := tt.Find("No related tracks found"); !ok || empty.W < 100 || empty.H > 60 {
			t.Fatalf("related empty message is missing or vertical: %+v, %v", empty, ok)
		}
		m.extras.related.Set([]mediaprovider.MediaItem{&mediaprovider.Track{ID: "related", Title: "Visible Related"}})
		tt.Frame()
		if tt.HasText("No related tracks found") || !tt.HasText("Visible Related") {
			t.Fatal("related empty message did not clear when an item arrived")
		}

		m.extras.related.Set(nil)
		m.relatedLoad.Set(true)
		tt.Frame()
		if tt.HasText("No related tracks found") {
			t.Fatal("related empty message returned during a subsequent load")
		}
	})
}
