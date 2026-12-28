package ui

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func (m *Model) albumCollection(items *mygoUI.Signal[[]*mediaprovider.Album]) {
	m.collectionState(func() bool { return len(m.filteredAlbums(items)()) > 0 }, m.L("No albums found"), func() {
		mygoUI.DynamicOn(m.extras.viewMode.Get, func(mode string) {
			if mode == "list" {
				m.albumList(items)
			} else {
				m.albumGrid(items)
			}
		})
	})
}

func (m *Model) albumGrid(items *mygoUI.Signal[[]*mediaprovider.Album]) {
	mygoUI.DynamicOn(m.extras.cardSize.Get, func(size float32) {
		m.albumGridSized(items, size)
	})
}

func (m *Model) albumGridSized(items *mygoUI.Signal[[]*mediaprovider.Album], size float32) {
	grid := mygoUI.GridView(m.filteredAlbums(items), func(album *mediaprovider.Album) string { return album.ID },
		func(album *mediaprovider.Album, r mygoUI.ListRow) {
			r.Element().ContextMenu(func(menu *mygoUI.Menu) { m.albumMenu(menu, album) })
			mygoUI.Column().Style(fillStyle, s.Gap(5), s.Align(s.Center)).Children(func() {
				m.albumCover(album, func(menu *mygoUI.Menu) { m.albumMenu(menu, album) }).Style(s.Grow(1), s.MinHeight(0))
				m.routeLink(album.Name, "album:"+album.ID).Style(s.Width(s.Fill), s.SingleLine(true), s.FontWeight(s.Bold))
				mygoUI.Row().Style(s.Width(s.Fill), s.FontSize(fyneSubTextSize), s.Overflow(s.Clip)).Children(func() {
					m.multiRouteLinks(album.ArtistNames, album.ArtistIDs, "artist:")
				})
				mygoUI.Show(func() bool { return album.YearOrZero() > 0 && m.showAlbumYears() }, func() {
					mygoUI.Text(fmt.Sprintf("%d", album.YearOrZero())).Style(s.Width(s.Fill), s.SingleLine(true), s.TextColor(s.Palette.Text), s.FontSize(fyneSuffixSize))
				})
			})
		}).CellSize(size, size+70).
		SelectMany(m.extras.albumSelection).Select(m.selectedAlbum).
		OnActivate(func(album *mediaprovider.Album) { m.navigate("album:" + album.ID) }).
		ItemLabel(func(album *mediaprovider.Album) string { return album.Name }).
		Label(m.L("Albums")).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), scrollbarReserveStyle)
	state := m.pageState(m.route.Peek()).scroll
	grid.TrackScroll(state)
	m.watchLoadMore(state)
}

func (m *Model) albumList(items *mygoUI.Signal[[]*mediaprovider.Album]) {
	list := mygoUI.List(m.filteredAlbums(items), func(album *mediaprovider.Album) string { return album.ID },
		func(album *mediaprovider.Album, r mygoUI.ListRow) {
			r.Element().ContextMenu(func(menu *mygoUI.Menu) { m.albumMenu(menu, album) })
			mygoUI.Row().Style(rowStyle).Children(func() {
				m.albumCover(album).Style(s.Width(48), s.Height(48), s.NoShrink(true))
				mygoUI.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					m.routeLink(album.Name, "album:"+album.ID).Style(s.SingleLine(true), s.FontWeight(s.Bold))
					mygoUI.Row().Style(s.FontSize(fyneSubTextSize), s.Overflow(s.Clip)).Children(func() {
						m.multiRouteLinks(album.ArtistNames, album.ArtistIDs, "artist:")
					})
				})
				mygoUI.Show(func() bool { return m.showAlbumYears() && album.YearOrZero() > 0 }, func() {
					mygoUI.Text(fmt.Sprintf("%d", album.YearOrZero())).Style(s.TextColor(s.Palette.Text), s.FontSize(fyneSuffixSize))
				})
				mygoUI.Text(m.searchCountLabel("track", album.TrackCount)).Style(mutedStyle)
				iconMenuButton(iconMore, m.L("Actions"), func(menu *mygoUI.Menu) { m.albumMenu(menu, album) })
			})
		}).RowHeight(64).
		SelectMany(m.extras.albumSelection).Select(m.selectedAlbum).
		OnActivate(func(album *mediaprovider.Album) { m.navigate("album:" + album.ID) }).
		RowLabel(func(album *mediaprovider.Album) string { return album.Name }).
		NearEnd(20).EndReached(func(int) { m.loadMore() }).
		Label(m.L("Albums")).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), scrollbarReserveStyle)
	list.TrackScroll(m.pageState(m.route.Peek()).scroll)
}

