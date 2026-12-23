package ui

import (
	"fmt"
	"image"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
	"golang.org/x/net/html"
)

func (m *Model) resetInfo(title string) {
	m.extras.infoTitle.Set(title)
	m.extras.infoBody.Set("")
	m.extras.infoCoverID.Set("")
	m.extras.infoImage.Set(nil)
	m.extras.infoURL.Set("")
	m.extras.infoCopyText.Set("")
	m.extras.infoKind.Set("")
	m.extras.infoTrack.Set(nil)
	m.extras.infoLinks.Set(nil)
}

func (m *Model) setInfoLinks(links []infoLink) {
	m.extras.infoLinks.Set(links)
	m.extras.infoURL.Set("")
	if len(links) > 0 {
		m.extras.infoURL.Set(links[0].URL)
	}
}

func (m *Model) openInfoURL(url string) {
	if m.openExternalFunc != nil {
		m.openExternalFunc(url)
		return
	}
	m.openExternal(url)
}

func (m *Model) navigateInfo(route string) {
	m.extras.infoOpen.Set(false)
	if m.navigateFunc != nil {
		m.navigateFunc(route)
		return
	}
	m.navigate(route)
}

func (m *Model) infoRouteLink(label, route string) mygoUI.Element {
	return m.styleLink(mygoUI.Link(label, "").OnClick(func() { m.navigateInfo(route) }))
}

func (m *Model) infoMultiRouteLinks(names, ids []string, prefix string) {
	for i, name := range names {
		if i > 0 {
			mygoUI.Text(", ")
		}
		id := name
		if i < len(ids) && ids[i] != "" {
			id = ids[i]
		}
		name, id := name, id
		m.infoRouteLink(name, prefix+id)
	}
}

func (m *Model) infoTextRow(label, value string) {
	if value == "" {
		return
	}
	mygoUI.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Start)).Children(func() {
		mygoUI.Text(m.L(label)).Style(s.Width(170), s.TextAlign(s.End), s.FontWeight(s.Bold))
		mygoUI.Text(value).Style(s.Grow(1), s.MinWidth(0)).Selectable()
	})
}

func (m *Model) infoLinkRow(label, name, route string) {
	if name == "" {
		return
	}
	mygoUI.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Start)).Children(func() {
		mygoUI.Text(m.L(label)).Style(s.Width(170), s.TextAlign(s.End), s.FontWeight(s.Bold))
		m.infoRouteLink(name, route).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true))
	})
}

func (m *Model) infoLinksRow(label string, names, ids []string, prefix string) {
	if len(names) == 0 {
		return
	}
	mygoUI.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Start)).Children(func() {
		mygoUI.Text(m.L(label)).Style(s.Width(170), s.TextAlign(s.End), s.FontWeight(s.Bold))
		mygoUI.Row().Style(s.Grow(1), s.MinWidth(0), s.Overflow(s.Clip)).Children(func() {
			m.infoMultiRouteLinks(names, ids, prefix)
		})
	})
}

