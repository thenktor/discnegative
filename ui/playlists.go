package ui

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func (m *Model) ensurePlaylists() {
	if len(m.playlists.Peek()) > 0 {
		return
	}
	m.status.Set(m.L("Loading") + "…")
	go func() {
		playlists, err := m.App.ServerManager.Server.GetPlaylists()
		m.post(func() {
			m.status.Set("")
			if err != nil {
				m.actionDone(m.L("Playlists"), err)
				return
			}
			m.playlists.Set(playlists)
		})
	}()
}

func (m *Model) openPlaylistPicker(ids []string) {
	if len(ids) == 0 {
		return
	}
	m.extras.playlistTrackIDs = append(m.extras.playlistTrackIDs[:0], ids...)
	m.extras.playlistPickerQuery.Set("")
	m.extras.playlistPickerSelected.Set(m.App.Config.Application.DefaultPlaylistID)
	m.extras.playlistPickerSkip.Set(m.App.Config.Application.AddToPlaylistSkipDuplicates)
	m.extras.playlistPickerOpen.Set(true)
	m.ensurePlaylists()
}

func (m *Model) openAlbumPlaylistPicker(albumID string) {
	m.status.Set(m.L("Loading") + "…")
	go func() {
		album, err := m.App.ServerManager.Server.GetAlbum(albumID)
		m.post(func() {
			m.status.Set("")
			if err != nil {
				m.actionDone(m.L("Add to playlist"), err)
				return
			}
			m.openPlaylistPicker(trackIDs(album.Tracks))
		})
	}()
}

