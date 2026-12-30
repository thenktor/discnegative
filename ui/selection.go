package ui

import (
	"fmt"
	"math/rand"

	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func (m *Model) chosenTracks() []*mediaprovider.Track {
	selected := m.extras.trackSelection.PeekKeys()
	wanted := make(map[string]bool, len(selected))
	for _, id := range selected {
		wanted[id] = true
	}
	var tracks []*mediaprovider.Track
	for _, track := range m.tracks.Peek() {
		if wanted[track.ID] {
			tracks = append(tracks, track)
		}
	}
	return tracks
}

func (m *Model) trackSelectionBar() {
	mygoUI.Show(func() bool { return m.extras.trackSelection.Len() > 0 }, func() {
		mygoUI.Row().Style(s.Width(s.Fill), s.Padding(6, 12), s.Gap(4), s.Wrap(true), m.themeBackground("Selection")).Children(func() {
			mygoUI.Button(m.L("Play")).OnClick(func() {
				tracks := m.chosenTracks()
				if len(tracks) > 0 {
					m.playTracksWithShuffle(tracks, tracks[0].ID, false)
				}
			})
			mygoUI.Button(m.L("Shuffle")).OnClick(func() {
				tracks := m.chosenTracks()
				if len(tracks) > 0 {
					m.playTracksWithShuffle(tracks, tracks[0].ID, true)
				}
			})
			mygoUI.Button(m.L("Play next")).OnClick(func() { m.App.PlaybackManager.LoadTracks(m.chosenTracks(), backend.InsertNext, false) })
			mygoUI.Button(m.L("Add to queue")).OnClick(func() { m.App.PlaybackManager.LoadTracks(m.chosenTracks(), backend.Append, false) })
			mygoUI.Button(m.L("Add to playlist") + "…").OnClick(func() { m.openPlaylistPicker(trackIDs(m.chosenTracks())) })
			if !m.extras.settingsDisableFavorites.Peek() {
				mygoUI.Button(m.L("Set favorite")).OnClick(func() { m.setTrackFavorite(m.chosenTracks(), true) })
				mygoUI.Button(m.L("Unset favorite")).OnClick(func() { m.setTrackFavorite(m.chosenTracks(), false) })
			}
			if !m.extras.settingsDisableRatings.Peek() && m.canRate() {
				mygoUI.MenuButton(m.L("Set rating"), func(menu *mygoUI.Menu) {
					for rating := 0; rating <= 5; rating++ {
						rating := rating
						menu.Item(fmt.Sprintf("%d", rating)).OnClick(func() { m.setTrackRating(m.chosenTracks(), rating) })
					}
				})
			}
			mygoUI.Button(m.L("Select all")).OnClick(m.selectAllCurrent)
			mygoUI.Button(m.L("Unselect all")).OnClick(m.unselectAll)
		})
	})
}

func (m *Model) tracksPage() {
	mygoUI.Column().Style(fillStyle, s.MinHeight(0)).Children(func() {
		m.trackSelectionBar()
		m.trackList(m.tracks)
	})
}

func (m *Model) selectionSet(kind string) *mygoUI.Set[string] {
	switch kind {
	case "album":
		return m.extras.albumSelection
	case "artist":
		return m.extras.artistSelection
	default:
		return m.extras.playlistSelection
	}
}

func (m *Model) setMediaFavorites(kind string, ids []string, favorite bool) {
	if len(ids) == 0 {
		return
	}
	params := mediaprovider.RatingFavoriteParameters{}
	if kind == "album" {
		params.AlbumIDs = ids
	} else if kind == "artist" {
		params.ArtistIDs = ids
	} else {
		return
	}
	m.perform(m.L("Set favorite"), func() error {
		return m.App.ServerManager.Server.SetFavorite(params, favorite)
	})
}

func (m *Model) fetchSelectedTracks(kind string, ids []string) ([]*mediaprovider.Track, error) {
	var tracks []*mediaprovider.Track
	server := m.App.ServerManager.GetServer()
	if server == nil {
		return nil, fmt.Errorf("%s", m.L("Not connected"))
	}
	for _, id := range ids {
		switch kind {
		case "album":
			album, err := server.GetAlbum(id)
			if err != nil {
				return nil, err
			}
			tracks = append(tracks, album.Tracks...)
		case "artist":
			artistTracks, err := server.GetArtistTracks(id)
			if err != nil {
				return nil, err
			}
			tracks = append(tracks, artistTracks...)
		case "playlist":
			playlist, err := server.GetPlaylist(id)
			if err != nil {
				return nil, err
			}
			tracks = append(tracks, playlist.Tracks...)
		}
	}
	return tracks, nil
}

func (m *Model) playMediaSelection(kind string, shuffle bool, mode backend.InsertQueueMode) {
	m.playMediaIDs(kind, m.selectionSet(kind).PeekKeys(), shuffle, mode)
}

func (m *Model) playMediaIDs(kind string, ids []string, shuffle bool, mode backend.InsertQueueMode) {
	if len(ids) == 0 {
		return
	}
	m.status.Set(m.L("Loading") + "…")
	go func() {
		tracks, err := m.fetchSelectedTracks(kind, ids)
		m.post(func() {
			m.status.Set("")
			if err != nil {
				m.actionDone(m.L("Play"), err)
				return
			}
			if len(tracks) == 0 {
				m.actionDone(m.L("No tracks found"), nil)
				return
			}
			if mode == backend.Replace {
				m.setReplayGainModeForMedia(kind, shuffle)
				m.App.PlaybackManager.LoadTracksAndPlayAtIdx(tracks, shuffle, 0)
			} else {
				m.App.PlaybackManager.LoadTracks(tracks, mode, false)
			}
			m.actionDone(m.L("Play"), nil)
		})
	}()
}

const maxVisibleTracksPerAction = 250

func (m *Model) playVisibleTracks(shuffle bool) {
	m.playVisibleTracksLimit(shuffle, 0)
}

func (m *Model) playVisibleTracksLimit(shuffle bool, limit int) {
	tracks := m.filteredTracks(m.tracks)()
	if limit > 0 && len(tracks) > limit {
		tracks = tracks[:limit]
	}
	if len(tracks) == 0 {
		return
	}
	m.playTracksWithShuffle(tracks, tracks[0].ID, shuffle)
}

const maxVisibleAlbumsPerAction = 50

func (m *Model) playAllAlbums(shuffle bool) {
	albums := m.filteredAlbums(m.albums)()
	if len(albums) > maxVisibleAlbumsPerAction {
		albums = albums[:maxVisibleAlbumsPerAction]
	}
	if shuffle {
		rand.Shuffle(len(albums), func(i, j int) { albums[i], albums[j] = albums[j], albums[i] })
	}
	ids := make([]string, len(albums))
	for i, album := range albums {
		ids[i] = album.ID
	}
	// The button shuffles album order, not the tracks within the albums.
	m.playMediaIDs("album", ids, false, backend.Replace)
}

func (m *Model) addMediaSelectionToPlaylist(kind string) {
	ids := m.selectionSet(kind).PeekKeys()
	if len(ids) == 0 {
		return
	}
	m.status.Set(m.L("Loading") + "…")
	go func() {
		tracks, err := m.fetchSelectedTracks(kind, ids)
		m.post(func() {
			m.status.Set("")
			if err != nil {
				m.actionDone(m.L("Add to playlist"), err)
				return
			}
			m.openPlaylistPicker(trackIDs(tracks))
		})
	}()
}

func (m *Model) mediaSelectionBar(kind string) {
	set := m.selectionSet(kind)
	mygoUI.Show(func() bool { return set.Len() > 0 }, func() {
		mygoUI.Row().Style(s.Width(s.Fill), s.Padding(6, 12), s.Gap(4), s.Wrap(true), m.themeBackground("Selection")).Children(func() {
			mygoUI.Button(m.L("Play")).OnClick(func() { m.playMediaSelection(kind, false, backend.Replace) })
			mygoUI.Button(m.L("Shuffle")).OnClick(func() { m.playMediaSelection(kind, true, backend.Replace) })
			mygoUI.Button(m.L("Play next")).OnClick(func() { m.playMediaSelection(kind, false, backend.InsertNext) })
			mygoUI.Button(m.L("Add to queue")).OnClick(func() { m.playMediaSelection(kind, false, backend.Append) })
			mygoUI.Button(m.L("Add to playlist") + "…").OnClick(func() { m.addMediaSelectionToPlaylist(kind) })
			if kind != "playlist" && !m.extras.settingsDisableFavorites.Peek() {
				mygoUI.Button(m.L("Set favorite")).OnClick(func() { m.setMediaFavorites(kind, set.PeekKeys(), true) })
				mygoUI.Button(m.L("Unset favorite")).OnClick(func() { m.setMediaFavorites(kind, set.PeekKeys(), false) })
			}
			mygoUI.Button(m.L("Select all")).OnClick(m.selectAllCurrent)
			mygoUI.Button(m.L("Unselect all")).OnClick(m.unselectAll)
		})
	})
}

func (m *Model) albumsPage() {
	mygoUI.Column().Style(fillStyle, s.MinHeight(0)).Children(func() {
		m.mediaSelectionBar("album")
		m.albumCollection(m.albums)
	})
}

func (m *Model) artistsPage() {
	mygoUI.Column().Style(fillStyle, s.MinHeight(0)).Children(func() {
		m.mediaSelectionBar("artist")
		m.collectionState(func() bool { return len(m.filteredArtists()()) > 0 }, m.L("No artists found"), func() {
			m.artistGrid()
		})
	})
}