func (m *Model) artistList() {
	list := mygoUI.List(m.filteredArtists(), func(artist *mediaprovider.Artist) string { return artist.ID },
		func(artist *mediaprovider.Artist, r mygoUI.ListRow) {
			r.Element().ContextMenu(func(menu *mygoUI.Menu) { m.artistMenu(menu, artist) })
			mygoUI.Row().Style(rowStyle).Children(func() {
				m.coverView(func() string { return artist.CoverArtID }, iconPeople,
					func() { m.showCover(artist.CoverArtID) }, nil).Style(s.Width(42), s.Height(42), s.NoShrink(true))
				mygoUI.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					mygoUI.Text(artist.Name).Style(s.SingleLine(true), s.FontWeight(s.Bold))
					mygoUI.Text(m.searchCountLabel("album", artist.AlbumCount)).Style(mutedStyle)
				})
				if artist.Favorite {
					iconIndicator(iconHeartFilled, 18).Style(s.TextColor(s.Palette.Accent))
				}
				iconMenuButton(iconMore, m.L("Actions"), func(menu *mygoUI.Menu) { m.artistMenu(menu, artist) })
			})
		}).RowHeight(56).
		SelectMany(m.extras.artistSelection).Select(m.selectedArtist).
		OnActivate(func(artist *mediaprovider.Artist) { m.navigate("artist:" + artist.ID) }).
		RowLabel(func(artist *mediaprovider.Artist) string { return artist.Name }).
		NearEnd(20).EndReached(func(int) { m.loadMore() }).
		Label(m.L("Artists")).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), scrollbarReserveStyle)
	list.TrackScroll(m.pageState(m.route.Peek()).scroll)
}

func (m *Model) artistGrid() {
	mygoUI.DynamicOn(m.extras.cardSize.Get, func(size float32) {
		grid := mygoUI.GridView(m.filteredArtists(), func(artist *mediaprovider.Artist) string { return artist.ID },
			func(artist *mediaprovider.Artist, r mygoUI.ListRow) {
				r.Element().ContextMenu(func(menu *mygoUI.Menu) { m.artistMenu(menu, artist) })
				mygoUI.Column().Style(fillStyle, s.Gap(5)).Children(func() {
					m.coverView(func() string { return artist.CoverArtID }, iconPeople,
						func() { m.navigate("artist:" + artist.ID) },
						func() { m.playArtist(artist.ID, false) },
						func(menu *mygoUI.Menu) { m.artistMenu(menu, artist) }).Style(s.Grow(1), s.MinHeight(0))
					m.routeLink(artist.Name, "artist:"+artist.ID).Style(s.SingleLine(true), s.FontWeight(s.Bold))
					mygoUI.Text(m.searchCountLabel("album", artist.AlbumCount)).Style(mutedStyle)
				})
			}).CellSize(size, size+60).
			SelectMany(m.extras.artistSelection).Select(m.selectedArtist).
			OnActivate(func(artist *mediaprovider.Artist) { m.navigate("artist:" + artist.ID) }).
			ItemLabel(func(artist *mediaprovider.Artist) string { return artist.Name }).
			Label(m.L("Artists")).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), scrollbarReserveStyle)
		state := m.pageState(m.route.Peek()).scroll
		grid.TrackScroll(state)
		m.watchLoadMore(state)
	})
}

