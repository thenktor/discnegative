package ui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
	"github.com/thenktor/discnegative/backend/player"
	mpvplayer "github.com/thenktor/discnegative/backend/player/mpv"
)

func nowPlayingInitialTab(initialView string) int {
	if initialView == "Related" {
		return 1
	}
	// Fyne maps both Lyrics and the legacy Play Queue value to tab zero.
	return 0
}

func nowPlayingInitialViewSetting(initialView string) string {
	if nowPlayingInitialTab(initialView) == 1 {
		return "Related"
	}
	return "Lyrics"
}

func favoritesInitialTab(initialView string) int {
	switch initialView {
	case "Artists":
		return 1
	case "Songs", "Tracks":
		return 2
	default:
		return 0
	}
}

func favoritesInitialView(tab int) string {
	switch tab {
	case 1:
		return "Artists"
	case 2:
		return "Songs"
	default:
		return "Albums"
	}
}

func (m *Model) routeShown(route string) {
	state := m.pageState(route)
	if route != routeNowPlaying {
		if !state.loaded {
			m.configureNewRoute(route)
			kind, _, _ := strings.Cut(route, ":")
			switch kind {
			case routeFavorites:
				m.detailTab.Set(favoritesInitialTab(m.App.Config.FavoritesPage.InitialView))
			case routePlaylists:
				mode := strings.ToLower(m.App.Config.PlaylistsPage.InitialView)
				if mode == "" {
					mode = "list"
				}
				m.extras.viewMode.Set(mode)
			case "artist":
				switch m.App.Config.ArtistPage.InitialView {
				case "All Tracks":
					m.detailTab.Set(2)
				case "Top Tracks":
					m.detailTab.Set(1)
				default:
					m.detailTab.Set(0)
				}
			}
		}
		if route == routeSettings {
			m.loadAudioDevices()
		}
		return
	}
	if state.loaded {
		m.detailTab.Set(state.tab)
	} else {
		m.detailTab.Set(nowPlayingInitialTab(m.App.Config.NowPlayingConfig.InitialView))
	}
	m.updateNowPlayingBackground(false)
	m.updateRelated()
	m.fetchLyrics()
	m.savePageState(route)
}

func (m *Model) rememberRouteTab(route string) {
	tab := m.detailTab.Peek()
	m.pageState(route).tab = tab
	kind, _, _ := strings.Cut(route, ":")
	switch kind {
	case routeFavorites:
		m.App.Config.FavoritesPage.InitialView = favoritesInitialView(tab)
	case "artist":
		switch tab {
		case 1:
			m.App.Config.ArtistPage.InitialView = "Top Tracks"
		case 2:
			m.App.Config.ArtistPage.InitialView = "All Tracks"
		default:
			m.App.Config.ArtistPage.InitialView = "Discography"
		}
	case routeNowPlaying:
		if tab == 1 {
			m.App.Config.NowPlayingConfig.InitialView = "Related"
		} else {
			m.App.Config.NowPlayingConfig.InitialView = "Lyrics"
		}
		m.extras.settingsNowPlayingInitialView.Set(m.App.Config.NowPlayingConfig.InitialView)
	}
	m.saveConfig()
	m.rememberPageControls(route)
}

func (m *Model) favoritesTabChanged(route string) {
	m.rememberRouteTab(route)
	state := m.pageState(route)
	state.loaded = false
	state.searchBase = nil
	state.scroll = mygoUI.NewScrollState()
	m.clearRouteContent()
	m.loadRoute(route)
}

func (m *Model) updateScreenBlanking() {
	enabled := m.route.Get() == routeNowPlaying && m.extras.settingsPreventScreensaver.Get()
	if enabled && m.extras.blankingRelease == nil {
		m.extras.blankingRelease = mygo.Power.KeepAwake("DiscNegative Now Playing", true)
	} else if !enabled && m.extras.blankingRelease != nil {
		m.extras.blankingRelease()
		m.extras.blankingRelease = nil
	}
}

func (m *Model) currentTrack() *mediaprovider.Track {
	track, _ := m.nowPlaying.Peek().(*mediaprovider.Track)
	return track
}

func (m *Model) nowPlayingView() {
	mygoUI.Box().Style(fillStyle, m.themeBackground("PageBackground")).Children(func() {
		m.nowPlayingBackgroundLayers()
		mygoUI.Column().Style(fillStyle).Children(func() {
			nowPlayingMainContent(m.nowPlayingCoverCard, m.nowPlayingContentCard)
		})
	})
}

