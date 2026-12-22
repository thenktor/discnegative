package ui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func (m *Model) actionDone(action string, err error) {
	if m.ctx == nil {
		if err != nil {
			m.errorText.Set(err.Error())
		}
		return
	}
	if err != nil {
		m.errorText.Set(err.Error())
		m.ctx.AddToast(mygoUI.Toast{ID: "action-error", Title: action, Description: err.Error(), Type: "error"})
		return
	}
	m.errorText.Set("")
	m.ctx.AddToast(mygoUI.Toast{ID: action, Title: action})
}

// perform runs a backend action off the main thread and refreshes the
// current page after applying its result on the main thread.
func (m *Model) perform(action string, fn func() error) {
	m.performWithCallback(action, fn, nil)
}

func (m *Model) performWithCallback(action string, fn func() error, success func()) {
	m.status.Set(action + "…")
	go func() {
		err := fn()
		m.post(func() {
			m.status.Set("")
			m.actionDone(action, err)
			if err == nil {
				if success != nil {
					success()
				}
				m.setNowPlaying(m.App.PlaybackManager.NowPlaying())
				m.refresh()
			}
		})
	}()
}

func (m *Model) playTracksWithShuffle(tracks []*mediaprovider.Track, trackID string, shuffle bool) {
	if len(tracks) == 0 {
		return
	}
	index := 0
	for i, track := range tracks {
		if track.ID == trackID {
			index = i
			break
		}
	}
	m.App.PlaybackManager.LoadTracksAndPlayAtIdx(tracks, shuffle, index)
}

func (m *Model) selectedTracks(fallback *mediaprovider.Track) []*mediaprovider.Track {
	selected := m.extras.trackSelection.PeekKeys()
	if len(selected) == 0 {
		return []*mediaprovider.Track{fallback}
	}
	wanted := make(map[string]bool, len(selected))
	for _, id := range selected {
		wanted[id] = true
	}
	var tracks []*mediaprovider.Track
	for _, track := range m.tracks.Peek() {
		if wanted[track.ID] {
			tracks = append(tracks, track)
			delete(wanted, track.ID)
		}
	}
	if wanted[fallback.ID] {
		tracks = append(tracks, fallback)
	}
	if len(tracks) == 0 {
		return []*mediaprovider.Track{fallback}
	}
	return tracks
}

func trackIDs(tracks []*mediaprovider.Track) []string {
	ids := make([]string, len(tracks))
	for i, track := range tracks {
		ids[i] = track.ID
	}
	return ids
}

func (m *Model) setTrackFavorite(tracks []*mediaprovider.Track, favorite bool) {
	ids := trackIDs(tracks)
	m.perform(fmt.Sprintf("%s (%d)", m.L("Set favorite"), len(ids)), func() error {
		return m.App.ServerManager.Server.SetFavorite(mediaprovider.RatingFavoriteParameters{TrackIDs: ids}, favorite)
	})
	for _, id := range ids {
		m.App.PlaybackManager.OnTrackFavoriteStatusChanged(id, favorite)
	}
}

func (m *Model) setMediaFavorite(kind, id string, favorite bool) {
	params := mediaprovider.RatingFavoriteParameters{}
	switch kind {
	case "album":
		params.AlbumIDs = []string{id}
	case "artist":
		params.ArtistIDs = []string{id}
	default:
		return
	}
	m.perform(m.L("Set favorite"), func() error {
		return m.App.ServerManager.Server.SetFavorite(params, favorite)
	})
}

func (m *Model) setTrackRating(tracks []*mediaprovider.Track, rating int) {
	provider, ok := m.App.ServerManager.Server.(mediaprovider.SupportsRating)
	if !ok {
		m.actionDone(m.L("Ratings are not supported"), fmt.Errorf("%s", m.L("Ratings are not supported")))
		return
	}
	ids := trackIDs(tracks)
	m.perform(fmt.Sprintf("%s: %d", m.L("Set rating"), rating), func() error {
		return provider.SetRating(mediaprovider.RatingFavoriteParameters{TrackIDs: ids}, rating)
	})
	for _, id := range ids {
		m.App.PlaybackManager.OnTrackRatingChanged(id, rating)
	}
}

func (m *Model) showShare(id string) {
	provider, ok := m.App.ServerManager.Server.(mediaprovider.SupportsSharing)
	if !ok {
		m.actionDone(m.L("Share"), fmt.Errorf("%s", m.L("Sharing is not supported")))
		return
	}
	m.status.Set(m.L("Share") + "…")
	go func() {
		u, err := provider.CreateShareURL(id)
		m.post(func() {
			m.status.Set("")
			if err != nil {
				m.actionDone(m.L("Share"), err)
				return
			}
			m.extras.shareURL.Set(u.String())
			m.extras.shareOpen.Set(true)
		})
	}()
}

