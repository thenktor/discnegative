package ui

import (
	"fmt"
	"image"
	"strings"

	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func (m *Model) acceptLoad(route string, generation int, update func()) {
	m.post(func() {
		if generation != m.loadGeneration || m.route.Peek() != route {
			return
		}
		update()
		m.loading.Set(false)
		m.savePageState(route)
	})
}

func (m *Model) failLoad(route string, generation int, err error) {
	if err == nil {
		return
	}
	m.post(func() {
		if generation != m.loadGeneration || m.route.Peek() != route {
			return
		}
		m.errorText.Set(err.Error())
		m.loading.Set(false)
	})
}

func (m *Model) clearRouteContent() {
	m.albums.Set(nil)
	m.artists.Set(nil)
	m.tracks.Set(nil)
	m.playlists.Set(nil)
	m.genres.Set(nil)
	m.radios.Set(nil)
	m.results.Set(nil)
	m.detailTitle.Set("")
	m.detailSubtitle.Set("")
	m.detailCoverID.Set("")
	m.detailKind.Set("")
	m.extras.detailAlbum.Set(nil)
	m.extras.detailArtist.Set(nil)
	m.extras.detailPlaylist.Set(nil)
	m.extras.detailArtistInfo.Set(nil)
	m.extras.detailArtistImage.Set(nil)
	m.extras.detailFavorite.Set(false)
	m.extras.topTracks.Set(nil)
}

func (m *Model) serverPageSearchLoading() bool {
	if m.route == nil || m.route.Get() == routeNowPlaying || m.extras == nil {
		return false
	}
	if m.extras.genresLoading != nil && m.extras.genresLoading.Get() {
		return true
	}
	if m.loading == nil || !m.loading.Get() {
		return false
	}
	if m.extras.filterLoading != nil && m.extras.filterLoading.Get() {
		return true
	}
	if m.extras.pageQuery == nil {
		return false
	}
	return strings.TrimSpace(m.extras.pageQuery.Get()) != "" && !m.shouldFilterPageQueryLocally(m.route.Get())
}

func (m *Model) collectionSearchLoading() bool {
	return m.serverPageSearchLoading() && (m.extras.filterOpen == nil || !m.extras.filterOpen.Get())
}

func (m *Model) collectionState(hasItems func() bool, emptyText string, content func()) {
	m.collectionOverlay(hasItems, func() bool { return !m.loading.Get() }, emptyText, content)
}

func (m *Model) collectionOverlay(hasItems func() bool, emptyVisible func() bool, emptyText string, content func()) {
	memo := mygoUI.NewMemo(hasItems)
	mygoUI.Box().Style(fillStyle, s.MinHeight(0), s.Position(s.Relative)).Children(func() {
		content()
		mygoUI.Show(func() bool { return emptyVisible() && !memo.Get() }, func() {
			m.collectionEmptyState(emptyText)
		})
		mygoUI.Show(m.collectionSearchLoading, func() {
			m.collectionLoadingState()
		})
	})
}

func (m *Model) collectionLoadingState() {
	mygoUI.Box().Style(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Left(0), s.Align(s.Center), s.Justify(s.Center)).
		Label("collection-loading").IgnoreInput(true).Children(func() {
		mygoUI.Row().Style(s.Gap(8), s.Padding(12), s.Radius(8), s.Background(s.Palette.Surface), s.Align(s.Center), s.Justify(s.Center)).
			Label("collection-loading-content").Children(func() {
			mygoUI.Spinner().Label(m.L("Loading")).Style(s.Width(20), s.Height(20))
			mygoUI.Text(m.L("Loading")+"…").Style(s.FontSize(fyneSubHeadingSize), s.TextColor(s.Palette.TextMuted), s.NoWrap(true)).Label("collection-loading-message")
		})
	})
}

func (m *Model) collectionEmptyState(text string) {
	mygoUI.Box().Style(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Left(0), s.Align(s.Center), s.Justify(s.Center)).
		Label("collection-empty").IgnoreInput(true).Children(func() {
		mygoUI.Text(text).Style(s.Padding(20), mutedStyle, s.NoWrap(true)).Label("collection-empty-message")
	})
}

// loadRoute starts a backend request without blocking MyGo's main thread.
// A generation and the route are checked when the result arrives so a slow
// response cannot replace a page the user has already navigated away from.
func (m *Model) loadRoute(route string) {
	if m.loadRouteFunc != nil {
		m.loadRouteFunc(route)
		return
	}
	m.loadRouteWithOptions(route, streamOptions{})
}

func (m *Model) reloadRoute(route string) {
	if m.loadRouteFunc != nil {
		m.loadRouteFunc(route)
		return
	}
	m.loadRouteWithOptions(route, streamOptions{preserveControls: true})
}

func (m *Model) reloadFilter(route string) {
	if m.loadRouteFunc != nil {
		m.clearAlbumFilterContent(m.pageState(route))
		m.loadRouteFunc(route)
		return
	}
	m.loadRouteWithOptions(route, streamOptions{preserveControls: true, filterAction: true})
}

func (m *Model) clearAlbumFilterContent(state *pageState) {
	m.albums.Set(nil)
	if m.extras.albumSelection != nil {
		m.extras.albumSelection.Clear()
	}
	if m.selectedAlbum != nil {
		m.selectedAlbum.Set("")
	}
	if state != nil && state.scroll != nil {
		state.scroll.ScrollTo(0, 0)
	}
}

func (m *Model) loadRouteWithOptions(route string, opts streamOptions) {
	state := m.pageState(route)
	if !opts.appendFirst && !opts.preserveControls && !state.loaded {
		m.configureNewRoute(route)
	}
	m.cancelStream()
	m.extras.hasMore.Set(opts.appendFirst)
	m.loadGeneration++
	generation := m.loadGeneration
	if opts.filterAction {
		m.clearAlbumFilterContent(state)
	}
	if m.extras.filterLoading != nil {
		m.extras.filterLoading.Set(opts.filterAction)
	}
	m.loading.Set(true)
	m.errorText.Set("")
	if !opts.appendFirst {
		m.detailTitle.Set("")
		m.detailSubtitle.Set("")
		m.detailCoverID.Set("")
		m.detailKind.Set("")
		m.extras.detailAlbum.Set(nil)
		m.extras.detailArtist.Set(nil)
		m.extras.detailPlaylist.Set(nil)
		m.extras.detailArtistInfo.Set(nil)
		m.extras.detailArtistImage.Set(nil)
		m.extras.detailFavorite.Set(false)
	}

	if route == routeWelcome || route == routeSettings || route == routeNowPlaying {
		m.loading.Set(false)
		return
	}
	server := m.App.ServerManager.GetServer()
	if server == nil {
		m.loading.Set(false)
		m.connected.Set(false)
		if route != routeWelcome {
			m.loginOpen.Set(true)
		}
		return
	}

	kind, id, _ := strings.Cut(route, ":")
	searchQuery := m.query.Peek()
	pageQuery := m.extras.pageQuery.Peek()
	favoritesTab := m.detailTab.Peek()
	filterOptions := m.albumFilterOptions()
	albumSortOrder := m.extras.albumSort.Peek()
	if albumSortOrder == "" {
		albumSortOrder = mediaprovider.AlbumSortRecentlyAdded
	}
	artistSortOrder := m.extras.artistSort.Peek()
	if artistSortOrder == "" {
		artistSortOrder = mediaprovider.ArtistSortNameAZ
	}
	go func() {
		switch kind {
		case routeAlbums:
			filter := mediaprovider.NewAlbumFilter(filterOptions)
			var iterator mediaprovider.AlbumIterator
			if pageQuery != "" {
				iterator = server.SearchAlbums(pageQuery, filter)
			} else {
				iterator = server.IterateAlbums(albumSortOrder, filter)
			}
			m.streamItemsWithOptions(route, generation, iterator, opts, func(items []*mediaprovider.Album, appendItems bool) {
				if appendItems {
					m.albums.Set(append(m.albums.Peek(), items...))
				} else {
					m.albums.Set(items)
				}
			})

		case routeArtists:
			filter := mediaprovider.NewArtistFilter(mediaprovider.ArtistFilterOptions{SearchQuery: pageQuery})
			var iterator mediaprovider.ArtistIterator
			if pageQuery != "" {
				iterator = server.SearchArtists(pageQuery, filter)
			} else {
				iterator = server.IterateArtists(artistSortOrder, filter)
			}
			m.streamItemsWithOptions(route, generation, iterator, opts, func(items []*mediaprovider.Artist, appendItems bool) {
				if appendItems {
					m.artists.Set(append(m.artists.Peek(), items...))
				} else {
					m.artists.Set(items)
				}
			})

		case routeTracks:
			m.streamItemsWithOptions(route, generation, server.IterateTracks(pageQuery), opts, func(items []*mediaprovider.Track, appendItems bool) {
				if appendItems {
					m.tracks.Set(append(m.tracks.Peek(), items...))
				} else {
					m.tracks.Set(items)
				}
			})

		case routePlaylists:
			playlists, err := server.GetPlaylists()
			if err != nil {
				m.failLoad(route, generation, err)
				return
			}
			m.acceptLoad(route, generation, func() { m.playlists.Set(playlists) })

		case routeFavorites:
			switch favoritesTab {
			case 0:
				filterOptions.ExcludeUnfavorited = true
				filter := mediaprovider.NewAlbumFilter(filterOptions)
				var iterator mediaprovider.AlbumIterator
				if pageQuery != "" {
					iterator = server.SearchAlbums(pageQuery, filter)
				} else {
					iterator = server.IterateAlbums(albumSortOrder, filter)
				}
				m.streamItemsWithOptions(route, generation, iterator, opts, func(items []*mediaprovider.Album, appendItems bool) {
					if appendItems {
						m.albums.Set(append(m.albums.Peek(), items...))
					} else {
						m.albums.Set(items)
					}
				})
			case 1:
				favorites, err := server.GetFavorites()
				if err != nil {
					m.failLoad(route, generation, err)
					return
				}
				m.acceptLoad(route, generation, func() { m.artists.Set(favorites.Artists) })
			default:
				favorites, err := server.GetFavorites()
				if err != nil {
					m.failLoad(route, generation, err)
					return
				}
				m.acceptLoad(route, generation, func() { m.tracks.Set(favorites.Tracks) })
			}

		case routeGenres:
			genres, err := server.GetGenres()
			if err != nil {
				m.failLoad(route, generation, err)
				return
			}
			m.acceptLoad(route, generation, func() { m.genres.Set(genres) })

		case routeRadios:
			provider, ok := server.(mediaprovider.RadioProvider)
			if !ok {
				m.failLoad(route, generation, fmt.Errorf("%s", m.L("No radio stations available")))
				return
			}
			stations, err := provider.GetRadioStations()
			if err != nil {
				m.failLoad(route, generation, err)
				return
			}
			m.acceptLoad(route, generation, func() { m.radios.Set(stations) })

		case routeSearch:
			results, err := server.SearchAll(searchQuery, 100)
			if err != nil {
				m.failLoad(route, generation, err)
				return
			}
			m.acceptLoad(route, generation, func() { m.results.Set(results) })

		case "album":
			album, err := server.GetAlbum(id)
			if err != nil {
				m.failLoad(route, generation, err)
				return
			}
			m.acceptLoad(route, generation, func() {
				m.tracks.Set(album.Tracks)
				m.detailTitle.Set(album.Name)
				m.detailSubtitle.Set(strings.Join(album.ArtistNames, ", "))
				m.detailCoverID.Set(album.CoverArtID)
				m.detailKind.Set("tracks")
				m.extras.detailAlbum.Set(&album.Album)
				m.extras.detailFavorite.Set(album.Favorite)
			})

		case "artist":
			artist, err := server.GetArtist(id)
			if err != nil {
				m.failLoad(route, generation, err)
				return
			}
			tracks, err := server.GetArtistTracks(id)
			if err != nil {
				m.failLoad(route, generation, err)
				return
			}
			topTracks, _ := server.GetTopTracks(artist.Artist, 20)
			m.acceptLoad(route, generation, func() {
				m.tracks.Set(tracks)
				m.extras.topTracks.Set(topTracks)
				m.albums.Set(artist.Albums)
				m.detailTitle.Set(artist.Name)
				m.detailSubtitle.Set(m.searchCountLabel("album", len(artist.Albums)))
				m.detailCoverID.Set(artist.CoverArtID)
				m.detailKind.Set("artist")
				m.extras.detailArtist.Set(&artist.Artist)
				m.extras.detailFavorite.Set(artist.Favorite)
				go m.loadArtistInfo(route, generation, server, id)
			})

		case "playlist":
			playlist, err := server.GetPlaylist(id)
			if err != nil {
				m.failLoad(route, generation, err)
				return
			}
			m.acceptLoad(route, generation, func() {
				m.tracks.Set(playlist.Tracks)
				m.detailTitle.Set(playlist.Name)
				m.detailSubtitle.Set(playlist.Description)
				m.detailCoverID.Set(playlistCoverID(playlist))
				m.detailKind.Set("tracks")
				m.extras.detailPlaylist.Set(&playlist.Playlist)
			})

		case "genre":
			filterOptions.Genres = []string{id}
			filter := mediaprovider.NewAlbumFilter(filterOptions)
			var iterator mediaprovider.AlbumIterator
			if pageQuery != "" {
				iterator = server.SearchAlbums(pageQuery, filter)
			} else {
				iterator = server.IterateAlbums(albumSortOrder, filter)
			}
			m.streamItemsWithOptions(route, generation, iterator, opts, func(items []*mediaprovider.Album, appendItems bool) {
				if appendItems {
					m.albums.Set(append(m.albums.Peek(), items...))
				} else {
					m.albums.Set(items)
					m.detailTitle.Set(id)
					m.detailKind.Set("albums")
				}
			})

		default:
			m.failLoad(route, generation, fmt.Errorf("unknown route %q", route))
		}
	}()
}

func (m *Model) loadArtistInfo(route string, generation int, server mediaprovider.MediaProvider, artistID string) {
	info, _ := server.GetArtistInfo(artistID)
	var artistImage image.Image
	if info != nil && info.ImageURL != "" {
		artistImage, _ = m.App.ImageManager.FetchAndCacheArtistImage(artistID, info.ImageURL)
	}
	m.post(func() {
		if generation != m.loadGeneration || m.route.Peek() != route {
			return
		}
		m.extras.detailArtistInfo.Set(info)
		if artistImage != nil {
			m.extras.detailArtistImage.Set(mygoUI.NewBitmap(artistImage))
		}
		m.savePageState(route)
	})
}

func playlistCoverID(playlist *mediaprovider.PlaylistWithTracks) string {
	if playlist.CoverArtID != "" {
		return playlist.CoverArtID
	}
	return playlist.ID
}

func (m *Model) submitSearch() {
	if strings.TrimSpace(m.query.Peek()) == "" {
		return
	}
	if m.route.Peek() == routeSearch {
		m.reloadRoute(routeSearch)
	} else {
		m.navigate(routeSearch)
	}
}

func (m *Model) openSearchResult(result *mediaprovider.SearchResult) {
	switch result.Type {
	case mediaprovider.ContentTypeAlbum:
		m.navigate("album:" + result.ID)
	case mediaprovider.ContentTypeArtist:
		m.navigate("artist:" + result.ID)
	case mediaprovider.ContentTypePlaylist:
		m.navigate("playlist:" + result.ID)
	case mediaprovider.ContentTypeGenre:
		m.navigate("genre:" + result.ID)
	case mediaprovider.ContentTypeTrack:
		if track, ok := result.Item.(*mediaprovider.Track); ok {
			m.playTracks([]*mediaprovider.Track{track}, track.ID)
		} else {
			go func() {
				if err := m.App.PlaybackManager.PlayTrack(result.ID); err != nil {
					m.post(func() { m.errorText.Set(err.Error()) })
				}
			}()
		}
	case mediaprovider.ContentTypeRadioStation:
		if station, ok := result.Item.(*mediaprovider.RadioStation); ok {
			m.App.PlaybackManager.PlayRadioStation(station)
		}
	}
}
