package ui

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func (m *Model) albumCollection(items *mygoUI.Signal[[]*mediaprovider.Album]) {
	mygoUI.DynamicOn(m.extras.viewMode.Get, func(mode string) {
		if mode == "list" {
			m.albumList(items)
		} else {
			m.albumGrid(items)
		}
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
				m.albumCover(album).Style(s.Grow(1), s.MinHeight(0))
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
		Label(m.L("Albums")).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
	grid.Children(func() { mygoUI.Text(m.L("No albums found")).Style(s.Padding(20), mutedStyle) })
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
				mygoUI.Text(fmt.Sprintf("%d %s", album.TrackCount, m.L("Tracks"))).Style(mutedStyle)
				iconMenuButton(iconMore, m.L("Actions"), func(menu *mygoUI.Menu) { m.albumMenu(menu, album) })
			})
		}).RowHeight(64).
		SelectMany(m.extras.albumSelection).Select(m.selectedAlbum).
		OnActivate(func(album *mediaprovider.Album) { m.navigate("album:" + album.ID) }).
		RowLabel(func(album *mediaprovider.Album) string { return album.Name }).
		NearEnd(20).EndReached(func(int) { m.loadMore() }).
		Label(m.L("Albums")).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
	list.Children(func() { mygoUI.Text(m.L("No albums found")).Style(s.Padding(20), mutedStyle) })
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
					mygoUI.Text(fmt.Sprintf("%d %s", artist.AlbumCount, m.L("Albums"))).Style(mutedStyle)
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
		Label(m.L("Artists")).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
	list.Children(func() { mygoUI.Text(m.L("No artists found")).Style(s.Padding(20), mutedStyle) })
	list.TrackScroll(m.pageState(m.route.Peek()).scroll)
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
	filtered := m.filteredTracks(items)
	list := mygoUI.List(filtered, func(track *mediaprovider.Track) string { return track.ID },
		func(track *mediaprovider.Track, r mygoUI.ListRow) {
			r.Element().ContextMenu(func(menu *mygoUI.Menu) { m.trackMenu(menu, track) })
			mygoUI.Column().Style(s.Width(s.Fill)).Children(func() {
				mygoUI.Show(func() bool { return m.showDiscHeader(track) }, func() {
					mygoUI.Text(fmt.Sprintf("%s %d", m.L("Disc"), track.DiscNumber)).Style(s.Width(s.Fill), s.Padding(6, 12), s.FontWeight(s.Bold), m.themeBackground("ListHeader"))
				})
				mygoUI.Row().Style(rowStyle).Children(func() {
					number := ""
					if track.TrackNumber > 0 {
						number = fmt.Sprintf("%d", track.TrackNumber)
					}
					mygoUI.Text(number).Style(s.Width(30), s.SingleLine(true), mutedStyle)
					mygoUI.Text(track.Title).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Dynamic(func() s.Attr {
						current := m.nowPlaying.Get()
						if current != nil && current.Metadata().ID == track.ID {
							return s.FontWeight(s.Bold)
						}
						return s.FontWeight(s.Regular)
					}))
					mygoUI.Show(func() bool { return m.columnVisible("Artist") }, func() {
						mygoUI.Row().Style(s.Width(180), s.FontSize(fyneTextSize), s.Overflow(s.Clip)).Children(func() {
							m.multiRouteLinks(track.ArtistNames, track.ArtistIDs, "artist:")
						})
					})
					mygoUI.Show(func() bool { return m.columnVisible("Album") }, func() {
						if track.AlbumID != "" {
							m.routeLink(track.Album, "album:"+track.AlbumID).Style(s.Width(180), s.SingleLine(true))
						} else {
							mygoUI.Text(track.Album).Style(s.Width(180), s.SingleLine(true), mutedStyle)
						}
					})
					mygoUI.Show(func() bool { return m.columnVisible("Time") }, func() {
						mygoUI.Text(formatTrackDuration(track.Duration)).Style(s.Width(56), s.SingleLine(true), mutedStyle)
					})
					mygoUI.Show(func() bool { return m.columnVisible("Favorite") }, func() {
						if track.Favorite {
							iconIndicator(iconHeartFilled, 18).Style(s.Width(40), s.TextColor(s.Palette.Text))
						} else {
							iconIndicator(iconHeartOutline, 18).Style(s.Width(40), s.TextColor(s.Palette.Text))
						}
					})
					mygoUI.Show(func() bool { return m.columnVisible("Rating") && !m.extras.settingsDisableRatings.Get() }, func() {
						if track.Rating > 0 {
							ratingIndicator(track.Rating).Style(s.Width(48))
						} else {
							iconIndicator(iconStarOutline, 14).Style(s.Width(48))
						}
					})
					mygoUI.Show(func() bool { return m.columnVisible("Plays") }, func() {
						mygoUI.Text(fmt.Sprintf("%d", track.PlayCount)).Style(s.Width(56), mutedStyle)
					})
				})
			})
		}).EstimatedRowHeight(56).
		SelectMany(m.extras.trackSelection).Select(m.selectedTrack).
		OnActivate(func(track *mediaprovider.Track) { m.playTracks(filtered(), track.ID) }).
		RowLabel(func(track *mediaprovider.Track) string { return track.Title }).
		NearEnd(20).EndReached(func(int) { m.loadMore() }).
		Label(m.L("Tracks")).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
	withTrackSelection(list)
	m.extras.trackListElement = list
	if kind, _, _ := strings.Cut(m.route.Peek(), ":"); kind == "playlist" && m.extras.pageQuery.Peek() == "" && m.extras.trackSort.Peek() == "" {
		list.Reorder(m.reorderPlaylist)
	}
	list.Children(func() { mygoUI.Text(m.L("No tracks found")).Style(s.Padding(20), mutedStyle) })
	list.TrackScroll(m.pageState(m.route.Peek()).scroll)
}

