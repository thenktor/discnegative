package ui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
	"github.com/thenktor/discnegative/backend/mediaprovider"
	"github.com/thenktor/discnegative/res"
)

var appIcon, _ = mygoUI.DecodeBitmap(res.AppIconPNG)

const (
	fyneTextSize          = 14
	fyneSubTextSize       = 13
	fyneSubHeadingSize    = 18
	fyneSubSubHeadingSize = 15.5
	fyneSuffixSize        = 12
)

const contentScrollbarReserve = 20 // 14 DIP bar + 2 DIP drag growth + 4 DIP clearance

var (
	scrollbarReserveStyle = s.PaddingRight(contentScrollbarReserve)
	fillStyle             = s.Of(s.Width(s.Fill), s.Height(s.Fill))
	mutedStyle            = s.Of(s.TextColor(s.Palette.TextMuted), s.FontSize(fyneSubTextSize))
	rowStyle              = s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Padding(6, 8))
)

// View builds the native window once. All changing content is bound to the
// model's signals; backend work is started by handlers, not by this function.
func (m *Model) View() {
	ctx := mygoUI.Current()
	m.start(ctx)
	m.applyTheme(ctx)
	m.applyUIScale()
	m.installShortcuts()
	mygoUI.Effect(func() {
		if win := mygo.CurrentWindow(); win != nil {
			win.SetTitle(m.windowTitle())
		}
	})
	mygoUI.Effect(m.updateScreenBlanking)

	mygoUI.Column().Style(fillStyle).Children(func() {
		m.toolbar()
		mygoUI.Show(func() bool { return m.errorText.Get() != "" }, func() {
			mygoUI.Row().Style(s.Padding(6, 12), s.Background(s.Palette.Danger), s.Gap(8)).Children(func() {
				mygoUI.Text(m.errorText).Style(s.Grow(1), s.TextColor(s.Palette.AccentText))
				iconButton(iconClose, m.L("Close"), func() { m.errorText.Set("") })
			})
		})
		m.mainArea()
		m.playerBar()
	})
	m.loginDialog()
	m.aboutDialog()
	m.infoDialogs()
	m.playlistDialogs()
	m.browsingDialogs()
	m.updateDialogs()
}

func (m *Model) installShortcuts() {
	m.installAllShortcuts()
}

func (m *Model) toolbar() {
	mygoUI.Row().Style(s.Width(s.Fill), s.Padding(4, 12), s.Gap(6), s.Wrap(true), s.Align(s.Center), s.Background(s.Palette.Surface)).
		Label("toolbar").Children(func() {
		mygoUI.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(6), s.Align(s.Center)).
			Label("toolbar-left").Children(func() {
			iconButton(iconHome, m.L("Home"), func() { m.navigate(m.startupRoute()) })
			iconButton(iconBack, m.L("Back"), m.back).
				Disabled(func() bool { return !m.canBack.Get() })
			iconButton(iconForward, m.L("Forward"), m.forward).
				Disabled(func() bool { return !m.canForward.Get() })
			iconButton(iconRefresh, m.L("Refresh"), m.refresh)
		})
		mygoUI.Row().Style(s.NoShrink(true), s.Gap(6), s.Align(s.Center)).
			Label("toolbar-center").Children(func() {
			m.toolbarNavButton(iconHeadphones, m.L("Now Playing"), routeNowPlaying)
			m.toolbarNavButton(iconHeartFilled, m.L("Favorites"), routeFavorites)
			m.toolbarNavButton(iconDisc, m.L("Albums"), routeAlbums)
			m.toolbarNavButton(iconPeople, m.L("Artists"), routeArtists)
			m.toolbarNavButton(iconGenre, m.L("Genres"), routeGenres)
			m.toolbarNavButton(iconPlaylist, m.L("Playlists"), routePlaylists)
			m.toolbarNavButton(iconMusicNotes, m.L("Tracks"), routeTracks)
			mygoUI.Show(func() bool { return m.connected.Get() && m.radioSupported() }, func() {
				m.toolbarNavButton(iconBroadcast, m.L("Radio"), routeRadios)
			})
		})
		mygoUI.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Justify(s.End), s.Gap(6), s.Align(s.Center)).
			Label("toolbar-right").Children(func() {
			iconButton(iconSearch, m.L("Search Everywhere"), m.openQuickSearch)
			iconButton(iconSidebar, m.L("Toggle sidebar"), m.toggleQueueSidebar)
			m.preferencesMenuButton()
		})
	})
}

func (m *Model) toolbarNavButton(icon *mygoUI.SVG, label, route string) {
	iconButton(icon, label, func() { m.navigate(route) }).Style(s.Dynamic(func() s.Attr {
		if m.isRouteActive(route) {
			return s.TextColor(s.Palette.Accent)
		}
		return s.TextColor(s.Palette.Text)
	})).Disabled(func() bool { return !m.connected.Get() })
}

func (m *Model) isRouteActive(route string) bool {
	current := m.route.Get()
	if current == route {
		return true
	}
	switch route {
	case routeAlbums:
		return strings.HasPrefix(current, "album:")
	case routeArtists:
		return strings.HasPrefix(current, "artist:")
	case routePlaylists:
		return strings.HasPrefix(current, "playlist:")
	case routeGenres:
		return strings.HasPrefix(current, "genre:")
	default:
		return false
	}
}

func (m *Model) radioSupported() bool {
	server := m.App.ServerManager.GetServer()
	if server == nil {
		return false
	}
	_, ok := server.(mediaprovider.RadioProvider)
	return ok
}