func (m *Model) showDiscHeader(track *mediaprovider.Track) bool {
	kind, _, _ := strings.Cut(m.route.Peek(), ":")
	if kind != "album" {
		return false
	}
	tracks := m.tracks.Peek()
	return len(tracks) > 0 && tracks[0].DiscNumber != tracks[len(tracks)-1].DiscNumber && track.TrackNumber == 1
}

func (m *Model) trackList(items *mygoUI.Signal[[]*mediaprovider.Track]) {
	m.collectionState(func() bool { return len(m.filteredTracks(items)()) > 0 }, m.L("No tracks found"), func() {
		m.trackListContent(items)
	})
}

func (m *Model) trackListContent(items *mygoUI.Signal[[]*mediaprovider.Track]) {
	filtered := m.filteredTracks(items)
	headerWidth := mygoUI.NewSignal(m.trackListWidth())
	header := m.trackListHeader(headerWidth)
	list := mygoUI.List(filtered, func(track *mediaprovider.Track) string { return track.ID },
		func(track *mediaprovider.Track, r mygoUI.ListRow) {
			r.Element().ContextMenu(func(menu *mygoUI.Menu) { m.trackMenu(menu, track) })
			mygoUI.Column().Style(s.Width(s.Fill)).Children(func() {
				mygoUI.Show(func() bool { return m.showDiscHeader(track) }, func() {
					mygoUI.Text(fmt.Sprintf("%s %d", m.L("Disc"), track.DiscNumber)).Style(s.Width(s.Fill), s.Padding(6, 12), s.FontWeight(s.Bold), m.themeBackground("ListHeader"))
				})
				mygoUI.Row().Style(rowStyle).Children(func() {
					m.trackNumberCell(track)
					m.trackTitleCell(track)
					for _, name := range availableColumns {
						name := name
						mygoUI.Show(func() bool { return m.trackColumnVisible(name) }, func() {
							m.trackCell(track, name)
						})
					}
					mygoUI.Show(m.trackHeaderSortVisible, func() {
						mygoUI.Box().Style(s.Width(trackHeaderActionWidth), s.NoShrink(true))
					})
				})
			})
		}).EstimatedRowHeight(56).
		SelectMany(m.extras.trackSelection).Select(m.selectedTrack).
		OnActivate(func(track *mediaprovider.Track) { m.playTracks(filtered(), track.ID) }).
		RowLabel(func(track *mediaprovider.Track) string { return track.Title }).
		NearEnd(20).EndReached(func(int) { m.loadMore() }).
		Label(m.L("Tracks")).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), scrollbarReserveStyle)
	list.RowWidth(m.trackListWidth).ScrollWith(header)
	mygoUI.AfterFrame(func() {
		// Rows grow to the viewport when it is wider than their minimum width.
		// The header must grow by exactly the same amount so that Title/Artist
		// and every following column stay aligned with their cells.
		headerWidth.Set(max(m.trackListWidth(), float64(list.LayoutBounds().W-contentScrollbarReserve)))
	})
	withTrackSelection(list)
	m.extras.trackListElement = list
	if kind, _, _ := strings.Cut(m.route.Peek(), ":"); kind == "playlist" && m.extras.pageQuery.Peek() == "" && m.extras.trackSort.Peek() == "" {
		list.Reorder(m.reorderPlaylist)
	}
	list.TrackScroll(m.pageState(m.route.Peek()).scroll)
}

func (m *Model) playlistCollection() {
	m.collectionState(func() bool { return len(m.filteredPlaylists()()) > 0 }, m.L("No playlists found"), func() {
		mygoUI.DynamicOn(m.extras.viewMode.Get, func(mode string) {
			if mode == "grid" {
				m.playlistGrid()
			} else {
				m.playlistList()
			}
		})
	})
}

