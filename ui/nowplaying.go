package ui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
	"github.com/thenktor/discnegative/backend/player"
)

func (m *Model) routeShown(route string) {
	state := m.pageState(route)
	if route != routeNowPlaying {
		if !state.loaded {
			m.configureNewRoute(route)
			kind, _, _ := strings.Cut(route, ":")
			switch kind {
			case routeFavorites:
				switch m.App.Config.FavoritesPage.InitialView {
				case "Albums":
					m.detailTab.Set(1)
				case "Artists":
					m.detailTab.Set(2)
				default:
					m.detailTab.Set(0)
				}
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
		switch m.App.Config.NowPlayingConfig.InitialView {
		case "Related":
			m.detailTab.Set(1)
		default:
			m.detailTab.Set(0)
		}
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
		switch tab {
		case 1:
			m.App.Config.FavoritesPage.InitialView = "Albums"
		case 2:
			m.App.Config.FavoritesPage.InitialView = "Artists"
		default:
			m.App.Config.FavoritesPage.InitialView = "Tracks"
		}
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
	m.App.SaveConfigFile()
	m.rememberPageControls(route)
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
			m.nowPlayingStatusBar()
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

func (m *Model) nowPlayingStatusText() string {
	return fmt.Sprintf("%s · %s / %s", m.playbackStateText(), formatDuration(m.position.Get()), formatDuration(m.duration.Get()))
}

func (m *Model) nowPlayingLoading() bool {
	if m.detailTab.Get() == 1 {
		return m.relatedLoad.Get()
	}
	return m.lyricsLoad.Get()
}

func (m *Model) nowPlayingStatusBar() {
	mygoUI.Row().Label("now-playing-status").Style(
		s.Width(s.Fill), s.Height(26), s.Padding(4, 16), s.Align(s.Center),
	).Children(func() {
		mygoUI.Text(m.nowPlayingStatusText).Style(
			s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.FontSize(fyneTextSize), m.monoStyle(),
		)
		mygoUI.Show(m.nowPlayingLoading, func() {
			mygoUI.Text(m.L("Loading")+"…").Style(s.NoShrink(true), s.FontSize(fyneTextSize), m.monoStyle())
		})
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