func (m *Model) toggleQueueSidebar() {
	m.queueShow.Update(func(visible bool) bool { return !visible })
	if m.queueShow.Peek() {
		m.rightTab.Set("queue")
	}
	m.App.Config.Application.ShowSidebar = m.queueShow.Peek()
	m.App.SaveConfigFile()
}

func (m *Model) mainArea() {
	mygoUI.SplitPercent(m.queuePercent, m.content, func() {
		mygoUI.Column().Style(fillStyle, m.themeBackground("PageBackground")).Children(m.rightPanel)
	}).Second().Collapsed(func() bool { return !m.queueShow.Get() }).Style(fillStyle)
}

func (m *Model) content() {
	mygoUI.Column().Style(fillStyle, s.MinHeight(0), s.Position(s.Relative)).Children(func() {
		mygoUI.Box().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
			mygoUI.DynamicOn(m.route.Get, func(route string) {
				if route == routeWelcome {
					m.welcomeView()
					return
				}
				if route == routeSettings {
					m.settingsView()
					return
				}
				if route == routeNowPlaying {
					m.nowPlayingView()
					return
				}
				mygoUI.Column().Style(fillStyle, s.MinHeight(0)).Children(func() {
					m.contentHeader(route)
					mygoUI.Box().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
						m.routeContent(route)
					})
				})
			})
		})
		m.globalStatusBar()
	})
}

func (m *Model) contentHeader(route string) {
	m.detailOrCollectionHeader(route)
}

func (m *Model) routeContent(route string) {
	kind, _, _ := strings.Cut(route, ":")
	switch kind {
	case routeAlbums, "genre":
		m.albumsPage()
	case routeArtists:
		m.artistsPage()
	case routeTracks, "album", "playlist":
		m.tracksPage()
	case routePlaylists:
		mygoUI.Column().Style(fillStyle).Children(func() {
			mygoUI.Row().Style(s.Padding(8, 12), s.Gap(8)).Children(func() {
				mygoUI.PrimaryButton(m.L("New Playlist")).OnClick(m.newPlaylist)
			})
			m.mediaSelectionBar("playlist")
			m.playlistCollection()
		})
	case routeFavorites:
		mygoUI.Column().Style(fillStyle).Children(func() {
			mygoUI.Segmented(m.detailTab, m.L("Albums"), m.L("Artists"), m.L("Tracks")).FillEqually().OnChange(func() { m.favoritesTabChanged(route) })
			mygoUI.TabPanels(m.detailTab,
				func() { m.albumsPage() },
				func() {
					mygoUI.Column().Style(fillStyle).Children(func() {
						m.mediaSelectionBar("artist")
						m.artistGrid()
					})
				},
				func() { m.tracksPage() },
			).Style(s.Grow(1), s.MinHeight(0))
		})
	case routeGenres:
		m.genreList()
	case routeRadios:
		m.radioList()
	case routeSearch:
		m.searchResultList()
	case "artist":
		m.artistDetailView(route)
	default:
		mygoUI.Text(m.L("Not found")).Style(s.Padding(20), mutedStyle)
	}
}

func (m *Model) routeTitle(route string) string {
	kind, id, _ := strings.Cut(route, ":")
	switch kind {
	case routeAlbums:
		return m.L("Albums")
	case routeArtists:
		return m.L("Artists")
	case routeTracks:
		return m.L("All Tracks")
	case routePlaylists:
		return m.L("Playlists")
	case routeFavorites:
		return m.L("Favorites")
	case routeGenres:
		return m.L("Genres")
	case routeRadios:
		return m.L("Radio")
	case routeSearch:
		return fmt.Sprintf("%s: %s", m.L("Search"), m.query.Get())
	case routeSettings:
		return m.L("Settings")
	case routeNowPlaying:
		return m.L("Now Playing")
	case "album":
		return m.L("Album")
	case "artist":
		return m.L("Artist")
	case "playlist":
		return m.L("Playlist")
	case "genre":
		return id
	default:
		return res.DisplayName
	}
}

func (m *Model) playCurrent(shuffle bool) {
	tracks := m.tracks.Peek()
	if len(tracks) == 0 {
		return
	}
	m.App.PlaybackManager.LoadTracksAndPlayAtIdx(tracks, shuffle, 0)
}

func (m *Model) enqueueCurrent(mode backend.InsertQueueMode) {
	tracks := m.tracks.Peek()
	if len(tracks) == 0 {
		return
	}
	m.App.PlaybackManager.LoadTracks(tracks, mode, false)
}

func (m *Model) welcomeView() {
	mygoUI.Column().Style(fillStyle, s.Align(s.Center), s.Justify(s.Center), s.Gap(16), s.Padding(24)).Children(func() {
		mygoUI.Image(appIcon).Style(s.Width(96), s.Height(96))
		mygoUI.Text(res.DisplayName).Style(s.FontSize(32), s.FontWeight(s.Bold))
		mygoUI.Text(m.L("Connect to Server")).Style(s.FontSize(18), s.TextColor(s.Palette.TextMuted))
		mygoUI.Row().Style(s.Gap(8)).Children(func() {
			mygoUI.PrimaryButton(m.L("Add Server")).OnClick(m.newServer)
			mygoUI.Show(func() bool { return len(m.servers.Get()) > 0 }, func() {
				mygoUI.Button(m.L("Connect to Server")).OnClick(func() {
					if conf := m.App.ServerManager.GetDefaultServer(); conf != nil {
						m.editServer(conf)
					} else {
						m.newServer()
					}
				})
			})
		})
		mygoUI.Show(m.connecting, func() {
			mygoUI.Row().Style(s.Gap(8)).Children(func() {
				mygoUI.Spinner()
				mygoUI.Text(m.status)
			})
		})
	})
}
