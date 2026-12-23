package ui

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func (m *Model) detailByline(route string) {
	kind, _, _ := strings.Cut(route, ":")
	mygoUI.Dynamic(func() {
		switch kind {
		case "album":
			if album := m.extras.detailAlbum.Get(); album != nil {
				m.albumByline(album)
				return
			}
		case "artist":
			m.artistByline(m.extras.detailArtist.Peek())
			return
		case "playlist":
			if playlist := m.extras.detailPlaylist.Get(); playlist != nil {
				m.playlistByline(playlist)
				return
			}
		}
		mygoUI.Text(m.detailSubtitle.Get()).Style(mutedStyle, s.Width(s.Fill))
	})
}

func (m *Model) albumByline(album *mediaprovider.Album) {
	mygoUI.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
		mygoUI.Row().Style(s.Wrap(true), s.Gap(4), s.Align(s.Center)).Children(func() {
			mygoUI.Text(m.releaseTypeLabel(album.ReleaseTypes)).Style(s.FontWeight(s.Bold))
			mygoUI.Text(" " + m.L("by") + " ").Style(mutedStyle)
			m.multiRouteLinks(album.ArtistNames, album.ArtistIDs, "artist:")
		})
		if len(album.Genres) > 0 {
			mygoUI.Row().Style(s.Wrap(true), s.Gap(4), s.Align(s.Center)).Children(func() {
				mygoUI.Text(m.L("Genres") + ":").Style(mutedStyle)
				m.multiRouteLinks(album.Genres, album.Genres, "genre:")
			})
		}
		mygoUI.Text(m.formatAlbumMisc(album)).Style(mutedStyle)
	})
}

func (m *Model) playlistByline(playlist *mediaprovider.Playlist) {
	mygoUI.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
		if playlist.Description != "" {
			mygoUI.Text(playlist.Description).Style(mutedStyle, s.Width(s.Fill))
		}
		visibility := "Private playlist by"
		if playlist.Public {
			visibility = "Public playlist by"
		}
		mygoUI.Text(fmt.Sprintf("%s %s", m.L(visibility), playlist.Owner)).Style(mutedStyle)
		duration := m.formatTotalTime(playlist.Duration.Seconds())
		if duration == "" {
			duration = formatDuration(playlist.Duration.Seconds())
		}
		mygoUI.Text(fmt.Sprintf("%s, %s", m.searchCountLabel("track", playlist.TrackCount), duration)).Style(mutedStyle)
	})
}

func (m *Model) releaseTypeLabel(types mediaprovider.ReleaseTypes) string {
	baseType := m.L("Album")
	switch {
	case types&mediaprovider.ReleaseTypeAudiobook != 0:
		baseType = m.L("Audiobook")
	case types&mediaprovider.ReleaseTypeAudioDrama != 0:
		baseType = m.L("Audio Drama")
	case types&mediaprovider.ReleaseTypeBroadcast != 0:
		baseType = m.L("Broadcast")
	case types&mediaprovider.ReleaseTypeDJMix != 0:
		baseType = m.L("DJ-Mix")
	case types&mediaprovider.ReleaseTypeEP != 0:
		baseType = m.L("EP")
	case types&mediaprovider.ReleaseTypeFieldRecording != 0:
		baseType = m.L("Field Recording")
	case types&mediaprovider.ReleaseTypeInterview != 0:
		baseType = m.L("Interview")
	case types&mediaprovider.ReleaseTypeMixtape != 0:
		baseType = m.L("Mixtape")
	case types&mediaprovider.ReleaseTypeSingle != 0:
		baseType = m.L("Single")
	case types&mediaprovider.ReleaseTypeSoundtrack != 0:
		baseType = m.L("Soundtrack")
	}

	var modifiers []string
	if types&mediaprovider.ReleaseTypeLive != 0 {
		modifiers = append(modifiers, m.L("Live"))
	}
	if types&mediaprovider.ReleaseTypeDemo != 0 {
		modifiers = append(modifiers, m.L("Demo"))
	}
	if types&mediaprovider.ReleaseTypeRemix != 0 {
		modifiers = append(modifiers, m.L("Remix"))
	}
	if types&mediaprovider.ReleaseTypeSpokenWord != 0 {
		modifiers = append(modifiers, m.L("Spoken Word"))
	}
	if types&mediaprovider.ReleaseTypeCompilation != 0 {
		modifiers = append(modifiers, m.L("Compilation"))
	}
	modifiers = append(modifiers, baseType)
	return strings.Join(modifiers, " ")
}