func (m *Model) playSongRadio(track *mediaprovider.Track) {
	m.perform(m.L("Play song radio"), func() error {
		tracks, err := m.App.ServerManager.Server.GetSongRadio(track.ID, backend.RadioTrackCount)
		if err != nil {
			return err
		}
		queue := []*mediaprovider.Track{track}
		for _, candidate := range tracks {
			if candidate.ID != track.ID {
				queue = append(queue, candidate)
			}
		}
		m.App.PlaybackManager.LoadTracks(queue, backend.Replace, false)
		m.App.PlaybackManager.PlayFromBeginning()
		return nil
	})
}

func (m *Model) playArtistRadio(artistID string) {
	m.perform(m.L("Play Artist Radio"), func() error {
		tracks, err := m.App.ServerManager.Server.GetSimilarTracks(artistID, backend.RadioTrackCount)
		if err != nil {
			return err
		}
		if len(tracks) == 0 {
			return fmt.Errorf("%s", m.L("No tracks found"))
		}
		m.App.PlaybackManager.LoadTracks(tracks, backend.Replace, false)
		m.App.PlaybackManager.PlayFromBeginning()
		return nil
	})
}

func (m *Model) playRandomTracks(genre string) {
	m.perform(m.L("Play random"), func() error { return m.App.PlaybackManager.PlayRandomSongs(genre) })
}

func (m *Model) playRandomAlbums(genre string) {
	m.perform(m.L("Play random"), func() error { return m.App.PlaybackManager.PlayRandomAlbums(genre) })
}

func (m *Model) trackMenu(menu *mygoUI.Menu, track *mediaprovider.Track) {
	tracks := m.selectedTracks(track)
	menu.Item(m.L("Play")).OnClick(func() { m.playTracksWithShuffle(tracks, track.ID, false) })
	menu.Item(m.L("Shuffle")).OnClick(func() { m.playTracksWithShuffle(tracks, track.ID, true) })
	menu.Item(m.L("Play next")).OnClick(func() { m.App.PlaybackManager.LoadTracks(tracks, backend.InsertNext, false) })
	menu.Item(m.L("Add to queue")).OnClick(func() { m.App.PlaybackManager.LoadTracks(tracks, backend.Append, false) })
	menu.Item(m.L("Play song radio")).OnClick(func() { m.playSongRadio(track) })
	menu.Separator()
	menu.Item(m.L("Add to playlist") + "…").OnClick(func() { m.openPlaylistPicker(trackIDs(tracks)) })
	menu.Item(m.L("Show info") + "…").OnClick(func() { m.showTrackInfo(track) })
	menu.Item(m.L("Share") + "…").OnClick(func() { m.showShare(track.ID) })
	menu.Separator()
	if !m.extras.settingsDisableFavorites.Peek() {
		menu.Item(m.L("Set favorite")).OnClick(func() { m.setTrackFavorite(tracks, true) })
		menu.Item(m.L("Unset favorite")).OnClick(func() { m.setTrackFavorite(tracks, false) })
	}
	if !m.extras.settingsDisableRatings.Peek() {
		menu.Submenu(m.L("Set rating"), func(sub *mygoUI.Menu) {
			for rating := 0; rating <= 5; rating++ {
				rating := rating
				label := strconv.Itoa(rating)
				if rating == 0 {
					label = m.L("none")
				}
				sub.Item(label).OnClick(func() { m.setTrackRating(tracks, rating) })
			}
		})
	}
	if len(track.ArtistIDs) > 0 {
		menu.Separator()
		menu.Item(m.L("Artist") + ": " + strings.Join(track.ArtistNames, ", ")).OnClick(func() { m.navigate("artist:" + track.ArtistIDs[0]) })
	}
	if track.AlbumID != "" {
		menu.Item(m.L("Album") + ": " + track.Album).OnClick(func() { m.navigate("album:" + track.AlbumID) })
	}
}