func (m *Model) trackInfoContent(track *mediaprovider.Track) {
	m.infoTextRow("Title", track.Title)
	if track.AlbumID != "" {
		m.infoLinkRow("Album", track.Album, "album:"+track.AlbumID)
	} else {
		m.infoTextRow("Album", track.Album)
	}
	m.infoLinksRow("Artists", track.ArtistNames, track.ArtistIDs, "artist:")
	m.infoLinksRow("Album artists", track.AlbumArtistNames, track.AlbumArtistIDs, "artist:")
	m.infoLinksRow("Composers", track.ComposerNames, track.ComposerIDs, "artist:")
	m.infoLinksRow("Genres", track.Genres, track.Genres, "genre:")
	m.infoTextRow("Duration", formatTrackDuration(track.Duration))
	m.infoTextRow("Comment", track.Comment)
	m.infoTextRow("Year", fmt.Sprintf("%d", track.Year))
	m.infoTextRow("Track number", fmt.Sprintf("%d", track.TrackNumber))
	m.infoTextRow("Disc number", fmt.Sprintf("%d", track.DiscNumber))
	if track.BPM > 0 {
		m.infoTextRow("BPM", fmt.Sprintf("%d", track.BPM))
	}
	m.infoTextRow("File path", track.FilePath)
	m.infoTextRow("Content type", track.ContentType)
	m.infoTextRow("File type", track.Extension)
	if track.BitRate > 0 {
		m.infoTextRow("Bit rate", fmt.Sprintf("%d kbps", track.BitRate))
	}
	if track.SampleRate > 0 {
		m.infoTextRow("Sample rate", fmt.Sprintf("%d Hz", track.SampleRate))
	}
	if track.BitDepth > 0 {
		m.infoTextRow("Bit depth", strconv.Itoa(track.BitDepth))
	}
	if track.Channels > 0 {
		m.infoTextRow("Channels", strconv.Itoa(track.Channels))
	}
	m.infoTextRow("File size", formatBytes(track.Size))
	if !track.DateAdded.IsZero() {
		m.infoTextRow("Date added", track.DateAdded.Format(time.RFC1123))
	}
	m.infoTextRow("Play count", strconv.Itoa(track.PlayCount))
	if !track.LastPlayed.IsZero() {
		m.infoTextRow("Last played", track.LastPlayed.Format(time.RFC1123))
	}
	if track.Rating > 0 {
		m.infoTextRow("Rating", strconv.Itoa(track.Rating))
	}
	if track.ReplayGain.TrackGain != 0 || track.ReplayGain.TrackPeak > 0 {
		m.infoTextRow("Track gain", fmt.Sprintf("%.2f dB", track.ReplayGain.TrackGain))
		m.infoTextRow("Track peak", fmt.Sprintf("%.6f", track.ReplayGain.TrackPeak))
	}
	if track.ReplayGain.AlbumGain != 0 || track.ReplayGain.AlbumPeak > 0 {
		m.infoTextRow("Album gain", fmt.Sprintf("%.2f dB", track.ReplayGain.AlbumGain))
		m.infoTextRow("Album peak", fmt.Sprintf("%.6f", track.ReplayGain.AlbumPeak))
	}
}

func (m *Model) showTrackInfo(track *mediaprovider.Track) {
	m.resetInfo(track.Title)
	m.extras.infoTrack.Set(track)
	m.extras.infoKind.Set("track")
	m.extras.infoCoverID.Set(track.CoverArtID)
	m.extras.infoCopyText.Set(track.FilePath)
	var b strings.Builder
	add := func(label, value string) {
		if value != "" {
			fmt.Fprintf(&b, "%s: %s\n\n", m.L(label), value)
		}
	}
	add("Album", track.Album)
	add("Artist", strings.Join(track.ArtistNames, ", "))
	add("Album artist", strings.Join(track.AlbumArtistNames, ", "))
	add("Composer", strings.Join(track.ComposerNames, ", "))
	add("Genres", strings.Join(track.Genres, ", "))
	add("Track number", fmt.Sprintf("%d", track.TrackNumber))
	add("Disc number", fmt.Sprintf("%d", track.DiscNumber))
	add("Year", fmt.Sprintf("%d", track.Year))
	add("Duration", formatTrackDuration(track.Duration))
	add("Comment", track.Comment)
	if track.BPM > 0 {
		add("BPM", fmt.Sprintf("%d", track.BPM))
	}
	add("Content type", track.ContentType)
	add("File type", track.Extension)
	add("File path", track.FilePath)
	if track.BitRate > 0 {
		add("Bit rate", fmt.Sprintf("%d kbps", track.BitRate))
	}
	if track.SampleRate > 0 {
		add("Sample rate", fmt.Sprintf("%d Hz", track.SampleRate))
	}
	if track.BitDepth > 0 {
		add("Bit depth", strconv.Itoa(track.BitDepth))
	}
	if track.Channels > 0 {
		add("Channels", strconv.Itoa(track.Channels))
	}
	add("Size", formatBytes(track.Size))
	add("Play count", strconv.Itoa(track.PlayCount))
	if !track.LastPlayed.IsZero() {
		add("Last played", track.LastPlayed.Format(time.RFC1123))
	}
	if !track.DateAdded.IsZero() {
		add("Date added", track.DateAdded.Format(time.RFC1123))
	}
	if track.Rating > 0 {
		add("Rating", strconv.Itoa(track.Rating))
	}
	if track.ReplayGain.TrackGain != 0 || track.ReplayGain.TrackPeak > 0 {
		add("Track gain", fmt.Sprintf("%.2f dB", track.ReplayGain.TrackGain))
		add("Track peak", fmt.Sprintf("%.6f", track.ReplayGain.TrackPeak))
	}
	if track.ReplayGain.AlbumGain != 0 || track.ReplayGain.AlbumPeak > 0 {
		add("Album gain", fmt.Sprintf("%.2f dB", track.ReplayGain.AlbumGain))
		add("Album peak", fmt.Sprintf("%.6f", track.ReplayGain.AlbumPeak))
	}
	m.extras.infoBody.Set(b.String())
	m.extras.infoOpen.Set(true)
}

