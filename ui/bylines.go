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
			if artist := m.extras.detailArtist.Get(); artist != nil {
				m.artistByline(artist)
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

func (m *Model) releaseTypeLabel(types mediaprovider.ReleaseTypes) string {
	switch {
	case types&mediaprovider.ReleaseTypeCompilation != 0:
		return m.L("Compilation")
	case types&mediaprovider.ReleaseTypeEP != 0:
		return m.L("EP")
	case types&mediaprovider.ReleaseTypeSingle != 0:
		return m.L("Single")
	case types&mediaprovider.ReleaseTypeLive != 0:
		return m.L("Live")
	case types&mediaprovider.ReleaseTypeRemix != 0:
		return m.L("Remix")
	case types&mediaprovider.ReleaseTypeAudiobook != 0:
		return m.L("Audiobook")
	case types&mediaprovider.ReleaseTypeAudioDrama != 0:
		return m.L("Audio Drama")
	default:
		return m.L("Album")
	}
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

func (m *Model) artistByline(artist *mediaprovider.Artist) {
	mygoUI.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		info := m.extras.detailArtistInfo.Get()
		if info == nil {
			return
		}
		if biography := plainTextHTML(info.Biography); biography != "" {
			mygoUI.ScrollView().Style(s.Width(s.Fill), s.Height(100)).Children(func() {
				mygoUI.Text(biography).Style(s.Width(s.Fill)).Selectable()
			})
		}
		if len(info.SimilarArtists) > 0 {
			count := min(4, len(info.SimilarArtists))
			names := make([]string, count)
			ids := make([]string, count)
			for i := 0; i < count; i++ {
				names[i] = info.SimilarArtists[i].Name
				ids[i] = info.SimilarArtists[i].ID
			}
			mygoUI.Row().Style(s.Wrap(true), s.Gap(4), s.Align(s.Center)).Children(func() {
				mygoUI.Text(m.L("Similar artists") + ":").Style(mutedStyle)
				m.multiRouteLinks(names, ids, "artist:")
			})
		}
	})
}