func (m *Model) albumMenu(menu *mygoUI.Menu, album *mediaprovider.Album) {
	menu.Item(m.L("Play")).OnClick(func() { m.playAlbum(album.ID) })
	menu.Item(m.L("Shuffle")).OnClick(func() {
		m.perform(m.L("Shuffle"), func() error { return m.App.PlaybackManager.PlayAlbum(album.ID, 0, true) })
	})
	menu.Item(m.L("Play next")).OnClick(func() {
		m.perform(m.L("Play next"), func() error { return m.App.PlaybackManager.LoadAlbum(album.ID, backend.InsertNext, false) })
	})
	menu.Item(m.L("Add to queue")).OnClick(func() {
		m.perform(m.L("Add to queue"), func() error { return m.App.PlaybackManager.LoadAlbum(album.ID, backend.Append, false) })
	})
	menu.Separator()
	menu.Item(m.L("Add to playlist") + "…").OnClick(func() { m.openAlbumPlaylistPicker(album.ID) })
	menu.Item(m.L("Show info") + "…").OnClick(func() { m.showAlbumInfo(album) })
	menu.Item(m.L("Share") + "…").OnClick(func() { m.showShare(album.ID) })
	if !m.extras.settingsDisableFavorites.Peek() {
		menu.Separator()
		menu.Item(m.L("Set favorite")).OnClick(func() { m.setMediaFavorite("album", album.ID, true) })
		menu.Item(m.L("Unset favorite")).OnClick(func() { m.setMediaFavorite("album", album.ID, false) })
	}
}

func (m *Model) artistMenu(menu *mygoUI.Menu, artist *mediaprovider.Artist) {
	menu.Item(m.L("Play Discography")).OnClick(func() { m.playArtist(artist.ID, false) })
	menu.Item(m.L("Shuffle")).OnClick(func() { m.playArtist(artist.ID, true) })
	menu.Item(m.L("Play Artist Radio")).OnClick(func() { m.playArtistRadio(artist.ID) })
	menu.Item(m.L("Play next")).OnClick(func() { m.enqueueArtist(artist.ID, backend.InsertNext) })
	menu.Item(m.L("Add to queue")).OnClick(func() { m.enqueueArtist(artist.ID, backend.Append) })
	menu.Separator()
	menu.Item(m.L("Add to playlist") + "…").OnClick(func() { m.openArtistPlaylistPicker(artist.ID) })
	menu.Item(m.L("Show info") + "…").OnClick(func() { m.showArtistInfo(artist) })
	menu.Item(m.L("Share") + "…").OnClick(func() { m.showShare(artist.ID) })
	if !m.extras.settingsDisableFavorites.Peek() {
		menu.Separator()
		menu.Item(m.L("Set favorite")).OnClick(func() { m.setMediaFavorite("artist", artist.ID, true) })
		menu.Item(m.L("Unset favorite")).OnClick(func() { m.setMediaFavorite("artist", artist.ID, false) })
	}
}

func (m *Model) playlistMenu(menu *mygoUI.Menu, playlist *mediaprovider.Playlist) {
	menu.Item(m.L("Play")).OnClick(func() { m.playPlaylist(playlist.ID) })
	menu.Item(m.L("Shuffle")).OnClick(func() {
		m.perform(m.L("Shuffle"), func() error { return m.App.PlaybackManager.PlayPlaylist(playlist.ID, 0, true) })
	})
	menu.Item(m.L("Play next")).OnClick(func() {
		m.perform(m.L("Play next"), func() error { return m.App.PlaybackManager.LoadPlaylist(playlist.ID, backend.InsertNext, false) })
	})
	menu.Item(m.L("Add to queue")).OnClick(func() {
		m.perform(m.L("Add to queue"), func() error { return m.App.PlaybackManager.LoadPlaylist(playlist.ID, backend.Append, false) })
	})
	menu.Separator()
	menu.Item(m.L("Add to playlist") + "…").OnClick(func() { m.openPlaylistPlaylistPicker(playlist.ID) })
	menu.Item(m.L("Edit")).OnClick(func() { m.editPlaylist(playlist) })
	menu.Item(m.L("Share") + "…").OnClick(func() { m.showShare(playlist.ID) })
	menu.Separator()
	menu.Item(m.L("Delete Playlist")).Danger().OnClick(func() { m.confirmDeletePlaylist(playlist) })
}

func (m *Model) searchResultMenu(menu *mygoUI.Menu, result *mediaprovider.SearchResult) {
	switch item := result.Item.(type) {
	case *mediaprovider.Track:
		m.trackMenu(menu, item)
	case *mediaprovider.Album:
		m.albumMenu(menu, item)
	case *mediaprovider.Artist:
		m.artistMenu(menu, item)
	case *mediaprovider.Playlist:
		m.playlistMenu(menu, item)
	case *mediaprovider.Genre:
		m.genreMenu(menu, item)
	case *mediaprovider.RadioStation:
		m.radioMenu(menu, item)
	default:
		menu.Item(m.L("Play")).OnClick(func() { m.openSearchResult(result) })
		menu.Item(m.L("Share") + "…").OnClick(func() { m.showShare(result.ID) })
	}
}