func (m *Model) playlistCollection() {
	mygoUI.DynamicOn(m.extras.viewMode.Get, func(mode string) {
		if mode == "grid" {
			m.playlistGrid()
		} else {
			m.playlistList()
		}
	})
}

func (m *Model) playlistGrid() {
	mygoUI.DynamicOn(m.extras.cardSize.Get, func(size float32) {
		grid := mygoUI.GridView(m.filteredPlaylists(), func(playlist *mediaprovider.Playlist) string { return playlist.ID },
			func(playlist *mediaprovider.Playlist, r mygoUI.ListRow) {
				r.Element().ContextMenu(func(menu *mygoUI.Menu) { m.playlistMenu(menu, playlist) })
				mygoUI.Column().Style(fillStyle, s.Gap(5)).Children(func() {
					m.coverView(func() string { return playlist.CoverArtID }, iconPlaylist,
						func() { m.showCover(playlist.CoverArtID) }, nil).Style(s.Grow(1), s.MinHeight(0))
					m.routeLink(playlist.Name, "playlist:"+playlist.ID).Style(s.SingleLine(true), s.FontWeight(s.Bold))
					mygoUI.Text(fmt.Sprintf("%d %s", playlist.TrackCount, m.L("Tracks"))).Style(mutedStyle)
					iconMenuButton(iconMore, m.L("Actions"), func(menu *mygoUI.Menu) { m.playlistMenu(menu, playlist) })
				})
			}).CellSize(size, size+60).
			SelectMany(m.extras.playlistSelection).Select(m.selectedPlaylist).
			OnActivate(func(playlist *mediaprovider.Playlist) { m.navigate("playlist:" + playlist.ID) }).
			ItemLabel(func(playlist *mediaprovider.Playlist) string { return playlist.Name }).
			Label(m.L("Playlists")).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
		grid.Children(func() { mygoUI.Text(m.L("No playlists found")).Style(s.Padding(20), mutedStyle) })
		grid.TrackScroll(m.pageState(m.route.Peek()).scroll)
	})
}

