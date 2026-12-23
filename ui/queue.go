package ui

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func (m *Model) selectedQueueItems() []queueItem {
	selected := m.extras.queueSelection.PeekKeys()
	if len(selected) == 0 {
		return nil
	}
	wanted := make(map[int]bool, len(selected))
	for _, index := range selected {
		wanted[index] = true
	}
	var items []queueItem
	for _, item := range m.queue.Peek() {
		if wanted[item.Index] {
			items = append(items, item)
		}
	}
	return items
}

func mediaItems(items []queueItem) []mediaprovider.MediaItem {
	out := make([]mediaprovider.MediaItem, len(items))
	for i, item := range items {
		out[i] = item.Item
	}
	return out
}

func (m *Model) reorderQueue(rows []int, to int) {
	moved := mygoUI.MoveItems(m.queue.Peek(), rows, to)
	m.App.PlaybackManager.UpdatePlayQueue(mediaItems(moved))
	m.extras.queueSelection.Clear()
}

func (m *Model) removeSelectedQueue() {
	items := m.selectedQueueItems()
	if len(items) == 0 {
		return
	}
	indexes := make([]int, len(items))
	for i, item := range items {
		indexes[i] = item.Index
	}
	m.App.PlaybackManager.RemoveTracksFromQueue(indexes)
	m.extras.queueSelection.Clear()
}

func (m *Model) scrollToCurrentQueue() {
	item := m.nowPlaying.Peek()
	if item == nil {
		return
	}
	id := item.Metadata().ID
	for i, candidate := range m.queue.Peek() {
		if candidate.Item.Metadata().ID == id {
			m.selectedQueue.Set(i)
			if m.extras.queueListElement != nil {
				m.extras.queueListElement.ScrollTo(i, s.Center)
			}
			return
		}
	}
}

func (m *Model) selectAllTracks() {
	tracks := m.tracks.Peek()
	ids := make([]string, len(tracks))
	for i, track := range tracks {
		ids[i] = track.ID
	}
	m.extras.trackSelection.Replace(ids...)
}

func (m *Model) selectAllCurrent() {
	if m.route.Peek() == routeNowPlaying && m.detailTab.Peek() == 1 {
		m.selectAllRelated()
		return
	}
	kind, _, _ := strings.Cut(m.route.Peek(), ":")
	switch kind {
	case routeTracks, "album", "artist", "playlist":
		m.selectAllTracks()
	case routeFavorites:
		if m.detailTab.Peek() == 2 {
			m.selectAllTracks()
		}
	case routeAlbums, "genre":
		albums := m.albums.Peek()
		ids := make([]string, len(albums))
		for i, album := range albums {
			ids[i] = album.ID
		}
		m.extras.albumSelection.Replace(ids...)
	case routeArtists:
		artists := m.artists.Peek()
		ids := make([]string, len(artists))
		for i, artist := range artists {
			ids[i] = artist.ID
		}
		m.extras.artistSelection.Replace(ids...)
	case routePlaylists:
		playlists := m.playlists.Peek()
		ids := make([]string, len(playlists))
		for i, playlist := range playlists {
			ids[i] = playlist.ID
		}
		m.extras.playlistSelection.Replace(ids...)
	default:
		m.selectAllQueue()
	}
}

func (m *Model) selectAllQueue() {
	queue := m.queue.Peek()
	indexes := make([]int, len(queue))
	for i := range queue {
		indexes[i] = i
	}
	m.extras.queueSelection.Replace(indexes...)
}

func (m *Model) unselectAll() {
	m.extras.relatedSelection.Clear()
	m.extras.trackSelection.Clear()
	m.extras.albumSelection.Clear()
	m.extras.artistSelection.Clear()
	m.extras.playlistSelection.Clear()
	m.extras.queueSelection.Clear()
}

func (m *Model) queueHeader() {
	mygoUI.Row().Style(s.Width(s.Fill), s.Padding(4, 8)).Children(func() {
		iconButton(iconJumpToCurrent, m.L("Scroll to now playing"), m.scrollToCurrentQueue)
		mygoUI.Spacer()
	})
}

func (m *Model) removeQueueItem(item queueItem) {
	if m.extras.queueSelection.PeekHas(item.Index) {
		m.removeSelectedQueue()
		return
	}
	m.App.PlaybackManager.RemoveTracksFromQueue([]int{item.Index})
}

func (m *Model) queueItemMenu(menu *mygoUI.Menu, item queueItem) {
	m.queueItemMenuMode(menu, item, true)
}