func (m *Model) genreMenu(menu *mygoUI.Menu, genre *mediaprovider.Genre) {
	menu.Item(m.L("Open")).OnClick(func() { m.navigate("genre:" + genre.Name) })
	menu.Item(m.L("Play random") + " – " + m.L("Tracks")).OnClick(func() { m.playRandomTracks(genre.Name) })
	menu.Item(m.L("Play random") + " – " + m.L("Albums")).OnClick(func() { m.playRandomAlbums(genre.Name) })
}

func (m *Model) radioMenu(menu *mygoUI.Menu, station *mediaprovider.RadioStation) {
	menu.Item(m.L("Play")).OnClick(func() { m.App.PlaybackManager.PlayRadioStation(station) })
	menu.Item(m.L("Play next")).OnClick(func() { m.App.PlaybackManager.LoadRadioStation(station, backend.InsertNext) })
	menu.Item(m.L("Add to queue")).OnClick(func() { m.App.PlaybackManager.LoadRadioStation(station, backend.Append) })
	if station.HomePageURL != "" {
		menu.Separator()
		menu.Item(m.L("Open URL")).OnClick(func() { m.openExternal(station.HomePageURL) })
	}
}

func (m *Model) playArtist(artistID string, shuffle bool) {
	m.perform(m.L("Play Discography"), func() error {
		tracks, err := m.App.ServerManager.Server.GetArtistTracks(artistID)
		if err != nil {
			return err
		}
		m.App.PlaybackManager.LoadTracksAndPlayAtIdx(tracks, shuffle, 0)
		return nil
	})
}

func (m *Model) enqueueArtist(artistID string, mode backend.InsertQueueMode) {
	m.perform(m.L("Add to queue"), func() error {
		tracks, err := m.App.ServerManager.Server.GetArtistTracks(artistID)
		if err != nil {
			return err
		}
		m.App.PlaybackManager.LoadTracks(tracks, mode, false)
		return nil
	})
}

func (m *Model) updateRelated() {
	m.extras.relatedGeneration++
	generation := m.extras.relatedGeneration
	item := m.nowPlaying.Peek()
	if item == nil {
		m.relatedLoad.Set(false)
		m.extras.related.Set(nil)
		return
	}
	meta := item.Metadata()
	m.relatedLoad.Set(true)
	go func() {
		var tracks []*mediaprovider.Track
		var err error
		server := m.App.ServerManager.GetServer()
		if server == nil {
			err = fmt.Errorf("%s", m.L("Not connected"))
		} else if track, ok := item.(*mediaprovider.Track); ok {
			tracks, err = server.GetSongRadio(track.ID, 30)
		} else if len(meta.ArtistIDs) > 0 {
			tracks, err = server.GetSimilarTracks(meta.ArtistIDs[0], 30)
		}
		m.post(func() {
			if generation != m.extras.relatedGeneration {
				return
			}
			m.relatedLoad.Set(false)
			if err != nil {
				m.actionDone(m.L("Related tracks"), err)
				return
			}
			items := make([]mediaprovider.MediaItem, 0, len(tracks))
			for _, track := range tracks {
				if track.ID != meta.ID {
					items = append(items, track)
				}
			}
			m.extras.related.Set(items)
		})
	}()
}

func (m *Model) replaceQueueWithRelated() {
	current := m.nowPlaying.Peek()
	if current == nil {
		return
	}
	related := m.extras.related.Peek()
	queue := make([]mediaprovider.MediaItem, 0, len(related)+1)
	queue = append(queue, current)
	id := current.Metadata().ID
	for _, item := range related {
		if item.Metadata().ID != id {
			queue = append(queue, item)
		}
	}
	m.App.PlaybackManager.UpdatePlayQueue(queue)
	m.actionDone(m.L("Queue updated"), nil)
}

func (m *Model) toggleEndless() {
	value := !m.extras.endless.Peek()
	m.extras.endless.Set(value)
	m.App.PlaybackManager.SetEndlessPlay(value)
	m.App.Config.Playback.EndlessPlay = value
	m.App.SaveConfigFile()
}

func (m *Model) toggleMute() {
	volume := m.volume.Peek()
	if volume > 0 {
		m.extras.lastVolume.Set(volume)
		m.App.PlaybackManager.SetVolume(0)
	} else {
		m.App.PlaybackManager.SetVolume(int(m.extras.lastVolume.Peek()))
	}
}

func (m *Model) adjustVolume(delta int) {
	volume := m.App.PlaybackManager.Volume() + delta
	if volume < 0 {
		volume = 0
	}
	if volume > 100 {
		volume = 100
	}
	m.App.PlaybackManager.SetVolume(volume)
}

func (m *Model) openExternal(rawURL string) {
	if rawURL == "" {
		return
	}
	if err := mygo.Shell.OpenExternal(rawURL); err != nil {
		m.actionDone(m.L("Open URL"), err)
	}
}
