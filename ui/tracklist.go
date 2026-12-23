package ui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

var availableColumns = []string{
	"Artist", "Album", "AlbumArtist", "Composer", "Genre", "Time", "Year",
	"Favorite", "Rating", "Plays", "LastPlayed", "Comment", "BPM", "Bitrate",
	"Size", "FileType", "DateAdded", "Path",
}

const trackHeaderActionWidth = 32

var trackColumnWidths = map[string]float64{
	"Artist": 180, "Album": 180, "AlbumArtist": 180, "Composer": 180,
	"Genre": 140, "Time": 56, "Year": 60, "Favorite": 40, "Rating": 100,
	"Plays": 56, "LastPlayed": 150, "Comment": 200, "BPM": 60,
	"Bitrate": 80, "Size": 80, "FileType": 80, "DateAdded": 120, "Path": 240,
}

func withTrackSelection[T any, K comparable](list *mygoUI.ListElement[T, K]) *mygoUI.ListElement[T, K] {
	// Fyne paints selected rows with SelectionColor and leaves title and
	// hyperlink colors unchanged. MyGo otherwise uses Accent/AccentText when
	// the list has focus, which makes the row and artist the same color.
	return list.SelectionColor(s.Palette.Selection).SelectionTextColor(s.Palette.Text)
}

func (m *Model) trackColumnLabel(name string) string {
	switch name {
	case "Favorite":
		return m.L("Fav.")
	case "AlbumArtist":
		return m.L("Album artist")
	case "LastPlayed":
		return m.L("Last played")
	case "Bitrate":
		return m.L("Bit rate")
	case "FileType":
		return m.L("File type")
	case "DateAdded":
		return m.L("Date added")
	case "Path":
		return m.L("File path")
	default:
		return m.L(name)
	}
}

func (m *Model) useCompactTrackRows() bool {
	if m.route == nil {
		return false
	}
	kind, _, _ := strings.Cut(m.route.Get(), ":")
	return kind == "album"
}

func (m *Model) trackColumnFeatureDisabled(name string) bool {
	if name == "Artist" && !m.useCompactTrackRows() {
		return true // expanded rows always include artist in Title/Artist
	}
	switch name {
	case "Favorite":
		return m.extras.settingsDisableFavorites.Get()
	case "Rating":
		return m.extras.settingsDisableRatings.Get() || !m.canRate()
	default:
		return false
	}
}

func (m *Model) trackColumnDisabledReason(name string) string {
	if name == "Artist" && !m.useCompactTrackRows() {
		return m.L("Title") + " / " + m.L("Artist")
	}
	switch name {
	case "Favorite":
		if m.extras.settingsDisableFavorites.Get() {
			return m.L("Disable favorite (heart) button for tracks")
		}
	case "Rating":
		if m.extras.settingsDisableRatings.Get() {
			return m.L("Disable 5-star ratings for tracks")
		}
		if !m.canRate() {
			return m.L("Ratings are not supported")
		}
	}
	return ""
}

func (m *Model) trackColumnVisible(name string) bool {
	return m.columnVisible(name) && !m.trackColumnFeatureDisabled(name)
}

func (m *Model) trackColumnVisiblePeek(name string) bool {
	return m.columnVisiblePeek(name) && !m.trackColumnFeatureDisabled(name)
}

func (m *Model) trackTitleMinWidth() float64 {
	if m.useCompactTrackRows() {
		return 200
	}
	return 300
}

func (m *Model) trackHeaderSortVisible() bool {
	if m.route == nil {
		return true
	}
	kind, _, _ := strings.Cut(m.route.Get(), ":")
	return kind != "artist" && kind != routeTracks && kind != routeFavorites
}

func (m *Model) trackListWidth() float64 {
	actionWidth := float64(0)
	cells := 2 // number and title
	if m.trackHeaderSortVisible() {
		actionWidth = trackHeaderActionWidth
		cells++
	}
	width := 30 + m.trackTitleMinWidth() + 16 + actionWidth // number, title, optional action and padding
	for _, name := range availableColumns {
		if !m.trackColumnVisible(name) {
			continue
		}
		width += trackColumnWidths[name]
		cells++
	}
	return width + float64(cells-1)*8
}