func (m *Model) queueActionItems(item queueItem, related bool) []queueItem {
	if related {
		if m.extras.relatedSelection.PeekHas(item.Index) {
			if selected := m.selectedRelatedItems(); len(selected) > 0 {
				return selected
			}
		}
		return []queueItem{item}
	}
	if m.extras.queueSelection.PeekHas(item.Index) {
		if selected := m.selectedQueueItems(); len(selected) > 0 {
			return selected
		}
	}
	return []queueItem{item}
}

func queueActionTracks(items []queueItem) []*mediaprovider.Track {
	var tracks []*mediaprovider.Track
	for _, item := range items {
		if track, ok := item.Item.(*mediaprovider.Track); ok {
			tracks = append(tracks, track)
		}
	}
	return tracks
}

func (m *Model) playQueueItems(items []queueItem, shuffle bool) {
	if len(items) == 0 {
		return
	}
	m.App.PlaybackManager.LoadItems(mediaItems(items), backend.Replace, shuffle)
	m.App.PlaybackManager.PlayFromBeginning()
}

func (m *Model) queueItemMenuMode(menu *mygoUI.Menu, item queueItem, allowRemove bool) {
	items := m.queueActionItems(item, !allowRemove)
	menu.Item(m.L("Play")).OnClick(func() { m.playQueueItems(items, false) })
	menu.Item(m.L("Shuffle")).OnClick(func() { m.playQueueItems(items, true) })
	menu.Item(m.L("Play next")).OnClick(func() {
		m.App.PlaybackManager.LoadItems(mediaItems(items), backend.InsertNext, false)
	})
	menu.Item(m.L("Add to queue")).OnClick(func() {
		m.App.PlaybackManager.LoadItems(mediaItems(items), backend.Append, false)
	})
	tracks := queueActionTracks(items)
	if len(tracks) > 0 {
		track := tracks[0]
		menu.Item(m.L("Play song radio")).OnClick(func() { m.playSongRadio(track) })
		menu.Item(m.L("Add to playlist") + "…").OnClick(func() { m.openPlaylistPicker(trackIDs(tracks)) })
		menu.Item(m.L("Show info")).Disabled(len(tracks) != 1).OnClick(func() { m.showTrackInfo(track) })
		menu.Item(m.L("Show cover artwork")).Disabled(len(tracks) != 1 || track.CoverArtID == "").OnClick(func() { m.showCover(track.CoverArtID) })
		m.addShareMenuItem(menu, track.ID, "track", len(tracks) != 1)
		if !m.extras.settingsDisableFavorites.Peek() {
			menu.Item(m.L("Set favorite")).OnClick(func() { m.setTrackFavorite(tracks, true) })
			menu.Item(m.L("Unset favorite")).OnClick(func() { m.setTrackFavorite(tracks, false) })
		}
		if !m.extras.settingsDisableRatings.Peek() && m.canRate() {
			menu.Submenu(m.L("Set rating"), func(sub *mygoUI.Menu) {
				for rating := 0; rating <= 5; rating++ {
					rating := rating
					sub.Item(fmt.Sprintf("%d", rating)).OnClick(func() { m.setTrackRating(tracks, rating) })
				}
			})
		}
	} else if station, ok := item.Item.(*mediaprovider.RadioStation); ok {
		m.radioMenu(menu, station)
	}
	if allowRemove {
		menu.Separator()
		menu.Item(m.L("Remove from queue")).Danger().OnClick(func() { m.removeQueueItem(item) })
	}
}

const (
	queueRowHeight         = 60
	lyricsScrollbarReserve = 20
)

var queueRowStyle = s.Of(rowStyle, s.Padding(4, 8))

func (m *Model) queueRow(item queueItem, r mygoUI.ListRow, related bool) {
	meta := item.Item.Metadata()
	r.Element().ContextMenu(func(menu *mygoUI.Menu) { m.queueItemMenuMode(menu, item, !related) })
	mygoUI.Row().Style(queueRowStyle).Children(func() {
		mygoUI.Box().Style(s.Width(40), s.Height(52), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			mygoUI.Show(func() bool {
				current := m.nowPlaying.Get()
				return current != nil && current.Metadata().ID == meta.ID
			}, func() {
				iconIndicator(iconPlay, 20).Style(s.TextColor(s.Palette.Accent))
			}, func() {
				mygoUI.Text(fmt.Sprintf("%d", item.Index+1)).Style(s.TextAlign(s.Center), m.monoStyle())
			})
		})
		m.coverView(func() string { return meta.CoverArtID }, itemCoverPlaceholder(item.Item), nil, nil).
			Label(meta.Name+" "+m.L("Cover")).Style(s.Width(52), s.Height(52), s.NoShrink(true))
		mygoUI.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			mygoUI.Text(meta.Name).Style(s.SingleLine(true), s.Dynamic(func() s.Attr {
				current := m.nowPlaying.Get()
				if current != nil && current.Metadata().ID == meta.ID {
					return s.FontWeight(s.Bold)
				}
				return s.FontWeight(s.Regular)
			}))
			mygoUI.Row().Style(s.Overflow(s.Clip)).Children(func() {
				m.mediaArtistLinks(item.Item)
			})
		})
		mygoUI.Text(formatTrackDuration(meta.Duration)).Style(s.Width(60), m.monoStyle())
	})
}

