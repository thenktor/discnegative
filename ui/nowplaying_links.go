package ui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

const nowPlayingCardGap = 12

func nowPlayingActionsVisible(item mediaprovider.MediaItem, disableFavorites, disableRatings bool) bool {
	if _, ok := item.(*mediaprovider.Track); !ok {
		return false
	}
	return !disableFavorites || !disableRatings
}

func (m *Model) nowPlayingCoverCard() {
	side := mygoUI.NewSignal(float32(300))
	sideLength := func() s.Length { return s.Px(side.Get()) }
	var card, title, artist, album, actions mygoUI.Element
	card = mygoUI.Column().Label("now-playing-card").Style(
		s.Width(s.Percent(80)), s.Height(s.Percent(80)),
		s.MinWidth(0), s.MinHeight(0), s.Gap(nowPlayingCardGap), s.Justify(s.Center),
	)
	card.Children(func() {
		mygoUI.Dynamic(func() {
			item := m.nowPlaying.Get()
			thumbnail := m.dynamicCover(m.nowCoverID)
			source := thumbnail
			if m.nowBackground != nil {
				fullImage := m.nowBackground.fullImage
				source = func() mygoUI.ImageSource {
					if img := fullImage.Get(); img != nil {
						return img
					}
					return thumbnail()
				}
			}
			m.coverViewSource(source, itemCoverPlaceholder(item),
				func() { m.showCover(m.nowCoverID.Peek()) }, nil).
				Label("now-playing-cover").
				Style(s.Width(sideLength), s.Height(sideLength), s.AlignSelf(s.Center))
		})
		title = mygoUI.Text(func() string {
			if item := m.nowPlaying.Get(); item != nil {
				return item.Metadata().Name
			}
			return m.L("Nothing playing")
		}).Label("now-playing-title").Style(
			s.Width(sideLength), s.AlignSelf(s.Center), s.SingleLine(true), s.FontSize(fyneSubHeadingSize),
		)
		artist = mygoUI.Row().Label("now-playing-artist").
			Hidden(func() bool { return m.nowPlaying.Get() == nil }).
			Style(s.Width(sideLength), s.AlignSelf(s.Center), s.FontSize(fyneSubSubHeadingSize), s.Overflow(s.Clip)).
			Children(func() {
				mygoUI.Dynamic(func() {
					if item := m.nowPlaying.Get(); item != nil {
						meta := item.Metadata()
						m.multiRouteLinks(meta.Artists, meta.ArtistIDs, "artist:", s.SingleLine(true))
					}
				})
			})
		album = mygoUI.Row().Label("now-playing-album").
			Hidden(func() bool { return m.nowPlaying.Get() == nil }).
			Style(s.Width(sideLength), s.AlignSelf(s.Center), s.FontSize(fyneSubSubHeadingSize), s.Overflow(s.Clip)).
			Children(func() {
				mygoUI.Dynamic(func() {
					item := m.nowPlaying.Get()
					if item == nil {
						return
					}
					meta := item.Metadata()
					label := meta.Album
					if track, ok := item.(*mediaprovider.Track); ok && track.Year > 0 && m.extras.settingsShowYears.Get() {
						label = fmt.Sprintf("%s (%d)", label, track.Year)
					}
					if meta.AlbumID != "" {
						m.routeLink(label, "album:"+meta.AlbumID).Style(s.SingleLine(true))
					} else if label != "" {
						mygoUI.Text(label).Style(s.SingleLine(true))
					}
				})
			})
		actions = mygoUI.Row().Label("now-playing-actions").
			Hidden(func() bool {
				return !nowPlayingActionsVisible(m.nowPlaying.Get(), m.extras.settingsDisableFavorites.Get(), m.extras.settingsDisableRatings.Get())
			}).
			Style(s.Width(sideLength), s.AlignSelf(s.Center), s.Justify(s.Center), s.Gap(8), s.Align(s.Center), s.Overflow(s.Clip)).
			Children(func() {
				mygoUI.Show(func() bool {
					item := m.nowPlaying.Get()
					_, ok := item.(*mediaprovider.Track)
					return ok && !m.extras.settingsDisableFavorites.Get()
				}, func() {
					dynamicIconButton(m.nowPlayingFavoriteIcon, m.L("Favorite"), m.toggleNowPlayingFavorite)
				})
				mygoUI.Show(func() bool {
					item := m.nowPlaying.Get()
					_, ok := item.(*mediaprovider.Track)
					return ok && !m.extras.settingsDisableRatings.Get()
				}, func() {
					m.nowPlayingRatingMenu()
				})
			})
	})
	mygoUI.AfterFrame(func() {
		bounds := card.LayoutBounds()
		item := m.nowPlaying.Peek()
		captions := []struct {
			element mygoUI.Element
			visible bool
		}{
			{title, true},
			{artist, item != nil},
			{album, item != nil},
			{actions, nowPlayingActionsVisible(item, m.extras.settingsDisableFavorites.Peek(), m.extras.settingsDisableRatings.Peek())},
		}
		captionsHeight := float32(0)
		visible := 0
		for _, caption := range captions {
			if !caption.visible {
				continue
			}
			captionsHeight += caption.element.LayoutBounds().H
			visible++
		}
		if visible > 0 {
			// There is one gap between the cover and the first caption and
			// one between each pair of captions.
			captionsHeight += float32(visible) * nowPlayingCardGap
		}
		side.Set(max(0, min(bounds.W, bounds.H-captionsHeight)))
	})
}