func (m *Model) trackListHeader(width *mygoUI.Signal[float64]) mygoUI.Element {
	header := mygoUI.Row().Style(
		s.Width(width), s.Padding(6, 8), s.Gap(8), s.Align(s.Center),
		s.Overflow(s.Clip), m.themeBackground("ListHeader"),
	).Label("track-header")
	header.Children(func() {
		mygoUI.Text("#").Style(s.Width(30), s.FontWeight(s.Bold))
		title := m.L("Title")
		if !m.useCompactTrackRows() {
			title += " / " + m.L("Artist")
		}
		mygoUI.Text(title).Style(s.Grow(1), s.MinWidth(m.trackTitleMinWidth()), s.SingleLine(true), s.FontWeight(s.Bold))
		for _, name := range availableColumns {
			name := name
			mygoUI.Show(func() bool { return m.trackColumnVisible(name) }, func() {
				mygoUI.Text(m.trackColumnLabel(name)).Style(s.Width(trackColumnWidths[name]), s.SingleLine(true), s.FontWeight(s.Bold))
			})
		}
		mygoUI.Show(m.trackHeaderSortVisible, func() {
			iconMenuButton(iconSort, m.L("Sort"), m.trackSortMenu).Style(s.Width(trackHeaderActionWidth), s.NoShrink(true))
		})
	})
	return header
}

func (m *Model) trackNumberCell(track *mediaprovider.Track) mygoUI.Element {
	return mygoUI.Box().Style(s.Width(30), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		mygoUI.Show(func() bool {
			current := m.nowPlaying.Get()
			return current != nil && current.Metadata().ID == track.ID
		}, func() {
			iconIndicator(iconPlay, 16).Label(m.L("Play")).Style(s.TextColor(s.Palette.Accent))
		}, func() {
			number := ""
			if track.TrackNumber > 0 {
				number = fmt.Sprintf("%d", track.TrackNumber)
			}
			mygoUI.Text(number).Style(s.SingleLine(true), mutedStyle)
		})
	})
}

func (m *Model) trackTitleCell(track *mediaprovider.Track) mygoUI.Element {
	title := func() mygoUI.Element {
		return mygoUI.Text(track.Title).Style(s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true), s.Dynamic(func() s.Attr {
			current := m.nowPlaying.Get()
			if current != nil && current.Metadata().ID == track.ID {
				return s.FontWeight(s.Bold)
			}
			return s.FontWeight(s.Regular)
		}))
	}
	if m.useCompactTrackRows() {
		return mygoUI.Text(track.Title).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Dynamic(func() s.Attr {
			current := m.nowPlaying.Get()
			if current != nil && current.Metadata().ID == track.ID {
				return s.FontWeight(s.Bold)
			}
			return s.FontWeight(s.Regular)
		}))
	}
	return mygoUI.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(8), s.Align(s.Center)).Children(func() {
		m.coverView(func() string { return track.CoverArtID }, iconMusicNotes, nil, nil).
			Style(s.Width(48), s.Height(48), s.NoShrink(true))
		mygoUI.Column().Style(s.Grow(1), s.MinWidth(0), s.Justify(s.Center)).Children(func() {
			title()
			mygoUI.Row().Style(s.Width(s.Fill), s.Overflow(s.Clip), s.FontSize(fyneSubTextSize)).Children(func() {
				m.multiRouteLinks(track.ArtistNames, track.ArtistIDs, "artist:")
			})
		})
	})
}

func ratingValueForClick(current, clicked int) int {
	if current == clicked {
		return 0
	}
	return clicked
}

func (m *Model) trackRatingControl(track *mediaprovider.Track) mygoUI.Element {
	return mygoUI.Row().Style(s.Width(100), s.Gap(0), s.Align(s.Center)).Children(func() {
		for rating := 1; rating <= 5; rating++ {
			rating := rating
			icon := iconStarOutline
			if track.Rating >= rating {
				icon = iconStarFilled
			}
			iconButton(icon, fmt.Sprintf("%s %d", m.L("Set rating"), rating), func() {
				m.setTrackRating([]*mediaprovider.Track{track}, ratingValueForClick(track.Rating, rating))
			}).Style(s.Width(20), s.Padding(2))
		}
	})
}

func (m *Model) formatLastPlayed(value time.Time) string {
	if value.IsZero() {
		return m.L("never")
	}
	elapsed := time.Since(value)
	key, unit := "x_minutes_ago", "minutes"
	count := int(elapsed.Minutes())
	switch {
	case elapsed.Hours() < 1:
	case elapsed.Hours() < 24:
		key, unit = "x_hours_ago", "hours"
		count = int(elapsed.Hours())
	case elapsed.Hours() < 24*31:
		key, unit = "x_days_ago", "days"
		count = int(elapsed.Hours() / 24)
	case elapsed.Hours() < 24*365:
		key, unit = "x_months_ago", "months"
		count = int(elapsed.Hours() / (24 * 31))
	default:
		key, unit = "x_years_ago", "years"
		count = int(elapsed.Hours() / (24 * 365))
	}
	return m.tr.LPlural(key, count, map[string]string{unit: strconv.Itoa(count)})
}