func (m *Model) playlistGrid() {
	mygoUI.DynamicOn(m.extras.cardSize.Get, func(size float32) {
		grid := mygoUI.GridView(m.filteredPlaylists(), func(playlist *mediaprovider.Playlist) string { return playlist.ID },
			func(playlist *mediaprovider.Playlist, r mygoUI.ListRow) {
				r.Element().ContextMenu(func(menu *mygoUI.Menu) { m.playlistMenu(menu, playlist) })
				mygoUI.Column().Style(fillStyle, s.Gap(5)).Children(func() {
					m.coverView(func() string { return playlist.CoverArtID }, iconPlaylist,
						func() { m.navigate("playlist:" + playlist.ID) },
						func() { m.playPlaylist(playlist.ID) },
						func(menu *mygoUI.Menu) { m.playlistMenu(menu, playlist) }).Style(s.Grow(1), s.MinHeight(0))
					m.routeLink(playlist.Name, "playlist:"+playlist.ID).Style(s.SingleLine(true), s.FontWeight(s.Bold))
					mygoUI.Text(m.searchCountLabel("track", playlist.TrackCount)).Style(mutedStyle)
				})
			}).CellSize(size, size+60).
			SelectMany(m.extras.playlistSelection).Select(m.selectedPlaylist).
			OnActivate(func(playlist *mediaprovider.Playlist) { m.navigate("playlist:" + playlist.ID) }).
			ItemLabel(func(playlist *mediaprovider.Playlist) string { return playlist.Name }).
			Label(m.L("Playlists")).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), scrollbarReserveStyle)
		grid.TrackScroll(m.pageState(m.route.Peek()).scroll)
	})
}

func (m *Model) playlistList() {
	mygoUI.Column().Style(fillStyle, s.MinHeight(0)).Children(func() {
		mygoUI.Row().Style(s.Width(s.Fill), s.Padding(6, 12), s.Gap(8), s.Align(s.Center), m.themeBackground("ListHeader")).Children(func() {
			mygoUI.Box().Style(s.Width(42), s.Height(1))
			mygoUI.Text(m.L("Name")).Style(s.Grow(1), s.FontWeight(s.Bold))
			mygoUI.Text(m.L("Description")).Style(s.Grow(1), s.FontWeight(s.Bold))
			mygoUI.Text(m.L("Owner")).Style(s.Width(140), s.FontWeight(s.Bold))
			mygoUI.Text(m.L("Track count")).Style(s.Width(140), s.TextAlign(s.End), s.FontWeight(s.Bold))
		})
		list := mygoUI.List(m.filteredPlaylists(), func(playlist *mediaprovider.Playlist) string { return playlist.ID },
			func(playlist *mediaprovider.Playlist, r mygoUI.ListRow) {
				r.Element().ContextMenu(func(menu *mygoUI.Menu) { m.playlistMenu(menu, playlist) })
				mygoUI.Row().Style(rowStyle).Children(func() {
					m.coverView(func() string { return playlist.CoverArtID }, iconPlaylist,
						func() { m.showCover(playlist.CoverArtID) }, nil).Style(s.Width(42), s.Height(42), s.NoShrink(true))
					m.routeLink(playlist.Name, "playlist:"+playlist.ID).Style(s.Grow(1), s.SingleLine(true), s.FontWeight(s.Bold))
					mygoUI.Text(playlist.Description).Style(s.Grow(1), s.SingleLine(true), mutedStyle)
					mygoUI.Text(playlist.Owner).Style(s.Width(140), s.SingleLine(true), mutedStyle)
					mygoUI.Text(m.searchCountLabel("track", playlist.TrackCount)+" · "+formatTrackDuration(playlist.Duration)).Style(s.Width(140), s.SingleLine(true), s.TextAlign(s.End), mutedStyle)
					iconMenuButton(iconMore, m.L("Actions"), func(menu *mygoUI.Menu) { m.playlistMenu(menu, playlist) })
					mygoUI.Button(m.L("Play")).OnClick(func() { m.playPlaylist(playlist.ID) })
				})
			}).RowHeight(56).
			SelectMany(m.extras.playlistSelection).Select(m.selectedPlaylist).
			OnActivate(func(playlist *mediaprovider.Playlist) { m.navigate("playlist:" + playlist.ID) }).
			RowLabel(func(playlist *mediaprovider.Playlist) string { return playlist.Name }).
			Label(m.L("Playlists")).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), scrollbarReserveStyle)
		list.TrackScroll(m.pageState(m.route.Peek()).scroll)
	})
}

