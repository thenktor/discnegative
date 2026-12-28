package ui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func (m *Model) playerBar() {
	mygoUI.Column().Style(s.Width(s.Fill), s.Padding(6, 4, 8, 4), s.Background(s.Palette.Surface)).Children(func() {
		mygoUI.Row().Style(s.Width(s.Fill), s.Gap(4), s.Align(s.Stretch)).Children(func() {
			m.playerNowPlayingCard()
			mygoUI.Column().Label("player-controls").Style(s.Width(s.Percent(40)), s.MinWidth(300), s.NoShrink(true), s.Gap(2), s.Justify(s.Center)).Children(func() {
				mygoUI.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
					mygoUI.Text(func() string { return formatDuration(m.position.Get()) }).Style(s.Width(55), s.NoShrink(true), s.FontSize(fyneTextSize), m.monoStyle(), s.TextAlign(s.Start))
					mygoUI.Slider(m.seek, 0, 100).Label(m.L("Seek")).
						Disabled(func() bool { return m.duration.Get() <= 0 }).
						OnChange(func() { m.App.PlaybackManager.SeekFraction(m.seek.Peek() / 100) }).
						Style(s.Grow(1))
					mygoUI.Text(func() string { return formatDuration(m.duration.Get()) }).Style(s.Width(55), s.NoShrink(true), s.FontSize(fyneTextSize), s.TextAlign(s.End), m.monoStyle())
				})
				mygoUI.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Gap(8), s.Align(s.Center)).Children(func() {
					iconButton(iconShuffle, m.L("Shuffle"), func() { m.App.PlaybackManager.SetShuffle(!m.shuffle.Peek()) }).Style(s.Dynamic(func() s.Attr {
						if m.shuffle.Get() {
							return s.TextColor(s.Palette.Accent)
						}
						return s.Attr{}
					}))
					iconButton(iconSkipBack, m.L("Previous"), m.App.PlaybackManager.SeekBackOrPrevious).
						Disabled(func() bool { return len(m.queue.Get()) == 0 })
					primaryDynamicIconButton(m.playPauseIcon, m.L("Play")+" / "+m.L("Pause"), m.App.PlaybackManager.PlayPause).
						Disabled(func() bool { return m.nowPlaying.Get() == nil && len(m.queue.Get()) == 0 })
					iconButton(iconSkipForward, m.L("Next"), m.App.PlaybackManager.SeekNext).
						Disabled(func() bool { return len(m.queue.Get()) == 0 })
					dynamicIconButton(m.repeatIcon, m.L("Repeat"), m.App.PlaybackManager.SetNextLoopMode).Style(s.Dynamic(func() s.Attr {
						if backend.LoopMode(m.loopMode.Get()) != backend.LoopNone {
							return s.TextColor(s.Palette.Accent)
						}
						return s.Attr{}
					}))
				})
			})
			mygoUI.Column().Label("player-aux").Style(s.Grow(1), s.MinWidth(150), s.Gap(4), s.Align(s.End), s.Justify(s.Center)).Children(func() {
				mygoUI.Row().Style(s.Justify(s.End), s.Gap(4), s.Align(s.Center)).Children(func() {
					dynamicIconButton(m.volumeIcon, m.L("Mute"), m.toggleMute)
					mygoUI.Slider(m.volume, 0, 100).Label(m.L("Volume")).
						OnChange(func() { m.App.PlaybackManager.SetVolume(int(m.volume.Peek())) }).
						Style(s.Width(100))
				})
				mygoUI.Row().Style(s.Justify(s.End)).Children(func() {
					iconButton(iconInfinity, m.L("Endless play"), m.toggleEndless).Style(s.Dynamic(func() s.Attr {
						if m.extras.endless.Get() {
							return s.TextColor(s.Palette.Accent)
						}
						return s.Attr{}
					}))
				})
			})
		})
	})
}

const (
	playerCaptionRowHeight = 26
	playerCaptionGap       = 2
)

func (m *Model) playerNowPlayingCard() {
	mygoUI.Row().Label("player-now-playing").Style(s.Grow(1), s.MinWidth(220), s.Gap(8), s.Align(s.Center)).Children(func() {
		mygoUI.Dynamic(func() {
			item := m.nowPlaying.Get()
			m.coverView(func() string { return m.nowCoverID.Get() }, itemCoverPlaceholder(item),
				func() { m.navigate(routeNowPlaying) }, nil).Style(s.Width(85), s.Height(85), s.NoShrink(true)).Label("player-cover")
		})
		mygoUI.Column().Label("player-captions").Style(s.Grow(1), s.MinWidth(0), s.Gap(playerCaptionGap)).Children(func() {
			mygoUI.Row().Label("player-track").Style(s.Width(s.Fill), s.Height(playerCaptionRowHeight), s.Gap(4), s.Align(s.Center)).Children(func() {
				m.routeLinkFunc(func() string {
					if item := m.nowPlaying.Get(); item != nil {
						return item.Metadata().Name
					}
					return m.L("Nothing playing")
				}, func() string { return routeNowPlaying }).Style(s.SingleLine(true), s.MinWidth(0), s.FontWeight(s.Bold))
				iconMenuButton(iconMoreVertical, m.L("Actions"), m.nowPlayingMenu).Style(s.NoShrink(true))
			})
			mygoUI.Row().Label("player-artist").Style(s.Width(s.Fill), s.Height(playerCaptionRowHeight), s.Align(s.Center), s.Overflow(s.Clip)).Children(func() {
				mygoUI.Dynamic(func() {
					m.mediaArtistLinks(m.nowPlaying.Get())
				})
			})
			mygoUI.Dynamic(func() {
				item := m.nowPlaying.Get()
				if item == nil {
					return
				}
				meta := item.Metadata()
				mygoUI.Row().Label("player-album").Style(s.Width(s.Fill), s.Height(playerCaptionRowHeight), s.FontSize(fyneTextSize), s.Align(s.Center), s.Overflow(s.Clip)).Children(func() {
					if meta.AlbumID != "" {
						m.routeLink(meta.Album, "album:"+meta.AlbumID).Style(s.SingleLine(true), s.MinWidth(0))
					} else if meta.Album != "" {
						mygoUI.Text(meta.Album).Style(s.FontSize(fyneTextSize), s.SingleLine(true), s.MinWidth(0))
					}
					if track, ok := item.(*mediaprovider.Track); ok && track.Year > 0 {
						mygoUI.Show(func() bool { return m.extras.settingsShowYears.Get() }, func() {
							mygoUI.Text(fmt.Sprintf(" (%d)", track.Year)).Style(s.FontSize(fyneTextSize), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.NoShrink(true)).Label("player-album-year")
						})
					}
				})
			})
		})
	})
}
