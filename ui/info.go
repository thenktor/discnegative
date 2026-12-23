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
}

func (m *Model) showTrackInfo(track *mediaprovider.Track) {
	m.resetInfo(track.Title)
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
	if size <= 0 {
		return ""
	}
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}
	div, exp := int64(unit), 0
	for n := size / unit; n >= unit && exp < 5; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(size)/float64(div), "KMGTPE"[exp])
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
			if info.LastFmUrl != "" {
				fmt.Fprintf(&b, "\n\nLast.fm: %s", info.LastFmUrl)
				m.extras.infoURL.Set(info.LastFmUrl)
			}
			if info.MusicBrainzID != "" {
				url := "https://musicbrainz.org/release/" + info.MusicBrainzID
				fmt.Fprintf(&b, "\nMusicBrainz: %s", url)
				if m.extras.infoURL.Peek() == "" {
					m.extras.infoURL.Set(url)
				}
			}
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
			if info.LastFMUrl != "" {
				fmt.Fprintf(&b, "\n\nLast.fm: %s", info.LastFMUrl)
				m.extras.infoURL.Set(info.LastFMUrl)
			}
			if info.ImageURL != "" {
				fmt.Fprintf(&b, "\nImage: %s", info.ImageURL)
			}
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
			mygoUI.ScrollView().Style(s.Width(s.Fill), s.Height(480)).Children(func() {
				mygoUI.Text(m.extras.infoBody).Style(s.Width(s.Fill)).Selectable()
			})
			mygoUI.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.Wrap(true)).Children(func() {
				mygoUI.Show(func() bool { return m.extras.infoCopyText.Get() != "" }, func() {
					mygoUI.Button(m.L("Copy file path")).OnClick(func() {
						mygo.Clipboard.WriteText(m.extras.infoCopyText.Peek())
						m.actionDone(m.L("Copied"), nil)
					})
				})
				mygoUI.Show(func() bool { return m.extras.infoURL.Get() != "" }, func() {
					mygoUI.Button(m.L("Open URL")).OnClick(func() { m.openExternal(m.extras.infoURL.Peek()) })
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