func formatBytes(size int64) string {
	value := float64(size)
	suffix := "B"
	switch {
	case size > 1_000_000_000:
		value /= 1_000_000_000
		suffix = "GB"
	case size > 1_000_000:
		value /= 1_000_000
		suffix = "MB"
	case size > 1_000:
		value /= 1_000
		suffix = "KB"
	}
	format := "%0.2f"
	if value >= 100 {
		format = "%0.0f"
	} else if value >= 10 {
		format = "%0.1f"
	}
	return fmt.Sprintf(format+" %s", value, suffix)
}

func (m *Model) setAlbumInfoLinks(info *mediaprovider.AlbumInfo) {
	var links []infoLink
	if info.LastFmUrl != "" {
		links = append(links, infoLink{Label: "Last.fm", URL: info.LastFmUrl})
	}
	if info.MusicBrainzID != "" {
		links = append(links, infoLink{Label: "MusicBrainz", URL: "https://musicbrainz.org/release/" + info.MusicBrainzID})
	}
	m.setInfoLinks(links)
}

func (m *Model) showAlbumInfo(album *mediaprovider.Album) {
	m.resetInfo(album.Name)
	m.extras.infoKind.Set("album")
	m.extras.infoCoverID.Set(album.CoverArtID)
	m.status.Set(m.L("Loading") + "…")
	go func() {
		info, err := m.App.ServerManager.Server.GetAlbumInfo(album.ID)
		m.post(func() {
			m.status.Set("")
			if err != nil {
				m.actionDone(m.L("Album info not available"), err)
				return
			}
			var b strings.Builder
			b.WriteString(plainTextHTML(info.Notes))
			m.setAlbumInfoLinks(info)
			if b.Len() == 0 {
				b.WriteString(m.L("Album info not available"))
			}
			m.extras.infoBody.Set(b.String())
			m.extras.infoOpen.Set(true)
		})
	}()
}