func (m *Model) formatTrackDate(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	year, month, day := value.Local().Date()
	monthNumber := int(month)
	return m.formatItemDate(mediaprovider.ItemDate{Year: &year, Month: &monthNumber, Day: &day})
}

func (m *Model) trackCell(track *mediaprovider.Track, name string) mygoUI.Element {
	width := trackColumnWidths[name]
	switch name {
	case "Artist":
		return mygoUI.Row().Style(s.Width(width), s.Overflow(s.Clip)).Children(func() {
			m.multiRouteLinks(track.ArtistNames, track.ArtistIDs, "artist:")
		})
	case "Album":
		if track.AlbumID != "" {
			return m.routeLink(track.Album, "album:"+track.AlbumID).Style(s.Width(width), s.SingleLine(true))
		}
		return mygoUI.Text(track.Album).Style(s.Width(width), s.SingleLine(true), mutedStyle)
	case "AlbumArtist":
		return mygoUI.Row().Style(s.Width(width), s.Overflow(s.Clip)).Children(func() {
			m.multiRouteLinks(track.AlbumArtistNames, track.AlbumArtistIDs, "artist:")
		})
	case "Composer":
		return mygoUI.Row().Style(s.Width(width), s.Overflow(s.Clip)).Children(func() {
			m.multiRouteLinks(track.ComposerNames, track.ComposerIDs, "artist:")
		})
	case "Genre":
		return mygoUI.Row().Style(s.Width(width), s.Overflow(s.Clip)).Children(func() {
			m.multiRouteLinks(track.Genres, track.Genres, "genre:")
		})
	case "Time":
		return mygoUI.Text(formatTrackDuration(track.Duration)).Style(s.Width(width), s.SingleLine(true), mutedStyle)
	case "Year":
		year := ""
		if track.Year > 0 {
			year = fmt.Sprintf("%d", track.Year)
		}
		return mygoUI.Text(year).Style(s.Width(width), s.SingleLine(true), mutedStyle)
	case "Favorite":
		return dynamicIconButton(func() *mygoUI.SVG {
			if track.Favorite {
				return iconHeartFilled
			}
			return iconHeartOutline
		}, m.L("Favorite"), func() {
			m.setTrackFavorite([]*mediaprovider.Track{track}, !track.Favorite)
		}).Style(s.Width(width))
	case "Rating":
		return m.trackRatingControl(track)
	case "Plays":
		return mygoUI.Text(fmt.Sprintf("%d", track.PlayCount)).Style(s.Width(width), mutedStyle)
	case "LastPlayed":
		return mygoUI.Text(m.formatLastPlayed(track.LastPlayed)).Style(s.Width(width), s.SingleLine(true), mutedStyle)
	case "Comment":
		return mygoUI.Text(strings.ReplaceAll(track.Comment, "\n", " ")).
			Style(s.Width(width), s.SingleLine(true), mutedStyle).Tooltip(track.Comment)
	case "BPM":
		return mygoUI.Text(fmt.Sprintf("%d", track.BPM)).Style(s.Width(width), mutedStyle)
	case "Bitrate":
		return mygoUI.Text(fmt.Sprintf("%d", track.BitRate)).Style(s.Width(width), mutedStyle)
	case "Size":
		return mygoUI.Text(formatBytes(track.Size)).Style(s.Width(width), mutedStyle)
	case "FileType":
		return mygoUI.Text(track.Extension).Style(s.Width(width), mutedStyle)
	case "DateAdded":
		return mygoUI.Text(m.formatTrackDate(track.DateAdded)).Style(s.Width(width), s.SingleLine(true), mutedStyle)
	case "Path":
		return mygoUI.Text(track.FilePath).Style(s.Width(width), s.SingleLine(true), mutedStyle).Tooltip(track.FilePath)
	default:
		return mygoUI.Box()
	}
}

func (m *Model) trackSortMenu(menu *mygoUI.Menu) {
	for _, order := range trackSortOptions {
		order := order
		name := order
		if name == "" {
			name = m.L("Default")
		}
		menu.Item(name).Radio(m.extras.trackSort.Peek() == order).OnClick(func() { m.setTrackSort(order) })
	}
	menu.Separator()
	menu.Item(m.L("Columns")).OnClick(func() { m.extras.columnsOpen.Set(true) })
}