func nowPlayingMainContent(left, right func()) {
	mygoUI.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
		nowPlayingPercentCell(left)
		nowPlayingPercentCell(right)
	})
}

func nowPlayingPercentCell(content func()) {
	mygoUI.Box().Style(
		s.Width(s.Percent(50)), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0),
		s.Align(s.Center), s.Justify(s.Center),
	).Children(content)
}

func formatNowPlayingMediaInfo(info mpvplayer.MediaInfo) string {
	codec := info.Codec
	if len(codec) <= 4 && !strings.EqualFold(codec, "opus") {
		codec = strings.ToUpper(codec)
	}
	return fmt.Sprintf("%s %g kHz, %d kbps", codec, float64(info.Samplerate)/1000, info.Bitrate/1000)
}

func (m *Model) updateMediaInfo() {
	if m.App == nil || m.App.PlaybackManager == nil || m.mediaInfo == nil {
		return
	}
	current := m.App.PlaybackManager.CurrentPlayer()
	mpv, ok := current.(*mpvplayer.Player)
	if !ok {
		m.mediaInfo.Set("")
		return
	}
	info, err := mpv.GetMediaInfo()
	if err != nil {
		m.mediaInfo.Set("")
		return
	}
	m.mediaInfo.Set(formatNowPlayingMediaInfo(info))
}

func (m *Model) nowPlayingStatusText() string {
	if m.mediaInfo != nil {
		if info := m.mediaInfo.Get(); info != "" {
			return info
		}
	}
	return m.playbackStateText()
}

func (m *Model) nowPlayingLoading() bool {
	if m.detailTab != nil && m.detailTab.Get() == 1 {
		return m.relatedLoad != nil && m.relatedLoad.Get()
	}
	return m.lyricsLoad != nil && m.lyricsLoad.Get()
}

func (m *Model) globalStatusText() (left, right string) {
	status := ""
	if m.status != nil {
		status = m.status.Get()
	}
	loading := m.loading != nil && m.loading.Get()
	if m.route != nil && m.route.Peek() == routeNowPlaying {
		right = status
		if loading || m.nowPlayingLoading() {
			right = m.L("Loading") + "…"
		}
		return m.nowPlayingStatusText(), right
	}
	if loading && !m.serverPageSearchLoading() {
		return status, m.L("Loading") + "…"
	}
	return status, ""
}

func (m *Model) globalStatusNeeded() bool {
	if m.status != nil && m.status.Get() != "" {
		return true
	}
	if m.serverPageSearchLoading() {
		return false
	}
	return m.loading != nil && m.loading.Get()
}

func (m *Model) globalStatusHidden() bool {
	if m.route != nil && m.route.Peek() == routeNowPlaying {
		return false
	}
	return !m.globalStatusNeeded()
}

func (m *Model) globalStatusBar() {
	mygoUI.Row().Label("status-bar").Hidden(m.globalStatusHidden).Style(
		s.Height(26), s.Padding(4, 16), s.Align(s.Center), s.BorderColor(s.Palette.Border),
		s.Dynamic(func() s.Attr {
			if m.route != nil && m.route.Get() == routeNowPlaying {
				return s.Of(
					s.Position(s.Relative), s.Width(s.Fill),
					s.BorderWidth(1, 0, 0, 0), s.Radius(0),
				)
			}
			return s.Of(
				s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0),
				s.Background(s.Palette.Surface),
				s.BorderWidth(1, 0, 0, 0), s.Radius(0),
			)
		}),
	).Children(func() {
		mygoUI.Text(func() string {
			left, _ := m.globalStatusText()
			return left
		}).Style(
			s.Grow(1), s.MinWidth(0), s.SingleLine(true),
			s.FontSize(fyneTextSize), s.TextColor(s.Palette.TextMuted), m.monoStyle(),
		)
		mygoUI.Text(func() string {
			_, right := m.globalStatusText()
			return right
		}).Style(
			s.NoShrink(true), s.SingleLine(true),
			s.FontSize(fyneTextSize), s.TextColor(s.Palette.TextMuted), m.monoStyle(),
		)
	})
}

func (m *Model) playbackStateText() string {
	switch player.State(m.extras.playbackState.Get()) {
	case player.Playing:
		return m.L("Playing")
	case player.Paused:
		return m.L("Paused")
	default:
		return m.L("Stopped")
	}
}