func (m *Model) showArtistInfo(artist *mediaprovider.Artist) {
	m.resetInfo(artist.Name)
	m.extras.infoKind.Set("artist")
	m.extras.infoCoverID.Set(artist.CoverArtID)
	m.status.Set(m.L("Loading") + "…")
	go func() {
		info, err := m.App.ServerManager.Server.GetArtistInfo(artist.ID)
		if err != nil {
			m.post(func() {
				m.status.Set("")
				m.actionDone(m.L("Artist biography not available."), err)
			})
			return
		}
		var img image.Image
		if info.ImageURL != "" {
			img, _ = m.App.ImageManager.FetchAndCacheArtistImage(artist.ID, info.ImageURL)
		}
		m.post(func() {
			m.status.Set("")
			var b strings.Builder
			b.WriteString(plainTextHTML(info.Biography))
			var links []infoLink
			if info.LastFMUrl != "" {
				links = append(links, infoLink{Label: "Last.fm", URL: info.LastFMUrl})
			}
			if info.ImageURL != "" {
				links = append(links, infoLink{Label: "Image", URL: info.ImageURL})
			}
			m.setInfoLinks(links)
			if len(info.SimilarArtists) > 0 {
				names := make([]string, len(info.SimilarArtists))
				for i, similar := range info.SimilarArtists {
					names[i] = similar.Name
				}
				fmt.Fprintf(&b, "\n\n%s: %s", m.L("Similar artists"), strings.Join(names, ", "))
			}
			if b.Len() == 0 {
				b.WriteString(m.L("Artist biography not available."))
			}
			m.extras.infoBody.Set(b.String())
			if img != nil {
				m.extras.infoImage.Set(mygoUI.NewBitmap(img))
			}
			m.extras.infoOpen.Set(true)
		})
	}()
}

func plainTextHTML(value string) string {
	tokenizer := html.NewTokenizer(strings.NewReader(value))
	var text strings.Builder
	for {
		token := tokenizer.Next()
		if token == html.ErrorToken {
			break
		}
		if token == html.TextToken {
			text.WriteString(tokenizer.Token().Data)
		}
	}
	return text.String()
}

func (m *Model) showDetailImage() {
	if img := m.extras.detailArtistImage.Peek(); img != nil {
		m.extras.infoImage.Set(img)
		m.extras.infoCoverID.Set("")
		m.extras.coverOpen.Set(true)
		return
	}
	m.showCover(m.detailCoverID.Peek())
}

func (m *Model) showCover(coverID string) {
	if coverID == "" {
		return
	}
	loader := m.fullCoverLoader
	if loader == nil && m.App != nil && m.App.ImageManager != nil {
		loader = m.App.ImageManager.GetFullSizeCoverArtAsync
	}
	if loader == nil {
		return
	}

	m.coverGeneration++
	generation := m.coverGeneration
	if m.coverCancel != nil {
		m.coverCancel()
		m.coverCancel = nil
	}
	m.extras.infoImage.Set(nil)
	m.extras.infoCoverID.Set(coverID)
	m.extras.coverOpen.Set(false)
	m.coverCancel = loader(coverID, func(img image.Image, err error) {
		m.post(func() {
			if generation != m.coverGeneration || coverID != m.extras.infoCoverID.Peek() {
				return
			}
			m.coverCancel = nil
			if err != nil {
				m.extras.infoCoverID.Set("")
				m.actionDone(m.L("Cover"), err)
				return
			}
			if img == nil {
				m.extras.infoCoverID.Set("")
				return
			}
			m.extras.infoImage.Set(mygoUI.NewBitmap(img))
			m.extras.infoCoverID.Set("")
			m.extras.coverOpen.Set(true)
		})
	})
}

func (m *Model) infoDialogs() {
	m.infoDialog()
	m.shareDialog()
	m.coverDialog()
}