func (m *Model) queueList() {
	mygoUI.Column().Style(fillStyle, s.MinHeight(0)).Children(func() {
		m.queueHeader()
		list := mygoUI.List(m.queue, func(item queueItem) int { return item.Index },
			func(item queueItem, r mygoUI.ListRow) { m.queueRow(item, r, false) }).
			RowHeight(queueRowHeight).
			SelectMany(m.extras.queueSelection).Select(m.selectedQueue).
			OnActivate(func(item queueItem) { m.App.PlaybackManager.PlayTrackAt(item.Index) }).
			Reorder(m.reorderQueue).
			RowLabel(func(item queueItem) string { return item.Item.Metadata().Name }).
			Label(m.L("Play Queue")).
			Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
		withTrackSelection(list)
		m.extras.queueListElement = list
		list.Children(func() { mygoUI.Text(m.L("Play queue is empty")).Style(s.Padding(20), mutedStyle) })
		list.TrackScroll(m.extras.queueScroll)
		m.queueFooter()
	})
}

func (m *Model) queueFooter() {
	mygoUI.Row().Style(s.Width(s.Fill), s.Padding(6, 12), s.Align(s.Center)).Children(func() {
		mygoUI.Spacer()
		mygoUI.Text(func() string { return m.queueFooterText() }).Style(s.FontSize(fyneTextSize), s.TextAlign(s.Center), m.monoStyle())
		mygoUI.Spacer()
	})
}

func (m *Model) queueFooterText() string {
	items := m.queue.Get()
	if len(items) == 0 {
		return ""
	}
	total := 0.0
	current := 0
	now := m.nowPlaying.Get()
	nowID := ""
	if now != nil {
		nowID = now.Metadata().ID
	}
	for i, item := range items {
		meta := item.Item.Metadata()
		total += meta.Duration.Seconds()
		if nowID != "" && meta.ID == nowID {
			current = i + 1
		}
	}
	return fmt.Sprintf("%d/%d · TT: %s", current, len(items), m.formatTotalTime(total))
}

func (m *Model) relatedFooterText() string {
	items := m.extras.related.Get()
	total := 0.0
	for _, item := range items {
		total += item.Metadata().Duration.Seconds()
	}
	if len(items) == 0 {
		return ""
	}
	return "TT: " + m.formatTotalTime(total)
}

func (m *Model) formatTotalTime(seconds float64) string {
	if seconds < 3600 {
		return formatDuration(seconds)
	}
	value := int64(seconds)
	days := value / 86400
	value %= 86400
	hours := value / 3600
	value %= 3600
	minutes := value / 60
	seconds = float64(value % 60)
	var parts []string
	if days > 0 {
		unit := m.L("days")
		if days == 1 {
			unit = m.L("day")
		}
		parts = append(parts, fmt.Sprintf("%d %s", days, unit))
	}
	if hours > 0 {
		unit := m.L("hrs")
		if hours == 1 {
			unit = m.L("hr")
		}
		parts = append(parts, fmt.Sprintf("%d %s", hours, unit))
	}
	if minutes > 0 {
		parts = append(parts, fmt.Sprintf("%d %s", minutes, m.L("min")))
	}
	if seconds > 0 || len(parts) == 0 {
		parts = append(parts, fmt.Sprintf("%d %s", int(seconds), m.L("sec")))
	}
	return strings.Join(parts, " ")
}

func (m *Model) relatedItems() func() []queueItem {
	return func() []queueItem {
		items := m.extras.related.Get()
		rows := make([]queueItem, len(items))
		for i, item := range items {
			rows[i] = queueItem{Item: item, Index: i}
		}
		return rows
	}
}

type lyricLineItem struct {
	Index int
	Text  string
	Start float64
}