func (m *Model) nowPlayingContentCard() {
	mygoUI.Column().Style(s.Width(s.Percent(80)), s.Height(s.Percent(80)), s.MinWidth(0), s.MinHeight(0), s.Padding(12), s.Gap(8), m.themeBackground("NowPlayingPanel"), s.Radius(8)).Children(func() {
		mygoUI.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.FontSize(fyneTextSize)).Children(func() {
			m.tabLink(m.L("Lyrics"), func() bool { return m.detailTab.Get() == 0 }, func() {
				m.detailTab.Set(0)
				m.rememberRouteTab(routeNowPlaying)
			})
			m.tabLink(m.L("Related"), func() bool { return m.detailTab.Get() == 1 }, func() {
				m.detailTab.Set(1)
				m.rememberRouteTab(routeNowPlaying)
			})
		})
		mygoUI.TabPanels(m.detailTab,
			m.lyricsView,
			m.relatedList,
		).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
	})
}

func (m *Model) nowPlayingMenu(menu *mygoUI.Menu) {
	menu.Item(m.L("Add to playlist") + "…").OnClick(func() {
		if track := m.currentTrack(); track != nil {
			m.openPlaylistPicker([]string{track.ID})
		}
	})
	menu.Item(m.L("Show info") + "…").OnClick(func() {
		if track := m.currentTrack(); track != nil {
			m.showTrackInfo(track)
		}
	})
	menu.Item(m.L("Share") + "…").OnClick(func() {
		if item := m.nowPlaying.Peek(); item != nil {
			m.showShare(item.Metadata().ID)
		}
	})
	if track := m.currentTrack(); track != nil {
		menu.Item(m.L("Play song radio")).OnClick(func() { m.playSongRadio(track) })
	}
}

func (m *Model) nowPlayingRatingMenu() {
	mygoUI.MenuButton("", func(menu *mygoUI.Menu) {
		for rating := 0; rating <= 5; rating++ {
			rating := rating
			menu.Item(fmt.Sprintf("%d", rating)).OnClick(func() {
				if track := m.currentTrack(); track != nil {
					m.setTrackRating([]*mediaprovider.Track{track}, rating)
				}
			})
		}
	}).Label(m.L("Set rating")).Tooltip(m.L("Set rating")).Children(func() {
		mygoUI.Dynamic(func() {
			item := m.nowPlaying.Get()
			track, _ := item.(*mediaprovider.Track)
			if track != nil && track.Rating > 0 {
				ratingIndicator(track.Rating)
			} else {
				iconIndicator(iconStarOutline, 20)
			}
		})
	})
}