func (m *Model) playlistList() {
	list := mygoUI.List(m.filteredPlaylists(), func(playlist *mediaprovider.Playlist) string { return playlist.ID },
		func(playlist *mediaprovider.Playlist, r mygoUI.ListRow) {
			r.Element().ContextMenu(func(menu *mygoUI.Menu) { m.playlistMenu(menu, playlist) })
			mygoUI.Row().Style(rowStyle).Children(func() {
				m.coverView(func() string { return playlist.CoverArtID }, iconPlaylist,
					func() { m.showCover(playlist.CoverArtID) }, nil).Style(s.Width(42), s.Height(42), s.NoShrink(true))
				mygoUI.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					m.routeLink(playlist.Name, "playlist:"+playlist.ID).Style(s.SingleLine(true), s.FontWeight(s.Bold))
					mygoUI.Text(fmt.Sprintf("%d %s · %s", playlist.TrackCount, m.L("Tracks"), formatTrackDuration(playlist.Duration))).Style(s.SingleLine(true), mutedStyle)
				})
				iconMenuButton(iconMore, m.L("Actions"), func(menu *mygoUI.Menu) { m.playlistMenu(menu, playlist) })
				mygoUI.Button(m.L("Play")).OnClick(func() { m.playPlaylist(playlist.ID) })
			})
		}).RowHeight(56).
		SelectMany(m.extras.playlistSelection).Select(m.selectedPlaylist).
		OnActivate(func(playlist *mediaprovider.Playlist) { m.navigate("playlist:" + playlist.ID) }).
		RowLabel(func(playlist *mediaprovider.Playlist) string { return playlist.Name }).
		Label(m.L("Playlists")).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
	list.Children(func() { mygoUI.Text(m.L("No playlists found")).Style(s.Padding(20), mutedStyle) })
	list.TrackScroll(m.pageState(m.route.Peek()).scroll)
}

func (m *Model) genreList() {
	list := mygoUI.List(m.genres, func(genre *mediaprovider.Genre) string { return genre.Name },
		func(genre *mediaprovider.Genre, r mygoUI.ListRow) {
			r.Element().ContextMenu(func(menu *mygoUI.Menu) { m.genreMenu(menu, genre) })
			mygoUI.Row().Style(rowStyle).Children(func() {
				mygoUI.Text(genre.Name).Style(s.Grow(1), s.SingleLine(true), s.FontWeight(s.Bold))
				mygoUI.Text(fmt.Sprintf("%d %s · %d %s", genre.AlbumCount, m.L("Albums"), genre.TrackCount, m.L("Tracks"))).Style(mutedStyle)
				iconMenuButton(iconMore, m.L("Actions"), func(menu *mygoUI.Menu) { m.genreMenu(menu, genre) })
			})
		}).RowHeight(44).
		OnActivate(func(genre *mediaprovider.Genre) { m.navigate("genre:" + genre.Name) }).
		RowLabel(func(genre *mediaprovider.Genre) string { return genre.Name }).
		Label(m.L("Genres")).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
	list.Children(func() { mygoUI.Text(m.L("No genres found")).Style(s.Padding(20), mutedStyle) })
	list.TrackScroll(m.pageState(m.route.Peek()).scroll)
}