func (m *Model) infoDialog() {
	mygoUI.Dialog(m.extras.infoOpen, func(panel mygoUI.Element) {
		panel.Label(m.extras.infoTitle.Peek()).Style(s.Width(680), s.MaxWidth(680), s.MaxHeight(760), s.Padding(20))
		mygoUI.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			mygoUI.Text(m.extras.infoTitle).Style(s.FontSize(22), s.FontWeight(s.Bold), s.Width(s.Fill))
			mygoUI.Show(func() bool {
				return m.extras.infoImage.Get() != nil || m.extras.infoCoverID.Get() != ""
			}, func() {
				mygoUI.Row().Style(s.Gap(12), s.Align(s.Start)).Children(func() {
					mygoUI.Show(func() bool { return m.extras.infoImage.Get() != nil }, func() {
						mygoUI.Image(m.extras.infoImage).Fit(mygoUI.Contain).Style(s.Width(160), s.Height(160), m.imageRadius())
					}, func() {
						mygoUI.Image(m.dynamicCover(m.extras.infoCoverID)).Fit(mygoUI.Cover).Style(s.Width(160), s.Height(160), m.imageRadius())
					})
					mygoUI.Text(m.L("Show info")).Style(mutedStyle)
				})
			})
			mygoUI.Show(func() bool {
				return m.extras.infoKind.Get() == "track" && m.extras.infoTrack.Get() != nil
			}, func() {
				mygoUI.ScrollView().Style(s.Width(s.Fill), s.Height(480), scrollbarReserveStyle).Children(func() {
					m.trackInfoContent(m.extras.infoTrack.Peek())
				})
			}, func() {
				mygoUI.ScrollView().Style(s.Width(s.Fill), s.Height(480), scrollbarReserveStyle).Children(func() {
					mygoUI.Text(m.extras.infoBody).Style(s.Width(s.Fill)).Selectable()
				})
			})
			mygoUI.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.Wrap(true)).Children(func() {
				mygoUI.Show(func() bool { return m.extras.infoCopyText.Get() != "" }, func() {
					mygoUI.Button(m.L("Copy file path")).OnClick(func() {
						mygo.Clipboard.WriteText(m.extras.infoCopyText.Peek())
						m.actionDone(m.L("Copied"), nil)
					})
				})
				mygoUI.For(m.extras.infoLinks, func(link infoLink) string { return link.URL }, func(link infoLink) {
					mygoUI.Button(link.Label).OnClick(func() { m.openInfoURL(link.URL) })
				})
				mygoUI.Show(func() bool {
					return len(m.extras.infoLinks.Get()) == 0 && m.extras.infoURL.Get() != ""
				}, func() {
					mygoUI.Button(m.L("Open URL")).OnClick(func() { m.openInfoURL(m.extras.infoURL.Peek()) })
				})
				mygoUI.PrimaryButton(m.L("Close")).OnClick(func() { m.extras.infoOpen.Set(false) })
			})
		})
	})
}

func (m *Model) shareDialog() {
	mygoUI.Dialog(m.extras.shareOpen, func(panel mygoUI.Element) {
		panel.Label(m.L("Share content")).Style(s.Width(520), s.Padding(20))
		mygoUI.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			mygoUI.Text(m.L("Share content")).Style(s.FontSize(22), s.FontWeight(s.Bold))
			mygoUI.Text(m.extras.shareURL).Style(s.Width(s.Fill)).Selectable()
			mygoUI.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
				mygoUI.Button(m.L("Copy")).OnClick(func() {
					mygo.Clipboard.WriteText(m.extras.shareURL.Peek())
					m.actionDone(m.L("Copied"), nil)
				})
				mygoUI.Button(m.L("Open URL")).OnClick(func() { m.openExternal(m.extras.shareURL.Peek()) })
				mygoUI.PrimaryButton(m.L("Close")).OnClick(func() { m.extras.shareOpen.Set(false) })
			})
		})
	})
}

func (m *Model) coverDialog() {
	mygoUI.Dialog(m.extras.coverOpen, func(panel mygoUI.Element) {
		panel.Label(m.L("Cover")).Style(s.Width(760), s.MaxWidth(760), s.Padding(16))
		mygoUI.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			mygoUI.Show(func() bool { return m.extras.infoImage.Get() != nil }, func() {
				mygoUI.Image(m.extras.infoImage).Fit(mygoUI.Contain).Style(s.Width(720), s.Height(650))
			}, func() {
				mygoUI.Image(m.dynamicCover(m.extras.infoCoverID)).Fit(mygoUI.Contain).Style(s.Width(720), s.Height(650))
			})
			mygoUI.PrimaryButton(m.L("Close")).OnClick(func() { m.extras.coverOpen.Set(false) })
		})
	})
}