func (m *Model) formatAlbumMisc(album *mediaprovider.Album) string {
	var parts []string
	date := m.formatItemDate(album.Date)
	if album.ReissueDate.Year != nil && *album.ReissueDate.Year > album.YearOrZero() {
		date += fmt.Sprintf(" (%s %s)", m.L("reissued"), m.formatItemDate(album.ReissueDate))
	}
	if date != "" {
		parts = append(parts, date)
	}
	trackWord := m.L("tracks")
	if album.TrackCount == 1 {
		trackWord = m.L("track")
	}
	parts = append(parts, fmt.Sprintf("%d %s", album.TrackCount, trackWord))
	if tracks := m.tracks.Peek(); len(tracks) > 0 {
		if discs := tracks[len(tracks)-1].DiscNumber; discs > 1 {
			parts = append(parts, fmt.Sprintf("%d %s", discs, m.L("discs")))
		}
	}
	if duration := m.formatTotalTime(album.Duration.Seconds()); duration != "" {
		parts = append(parts, duration)
	}
	return strings.Join(parts, " · ")
}

func (m *Model) formatItemDate(date mediaprovider.ItemDate) string {
	var parts []string
	if date.Day != nil {
		parts = append(parts, fmt.Sprintf("%d", *date.Day))
	}
	if date.Month != nil && *date.Month >= 1 && *date.Month <= 12 {
		months := [...]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sept", "Oct", "Nov", "Dec"}
		parts = append(parts, m.L(months[*date.Month-1]))
	}
	if date.Year != nil {
		parts = append(parts, fmt.Sprintf("%d", *date.Year))
	}
	return strings.Join(parts, " ")
}

const similarArtistNameMaxRunes = 24

func similarArtistDisplayName(name string) string {
	runes := []rune(name)
	if len(runes) <= similarArtistNameMaxRunes {
		return name
	}
	// Keep the result at most 24 runes, including the ellipsis.
	return string(runes[:similarArtistNameMaxRunes-1]) + "…"
}

func (m *Model) similarArtistLinks(artists []*mediaprovider.Artist) {
	first := true
	for _, artist := range artists {
		if artist == nil {
			continue
		}
		if !first {
			mygoUI.Text(", ").Style(s.NoWrap(true))
		}
		first = false
		m.routeLink(similarArtistDisplayName(artist.Name), "artist:"+artist.ID).Style(s.NoWrap(true))
	}
}

const artistBiographyScrollbarReserve = 20 // 14 DIP bar + 2 DIP drag growth + 4 DIP clearance

func (m *Model) artistByline(artist *mediaprovider.Artist) {
	mygoUI.Column().Label("artist-byline").Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		info := m.extras.detailArtistInfo.Get()
		biography := ""
		var similar []*mediaprovider.Artist
		if info != nil {
			biography = plainTextHTML(info.Biography)
			similar = info.SimilarArtists
		}

		// Keep the biography area at the same height while information is
		// loading, unavailable, or arrives later.
		mygoUI.ScrollView().Style(s.Width(s.Fill), s.Height(100)).Label("artist-biography").Children(func() {
			mygoUI.Column().Style(s.Width(s.Fill), s.Padding(0, artistBiographyScrollbarReserve, 0, 0)).Children(func() {
				if biography != "" {
					mygoUI.Text(biography).Style(s.Width(s.Fill)).Selectable().Label("artist-biography-text")
				} else {
					mygoUI.Text(m.L("Artist biography not available.")).Style(s.Width(s.Fill), mutedStyle).Label("artist-biography-text")
				}
			})
		})

		// Reserve the similar-artists row as well, so links do not push the
		// action buttons down when they arrive.
		mygoUI.Row().Label("artist-similar").Style(
			s.Width(s.Fill), s.Height(20), s.Gap(4), s.Align(s.Center), s.Overflow(s.Clip),
		).Children(func() {
			mygoUI.Text(m.L("Similar artists") + ":").Style(mutedStyle)
			if len(similar) == 0 {
				mygoUI.Text(m.L("None")).Style(mutedStyle)
				return
			}
			m.similarArtistLinks(similar)
		})
	})
}