func (m *Model) genreList() {
	m.collectionState(func() bool { return len(m.filteredGenres()()) > 0 }, m.L("No genres found"), m.genreListContent)
}

func (m *Model) genreListContent() {
	mygoUI.Column().Style(fillStyle, s.MinHeight(0)).Children(func() {
		mygoUI.Row().Style(s.Width(s.Fill), s.Padding(6, 12), s.Gap(8), s.Align(s.Center), m.themeBackground("ListHeader")).Children(func() {
			mygoUI.Text(m.L("Name")).Style(s.Grow(1), s.FontWeight(s.Bold))
			mygoUI.Text(m.L("Album count")).Style(s.Width(110), s.TextAlign(s.End), s.FontWeight(s.Bold))
			mygoUI.Text(m.L("Track count")).Style(s.Width(110), s.TextAlign(s.End), s.FontWeight(s.Bold))
		})
		list := mygoUI.List(m.filteredGenres(), func(genre *mediaprovider.Genre) string { return genre.Name },
			func(genre *mediaprovider.Genre, r mygoUI.ListRow) {
				r.Element().ContextMenu(func(menu *mygoUI.Menu) { m.genreMenu(menu, genre) })
				mygoUI.Row().Style(rowStyle).Children(func() {
					mygoUI.Text(genre.Name).Style(s.Grow(1), s.SingleLine(true), s.FontWeight(s.Bold))
					mygoUI.Text(formatOptionalCount(genre.AlbumCount)).Style(s.Width(110), s.TextAlign(s.End), mutedStyle)
					mygoUI.Text(formatOptionalCount(genre.TrackCount)).Style(s.Width(110), s.TextAlign(s.End), mutedStyle)
					iconMenuButton(iconMore, m.L("Actions"), func(menu *mygoUI.Menu) { m.genreMenu(menu, genre) })
				})
			}).RowHeight(44).
			OnActivate(func(genre *mediaprovider.Genre) { m.navigate("genre:" + genre.Name) }).
			RowLabel(func(genre *mediaprovider.Genre) string { return genre.Name }).
			Label(m.L("Genres")).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), scrollbarReserveStyle)
		list.TrackScroll(m.pageState(m.route.Peek()).scroll)
	})
}

func (m *Model) radioList() {
	m.collectionState(func() bool { return len(m.filteredRadios()()) > 0 }, m.L("No radio stations available"), m.radioListContent)
}

