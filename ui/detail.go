package ui

import (
	"strings"

	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
)

func (m *Model) detailActionDisabled() func() bool {
	return func() bool { return m.detailTitle.Get() == "" }
}

func (m *Model) detailActions(route string) {
	kind, id, _ := strings.Cut(route, ":")
	if kind == "genre" {
		m.genreDetailActions(id)
		return
	}
	mygoUI.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		if kind == "artist" {
			mygoUI.Row().Style(s.Gap(6), s.Wrap(true), s.Align(s.Center)).Children(func() {
				if !m.extras.settingsDisableFavorites.Peek() {
					dynamicIconButton(m.detailFavoriteIcon, m.L("Favorite"), func() { m.toggleDetailFavorite(kind, id) }).
						Disabled(m.detailActionDisabled())
				}
				iconTextButton(iconPlay, m.L("Play Discography"), func() { m.playArtist(id, false) }).
					Disabled(m.detailActionDisabled())
				iconTextButton(iconShuffle, m.L("Play Artist Radio"), func() { m.playArtistRadio(id) }).
					Disabled(m.detailActionDisabled())
				iconMenuButton(iconMore, m.L("Actions"), func(menu *mygoUI.Menu) { m.detailMoreMenu(route, menu) }).
					Disabled(m.detailActionDisabled())
			})
			return
		}
		mygoUI.Row().Style(s.Gap(6), s.Wrap(true), s.Align(s.Center)).Children(func() {
			iconTextButton(iconPlay, m.L("Play"), func() {
				if kind == "album" {
					m.playAlbum(id)
				} else {
					m.playCurrent(false)
				}
			}).Disabled(m.detailActionDisabled())
			iconTextButton(iconShuffle, m.L("Shuffle"), func() { m.playCurrent(true) }).
				Disabled(m.detailActionDisabled())
			if kind == "playlist" {
				iconTextButton(iconPlaylist, m.L("Edit"), func() { m.editPlaylistByID(id) }).
					Disabled(func() bool { return m.detailTitle.Get() == "" || !m.canEditPlaylist(m.extras.detailPlaylist.Get()) })
			}
			iconMenuButton(iconMore, m.L("Actions"), func(menu *mygoUI.Menu) { m.detailMoreMenu(route, menu) }).
				Disabled(m.detailActionDisabled())
		})
		if kind == "album" && !m.extras.settingsDisableFavorites.Peek() {
			mygoUI.Row().Style(s.Gap(6)).Children(func() {
				dynamicIconButton(m.detailFavoriteIcon, m.L("Favorite"), func() { m.toggleDetailFavorite(kind, id) }).
					Disabled(m.detailActionDisabled())
			})
		}
	})
}

func (m *Model) detailMoreMenu(route string, menu *mygoUI.Menu) {
	kind, id, _ := strings.Cut(route, ":")
	if kind == "artist" {
		menu.Item(m.L("Shuffle tracks")).OnClick(func() { m.playArtist(id, true) })
		menu.Item(m.L("Shuffle albums")).OnClick(func() { m.shuffleArtistAlbums(id) })
	}
	menu.Item(m.L("Play next")).OnClick(func() { m.enqueueCurrent(backend.InsertNext) })
	menu.Item(m.L("Add to queue")).OnClick(func() { m.enqueueCurrent(backend.Append) })
	menu.Item(m.L("Add to playlist") + "…").OnClick(func() { m.addCurrentToPlaylist(kind, id) })
	if kind == "album" || kind == "artist" {
		menu.Item(m.L("Show info") + "…").OnClick(func() { m.showCurrentInfo(kind) })
	}
	if kind == "album" || kind == "artist" || kind == "playlist" {
		m.addShareMenuItem(menu, id, kind)
	}
	if kind == "playlist" {
		menu.Separator()
		menu.Item(m.L("Remove from playlist")).Danger().OnClick(m.removeSelectedFromPlaylist)
	}
}

func (m *Model) shuffleArtistAlbums(artistID string) {
	m.perform(m.L("Shuffle albums"), func() error {
		m.App.PlaybackManager.ShuffleArtistAlbums(artistID)
		return nil
	})
}

func (m *Model) genreDetailActions(genre string) {
	mygoUI.Row().Style(s.Gap(6), s.Wrap(true), s.Align(s.Center)).Children(func() {
		mygoUI.DynamicOn(m.extras.settingsShuffleMode.Get, func(mode string) {
			label := m.L("Play random")
			if mode == "Albums" {
				label = m.L("Play random albums")
			}
			iconTextButton(iconShuffle, label, func() {
				if mode == "Albums" {
					m.playRandomAlbums(genre)
				} else {
					m.playRandomTracks(genre)
				}
			})
		})
		iconMenuButton(iconMore, m.L("Actions"), func(menu *mygoUI.Menu) {
			menu.Item(m.L("Tracks")).OnClick(func() { m.playRandomTracks(genre) })
			menu.Item(m.L("Albums")).OnClick(func() { m.playRandomAlbums(genre) })
			menu.Item(m.L("Play next")).OnClick(func() { m.playGenreAlbums(genre, backend.InsertNext) })
			menu.Item(m.L("Add to queue")).OnClick(func() { m.playGenreAlbums(genre, backend.Append) })
		})
	})
}

func (m *Model) playGenreAlbums(genre string, mode backend.InsertQueueMode) {
	route := "genre:" + genre
	if m.route.Peek() != route {
		return
	}
	albums := m.filteredAlbums(m.albums)()
	ids := make([]string, len(albums))
	for i, album := range albums {
		ids[i] = album.ID
	}
	m.playMediaIDs("album", ids, false, mode)
}

func (m *Model) toggleCompactHeader(route string) {
	value := !m.extras.compactHeader.Peek()
	m.extras.compactHeader.Set(value)
	kind, _, _ := strings.Cut(route, ":")
	switch kind {
	case "album":
		m.App.Config.AlbumPage.CompactHeader = value
	case "artist":
		m.App.Config.ArtistPage.CompactHeader = value
	case "playlist":
		m.App.Config.PlaylistPage.CompactHeader = value
	}
	m.App.SaveConfigFile()
	m.rememberPageControls(route)
}

func (m *Model) addCurrentToPlaylist(kind, id string) {
	switch kind {
	case "album":
		m.openAlbumPlaylistPicker(id)
	case "artist":
		m.openArtistPlaylistPicker(id)
	case "playlist":
		m.openPlaylistPlaylistPicker(id)
	}
}

func (m *Model) showCurrentInfo(kind string) {
	switch kind {
	case "album":
		if album := m.extras.detailAlbum.Peek(); album != nil {
			m.showAlbumInfo(album)
		}
	case "artist":
		if artist := m.extras.detailArtist.Peek(); artist != nil {
			m.showArtistInfo(artist)
		}
	}
}