func (m *Model) lyricItems() func() []lyricLineItem {
	return func() []lyricLineItem {
		lyrics := m.lyrics.Get()
		if lyrics == nil {
			return nil
		}
		lines := make([]lyricLineItem, len(lyrics.Lines))
		for i, line := range lyrics.Lines {
			lines[i] = lyricLineItem{Index: i, Text: line.Text, Start: line.Start}
		}
		return lines
	}
}

func (m *Model) updateCurrentLyric(position float64) {
	lyrics := m.lyrics.Peek()
	if lyrics == nil || !lyrics.Synced {
		return
	}
	current := -1
	for i, line := range lyrics.Lines {
		if line.Start <= position {
			current = i
		} else {
			break
		}
	}
	if current == m.extras.currentLyric.Peek() {
		return
	}
	m.extras.currentLyric.Set(current)
	if current >= 0 && m.extras.lyricsListElement != nil && (m.route.Peek() == routeNowPlaying || m.rightTab.Peek() == "lyrics") {
		m.extras.lyricsListElement.ScrollTo(current, s.Center)
		// Fyne keeps the active line in the upper middle instead of exactly
		// centered. Recenter first, then move it one sixth of the viewport up.
		if height := m.extras.lyricsListElement.LayoutBounds().H; height > 0 {
			m.extras.lyricsListElement.ScrollBy(height / 6)
		}
	}
}

func (m *Model) seekToLyric(index int) {
	lyrics := m.lyrics.Peek()
	if lyrics == nil || !lyrics.Synced || index < 0 || index >= len(lyrics.Lines) {
		return
	}
	m.App.PlaybackManager.SeekSeconds(lyrics.Lines[index].Start)
}

func (m *Model) lyricsView() {
	hasLyrics := func() bool { return len(m.lyricItems()()) > 0 }
	mygoUI.Column().Style(fillStyle, s.MinHeight(0)).Children(func() {
		mygoUI.Show(hasLyrics, func() {
			list := mygoUI.List(m.lyricItems(), func(line lyricLineItem) int { return line.Index },
				func(line lyricLineItem, r mygoUI.ListRow) {
					r.Element().OnClick(func() { m.seekToLyric(line.Index) })
					mygoUI.Column().Style(s.Width(s.Fill), s.PaddingRight(lyricsScrollbarReserve)).Children(func() {
						mygoUI.Text(line.Text).Style(s.Width(s.Fill), s.Padding(6, 12), s.FontSize(fyneSubHeadingSize), m.themeText("InactiveLyric"), s.Dynamic(func() s.Attr {
							if m.extras.currentLyric.Get() == line.Index {
								return s.Of(s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.Background(s.Palette.SurfacePressed))
							}
							return s.Attr{}
						}))
					})
				}).EstimatedRowHeight(34).
				OnActivate(func(line lyricLineItem) { m.seekToLyric(line.Index) }).
				RowLabel(func(line lyricLineItem) string { return line.Text }).
				Label(m.L("Lyrics")).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
			m.extras.lyricsListElement = list
			list.TrackScroll(m.extras.lyricsScroll)
		})
		mygoUI.Show(func() bool { return m.lyricsLoad.Get() && !hasLyrics() }, func() {
			m.extras.lyricsListElement = nil
			mygoUI.Box().Style(fillStyle, s.Align(s.Center), s.Justify(s.Center)).Label("lyrics-loading").Children(func() {
				mygoUI.Row().Style(s.Gap(8), s.Align(s.Center), s.Justify(s.Center)).Label("lyrics-loading-content").Children(func() {
					mygoUI.Spinner().Label(m.L("Loading lyrics")).Style(s.Width(20), s.Height(20))
					mygoUI.Text(m.L("Loading lyrics")).Style(s.FontSize(fyneSubHeadingSize), s.TextColor(s.Palette.TextMuted), s.NoWrap(true)).Label("lyrics-loading-message")
				})
			})
		})
		mygoUI.Show(func() bool { return !m.lyricsLoad.Get() && !hasLyrics() }, func() {
			m.extras.lyricsListElement = nil
			mygoUI.Box().Style(fillStyle, s.Align(s.Center), s.Justify(s.Center)).Label("lyrics-empty").Children(func() {
				mygoUI.Row().Style(s.Gap(8), s.Align(s.Center), s.Justify(s.Center)).Label("lyrics-empty-content").Children(func() {
					mygoUI.Icon(iconInfo).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.TextMuted)).Label("lyrics-empty-icon")
					mygoUI.Text(m.L("Lyrics not available")).Style(s.FontSize(fyneSubHeadingSize), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text), s.NoWrap(true)).Label("lyrics-empty-message")
				})
			})
		})
	})
}