func (m *Model) radioListContent() {
	list := mygoUI.List(m.filteredRadios(), func(station *mediaprovider.RadioStation) string { return station.ID },
		func(station *mediaprovider.RadioStation, r mygoUI.ListRow) {
			r.Element().ContextMenu(func(menu *mygoUI.Menu) { m.radioMenu(menu, station) })
			mygoUI.Row().Style(rowStyle).Children(func() {
				mygoUI.Box().Style(s.Width(24), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					mygoUI.Show(func() bool {
						current := m.nowPlaying.Get()
						return current != nil && current.Metadata().ID == station.ID
					}, func() {
						iconIndicator(iconPlay, 16).Label(m.L("Play")).Style(s.TextColor(s.Palette.Accent))
					})
				})
				m.coverView(func() string { return station.CoverArtID }, iconBroadcast,
					func() { m.showCover(station.CoverArtID) }, nil).Style(s.Width(42), s.Height(42), s.NoShrink(true))
				mygoUI.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					mygoUI.Text(station.StationName).Style(s.SingleLine(true), s.Dynamic(func() s.Attr {
						current := m.nowPlaying.Get()
						if current != nil && current.Metadata().ID == station.ID {
							return s.FontWeight(s.Bold)
						}
						return s.FontWeight(s.Regular)
					}))
					if len(station.Artists) > 0 {
						mygoUI.Text(strings.Join(station.Artists, ", ")).Style(s.SingleLine(true), mutedStyle)
					}
					if station.HomePageURL != "" {
						m.styleLink(mygoUI.Link(station.HomePageURL, "").OnClick(func() {
							m.openInfoURL(station.HomePageURL)
						})).Style(s.SingleLine(true), s.FontSize(fyneSubTextSize))
					}
				})
				iconMenuButton(iconMore, m.L("Actions"), func(menu *mygoUI.Menu) { m.radioMenu(menu, station) })
				mygoUI.PrimaryButton(m.L("Play")).OnClick(func() { m.App.PlaybackManager.PlayRadioStation(station) })
			})
		}).RowHeight(72).
		OnActivate(func(station *mediaprovider.RadioStation) { m.App.PlaybackManager.PlayRadioStation(station) }).
		RowLabel(func(station *mediaprovider.RadioStation) string { return station.StationName }).
		Label(m.L("Radio")).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), scrollbarReserveStyle)
	list.TrackScroll(m.pageState(m.route.Peek()).scroll)
}

func (m *Model) searchResultList() {
	m.collectionState(func() bool { return len(m.filteredSearchResults()()) > 0 }, m.L("No results found"), m.searchResultListContent)
}

func (m *Model) searchResultListContent() {
	list := mygoUI.List(m.filteredSearchResults(), searchResultKey,
		func(result *mediaprovider.SearchResult, r mygoUI.ListRow) {
			r.Element().ContextMenu(func(menu *mygoUI.Menu) { m.searchResultMenu(menu, result) })
			mygoUI.Row().Style(rowStyle).Children(func() {
				m.coverView(func() string { return result.CoverID }, m.searchResultPlaceholder(result),
					func() { m.showCover(result.CoverID) }, nil).Style(s.Width(42), s.Height(42), s.NoShrink(true))
				mygoUI.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					mygoUI.Text(result.Name).Style(s.SingleLine(true), s.FontWeight(s.Bold))
					mygoUI.Text(m.searchResultSubtitle(result)).Style(s.SingleLine(true), mutedStyle)
				})
				iconMenuButton(iconMore, m.L("Actions"), func(menu *mygoUI.Menu) { m.searchResultMenu(menu, result) })
			})
		}).RowHeight(56).
		OnActivate(m.openSearchResult).
		RowLabel(func(result *mediaprovider.SearchResult) string { return result.Name }).
		Label(m.L("Search")).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), scrollbarReserveStyle)
	list.TrackScroll(m.pageState(m.route.Peek()).scroll)
}

func rightTabIndexForName(name string) int {
	if name == "lyrics" {
		return 1
	}
	return 0
}

func (m *Model) rightPanel() {
	tabIndex := mygoUI.NewSignal(rightTabIndexForName(m.rightTab.Peek()))
	mygoUI.Watch(m.rightTab.Get, func(name, _ string) {
		tabIndex.Set(rightTabIndexForName(name))
	})
	mygoUI.Column().Style(fillStyle, s.MinHeight(0)).Children(func() {
		mygoUI.Tabs(tabIndex, m.L("Play Queue"), m.L("Lyrics")).
			Style(s.Width(s.Fill), s.Padding(0, 8)).
			OnChange(func() {
				if tabIndex.Peek() == 1 {
					m.rightTab.Set("lyrics")
					m.fetchLyrics()
				} else {
					m.rightTab.Set("queue")
				}
			})
		mygoUI.Divider()
		mygoUI.TabPanels(tabIndex,
			m.queueList,
			m.lyricsView,
		).Style(s.Grow(1), s.MinHeight(0))
	})
}