func (m *Model) openArtistPlaylistPicker(artistID string) {
	m.status.Set(m.L("Loading") + "…")
	go func() {
		tracks, err := m.App.ServerManager.Server.GetArtistTracks(artistID)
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

func (m *Model) openPlaylistPlaylistPicker(playlistID string) {
	m.status.Set(m.L("Loading") + "…")
	go func() {
		playlist, err := m.App.ServerManager.Server.GetPlaylist(playlistID)
		m.post(func() {
			m.status.Set("")
			if err != nil {
				m.actionDone(m.L("Add to playlist"), err)
				return
			}
			m.openPlaylistPicker(trackIDs(playlist.Tracks))
		})
	}()
}

func (m *Model) loggedInUser() string {
	if m.App == nil || m.App.ServerManager == nil {
		return ""
	}
	return m.App.ServerManager.LoggedInUser
}

func (m *Model) canEditPlaylist(playlist *mediaprovider.Playlist) bool {
	user := m.loggedInUser()
	return playlist != nil && user != "" && playlist.Owner == user
}

func (m *Model) playlistOwnerError() error {
	return fmt.Errorf("%s", m.L("Not authorized"))
}

func (m *Model) newPlaylist() {
	m.extras.playlistEditOwner.Set(m.loggedInUser())
	m.extras.playlistEditID.Set("")
	m.extras.playlistName.Set("")
	m.extras.playlistDescription.Set("")
	m.extras.playlistPublic.Set(false)
	m.extras.playlistEditOpen.Set(true)
}

func (m *Model) editPlaylist(playlist *mediaprovider.Playlist) {
	if !m.canEditPlaylist(playlist) {
		m.actionDone(m.L("Edit Playlist"), m.playlistOwnerError())
		return
	}
	m.extras.playlistEditOwner.Set(playlist.Owner)
	m.extras.playlistEditID.Set(playlist.ID)
	m.extras.playlistName.Set(playlist.Name)
	m.extras.playlistDescription.Set(playlist.Description)
	m.extras.playlistPublic.Set(playlist.Public)
	m.extras.playlistEditOpen.Set(true)
}

func (m *Model) editPlaylistByID(id string) {
	m.status.Set(m.L("Loading") + "…")
	go func() {
		playlist, err := m.App.ServerManager.Server.GetPlaylist(id)
		m.post(func() {
			m.status.Set("")
			if err != nil {
				m.actionDone(m.L("Edit Playlist"), err)
				return
			}
			m.editPlaylist(&playlist.Playlist)
		})
	}()
}

func (m *Model) savePlaylist() {
	name := strings.TrimSpace(m.extras.playlistName.Peek())
	if name == "" {
		m.actionDone(m.L("Edit Playlist"), fmt.Errorf("%s", m.L("Name is required")))
		return
	}
	id := m.extras.playlistEditID.Peek()
	if id != "" && (m.loggedInUser() == "" || m.extras.playlistEditOwner.Peek() != m.loggedInUser()) {
		m.actionDone(m.L("Edit Playlist"), m.playlistOwnerError())
		return
	}
	description := m.extras.playlistDescription.Peek()
	public := m.extras.playlistPublic.Peek()
	m.performWithCallback(m.L("Save"), func() error {
		if id == "" {
			return m.App.ServerManager.Server.CreatePlaylist(name, description, public)
		}
		return m.App.ServerManager.Server.EditPlaylist(id, name, description, public)
	}, func() { m.extras.playlistEditOpen.Set(false) })
}

func (m *Model) confirmDeletePlaylist(playlist *mediaprovider.Playlist) {
	if !m.canEditPlaylist(playlist) {
		m.actionDone(m.L("Delete Playlist"), m.playlistOwnerError())
		return
	}
	m.extras.playlistEditOwner.Set(playlist.Owner)
	m.extras.playlistEditID.Set(playlist.ID)
	m.extras.playlistName.Set(playlist.Name)
	m.extras.playlistEditOpen.Set(false)
	m.extras.playlistDeleteOpen.Set(true)
}

func (m *Model) deletePlaylistConfirmed() {
	id := m.extras.playlistEditID.Peek()
	if m.loggedInUser() == "" || m.extras.playlistEditOwner.Peek() != m.loggedInUser() {
		m.actionDone(m.L("Delete Playlist"), m.playlistOwnerError())
		return
	}
	m.performWithCallback(m.L("Delete Playlist"), func() error {
		return m.App.ServerManager.Server.DeletePlaylist(id)
	}, func() {
		m.extras.playlistDeleteOpen.Set(false)
		if m.route.Peek() == "playlist:"+id {
			m.navigate(routePlaylists)
		}
	})
}

func (m *Model) filteredPickerPlaylists() func() []*mediaprovider.Playlist {
	return func() []*mediaprovider.Playlist {
		query := strings.ToLower(strings.TrimSpace(m.extras.playlistPickerQuery.Get()))
		user := m.loggedInUser()
		if user == "" {
			return nil
		}
		var filtered []*mediaprovider.Playlist
		for _, playlist := range m.playlists.Get() {
			if playlist.Owner == user && (query == "" || strings.Contains(strings.ToLower(playlist.Name), query)) {
				filtered = append(filtered, playlist)
			}
		}
		return filtered
	}
}

func (m *Model) confirmPlaylistPicker(createNew bool) {
	ids := append([]string(nil), m.extras.playlistTrackIDs...)
	if len(ids) == 0 {
		return
	}
	if createNew {
		name := strings.TrimSpace(m.extras.playlistPickerQuery.Peek())
		if name == "" {
			return
		}
		m.performWithCallback(m.L("Create new playlist"), func() error {
			return m.App.ServerManager.Server.CreatePlaylistWithTracks(name, ids)
		}, func() { m.extras.playlistPickerOpen.Set(false) })
		return
	}

	id := m.extras.playlistPickerSelected.Peek()
	if id == "" {
		return
	}
	skip := m.extras.playlistPickerSkip.Peek()
	m.App.Config.Application.DefaultPlaylistID = id
	m.App.Config.Application.AddToPlaylistSkipDuplicates = skip
	m.App.SaveConfigFile()
	m.status.Set(m.L("Add to playlist") + "…")
	go func() {
		added := ids
		var err error
		if skip {
			var playlist *mediaprovider.PlaylistWithTracks
			playlist, err = m.App.ServerManager.Server.GetPlaylist(id)
			if err == nil {
				existing := make(map[string]bool, len(playlist.Tracks))
				for _, track := range playlist.Tracks {
					existing[track.ID] = true
				}
				added = nil
				for _, trackID := range ids {
					if !existing[trackID] {
						added = append(added, trackID)
					}
				}
			}
		}
		if err == nil && len(added) > 0 {
			err = m.App.ServerManager.Server.AddPlaylistTracks(id, added)
		}
		m.post(func() {
			m.status.Set("")
			m.actionDone(m.searchCountLabel("track", len(added)), err)
			if err == nil {
				m.extras.playlistPickerOpen.Set(false)
				m.refresh()
			}
		})
	}()
}

func (m *Model) removeSelectedFromPlaylist() {
	kind, id, _ := strings.Cut(m.route.Peek(), ":")
	if kind != "playlist" {
		return
	}
	selected := m.extras.trackSelection.PeekKeys()
	wanted := make(map[string]bool, len(selected))
	for _, trackID := range selected {
		wanted[trackID] = true
	}
	var indexes []int
	for i, track := range m.tracks.Peek() {
		if wanted[track.ID] {
			indexes = append(indexes, i)
		}
	}
	if len(indexes) == 0 {
		return
	}
	m.perform(m.L("Remove from playlist"), func() error {
		return m.App.ServerManager.Server.RemovePlaylistTracks(id, indexes)
	})
	m.extras.trackSelection.Clear()
}

func (m *Model) reorderPlaylist(rows []int, to int) {
	kind, id, _ := strings.Cut(m.route.Peek(), ":")
	if kind != "playlist" {
		return
	}
	tracks := m.tracks.Peek()
	moved := mygoUI.MoveItems(tracks, rows, to)
	m.tracks.Set(moved)
	m.perform(m.L("Save"), func() error {
		return m.App.ServerManager.Server.ReplacePlaylistTracks(id, trackIDs(moved))
	})
}

func (m *Model) playlistDialogs() {
	m.playlistEditDialog()
	m.playlistPickerDialog()
	mygoUI.AlertDialog(m.extras.playlistDeleteOpen,
		m.L("Confirm Delete Playlist"), m.extras.playlistName.Peek(),
		mygoUI.AlertButton{Label: m.L("Cancel")},
		mygoUI.AlertButton{Label: m.L("Delete Playlist"), Destructive: true, OnClick: m.deletePlaylistConfirmed},
	)
}

func (m *Model) playlistEditDialog() {
	mygoUI.Dialog(m.extras.playlistEditOpen, func(panel mygoUI.Element) {
		panel.Label(m.L("Edit Playlist")).Style(s.Width(480), s.Padding(20))
		canPublic := m.App.ServerManager.Server != nil && m.App.ServerManager.Server.CanMakePublicPlaylist()
		mygoUI.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			mygoUI.Text(func() string {
				if m.extras.playlistEditID.Get() == "" {
					return m.L("New Playlist")
				}
				return m.L("Edit Playlist")
			}).Style(s.FontSize(22), s.FontWeight(s.Bold))
			mygoUI.TextInput(m.extras.playlistName).Label(m.L("Name")).Placeholder(m.L("Name")).Style(s.Width(s.Fill))
			mygoUI.TextArea(m.extras.playlistDescription).Placeholder(m.L("Description")).Lines(2, 5).Label(m.L("Description")).Style(s.Width(s.Fill), s.MinHeight(70))
			mygoUI.Checkbox(m.extras.playlistPublic, m.L("Public")).Disabled(!canPublic)
			mygoUI.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
				mygoUI.Show(func() bool {
					return m.extras.playlistEditID.Get() != "" && m.extras.playlistEditOwner.Get() != "" && m.extras.playlistEditOwner.Get() == m.loggedInUser()
				}, func() {
					mygoUI.Button(m.L("Delete Playlist")).OnClick(func() {
						m.extras.playlistDeleteOpen.Set(true)
						m.extras.playlistEditOpen.Set(false)
					})
				})
				mygoUI.Spacer()
				mygoUI.Button(m.L("Cancel")).OnClick(func() { m.extras.playlistEditOpen.Set(false) })
				mygoUI.PrimaryButton(m.L("Save")).Disabled(func() bool {
					if strings.TrimSpace(m.extras.playlistName.Get()) == "" {
						return true
					}
					return m.extras.playlistEditID.Get() != "" && (m.extras.playlistEditOwner.Get() == "" || m.extras.playlistEditOwner.Get() != m.loggedInUser())
				}).OnClick(m.savePlaylist)
			})
		})
	})
}