func (m *Model) radioList() {
	list := mygoUI.List(m.radios, func(station *mediaprovider.RadioStation) string { return station.ID },
		func(station *mediaprovider.RadioStation, r mygoUI.ListRow) {
			r.Element().ContextMenu(func(menu *mygoUI.Menu) { m.radioMenu(menu, station) })
			mygoUI.Row().Style(rowStyle).Children(func() {
				m.coverView(func() string { return station.CoverArtID }, iconBroadcast,
					func() { m.showCover(station.CoverArtID) }, nil).Style(s.Width(42), s.Height(42), s.NoShrink(true))
				mygoUI.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					mygoUI.Text(station.StationName).Style(s.SingleLine(true), s.FontWeight(s.Bold))
					mygoUI.Text(strings.Join(station.Artists, ", ")).Style(s.SingleLine(true), mutedStyle)
				})
				iconMenuButton(iconMore, m.L("Actions"), func(menu *mygoUI.Menu) { m.radioMenu(menu, station) })
				mygoUI.PrimaryButton(m.L("Play")).OnClick(func() { m.App.PlaybackManager.PlayRadioStation(station) })
			})
		}).RowHeight(56).
		OnActivate(func(station *mediaprovider.RadioStation) { m.App.PlaybackManager.PlayRadioStation(station) }).
		RowLabel(func(station *mediaprovider.RadioStation) string { return station.StationName }).
		Label(m.L("Radio")).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
	list.Children(func() { mygoUI.Text(m.L("No radio stations available")).Style(s.Padding(20), mutedStyle) })
	list.TrackScroll(m.pageState(m.route.Peek()).scroll)
}

func (m *Model) searchResultList() {
	list := mygoUI.List(m.results, func(result *mediaprovider.SearchResult) string {
		return fmt.Sprintf("%d:%s", result.Type, result.ID)
	}, func(result *mediaprovider.SearchResult, r mygoUI.ListRow) {
		placeholder := iconMusicNotes
		switch result.Type {
		case mediaprovider.ContentTypeAlbum:
			placeholder = iconDisc
		case mediaprovider.ContentTypeArtist:
			placeholder = iconPeople
		case mediaprovider.ContentTypePlaylist:
			placeholder = iconPlaylist
		case mediaprovider.ContentTypeRadioStation:
			placeholder = iconBroadcast
		}
		r.Element().ContextMenu(func(menu *mygoUI.Menu) { m.searchResultMenu(menu, result) })
		mygoUI.Row().Style(rowStyle).Children(func() {
			m.coverView(func() string { return result.CoverID }, placeholder,
				func() { m.showCover(result.CoverID) }, nil).Style(s.Width(42), s.Height(42), s.NoShrink(true))
			mygoUI.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				mygoUI.Text(result.Name).Style(s.SingleLine(true), s.FontWeight(s.Bold))
				subtitle := m.L(result.Type.String())
				if result.ArtistName != "" {
					subtitle += " · " + result.ArtistName
				}
				mygoUI.Text(subtitle).Style(s.SingleLine(true), mutedStyle)
			})
			iconMenuButton(iconMore, m.L("Actions"), func(menu *mygoUI.Menu) { m.searchResultMenu(menu, result) })
		})
	}).RowHeight(56).
		OnActivate(m.openSearchResult).
		RowLabel(func(result *mediaprovider.SearchResult) string { return result.Name }).
		Label(m.L("Search")).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
	list.Children(func() { mygoUI.Text(m.L("No results found")).Style(s.Padding(20), mutedStyle) })
	list.TrackScroll(m.pageState(m.route.Peek()).scroll)
}

func (m *Model) rightPanel() {
	mygoUI.Column().Style(fillStyle, s.MinHeight(0)).Children(func() {
		mygoUI.Row().Style(s.Width(s.Fill), s.Padding(0, 8)).Children(func() {
			m.tabLink(m.L("Play Queue"), func() bool { return m.rightTab.Get() == "queue" }, func() { m.rightTab.Set("queue") })
			m.tabLink(m.L("Lyrics"), func() bool { return m.rightTab.Get() == "lyrics" }, func() {
				m.rightTab.Set("lyrics")
				m.fetchLyrics()
			})
		})
		mygoUI.Divider()
		mygoUI.DynamicOn(m.rightTab.Get, func(tab string) {
			if tab == "lyrics" {
				m.lyricsView()
			} else {
				m.queueList()
			}
		})
	})
}