func (m *Model) playlistPickerDialog() {
	mygoUI.Dialog(m.extras.playlistPickerOpen, func(panel mygoUI.Element) {
		panel.Label(m.L("Add to playlist")).Style(s.Width(560), s.MaxWidth(560), s.Padding(20))
		mygoUI.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			mygoUI.Text(m.L("Add to playlist")).Style(s.FontSize(22), s.FontWeight(s.Bold))
			mygoUI.TextInput(m.extras.playlistPickerQuery).Label(m.L("Search playlists or new playlist name")).
				Placeholder(m.L("Search playlists or new playlist name")).Style(s.Width(s.Fill))
			mygoUI.List(m.filteredPickerPlaylists(), func(playlist *mediaprovider.Playlist) string { return playlist.ID },
				func(playlist *mediaprovider.Playlist, _ mygoUI.ListRow) {
					mygoUI.Row().Style(rowStyle).Children(func() {
						mygoUI.Text(playlist.Name).Style(s.Grow(1), s.SingleLine(true))
						mygoUI.Text(m.searchCountLabel("track", playlist.TrackCount)).Style(mutedStyle)
					})
				}).RowHeight(44).Select(m.extras.playlistPickerSelected).
				OnActivate(func(*mediaprovider.Playlist) { m.confirmPlaylistPicker(false) }).
				Label(m.L("Playlists")).Style(s.Width(s.Fill), s.Height(280), scrollbarReserveStyle)
			mygoUI.Checkbox(m.extras.playlistPickerSkip, m.L("Skip duplicates"))
			mygoUI.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.Wrap(true)).Children(func() {
				mygoUI.Button(m.L("Cancel")).OnClick(func() { m.extras.playlistPickerOpen.Set(false) })
				mygoUI.Button(m.L("Create new playlist")).Disabled(func() bool {
					return strings.TrimSpace(m.extras.playlistPickerQuery.Get()) == ""
				}).OnClick(func() { m.confirmPlaylistPicker(true) })
				mygoUI.PrimaryButton(m.L("Add to playlist")).Disabled(func() bool {
					return m.extras.playlistPickerSelected.Get() == ""
				}).OnClick(func() { m.confirmPlaylistPicker(false) })
			})
		})
	})
}
