package ui

import (
	"fmt"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
	"github.com/thenktor/discnegative/res"
)

var settingsTabNames = [...]string{"General", "Appearance", "Playback", "Advanced"}

func settingsTabIndex(value string) int {
	switch value {
	case "Appearance":
		return 1
	case "Playback", "Experimental": // Experimental was used by older Fyne configs.
		return 2
	case "Advanced":
		return 3
	default:
		return 0
	}
}

func settingsTabName(index int) string {
	if index >= 0 && index < len(settingsTabNames) {
		return settingsTabNames[index]
	}
	return settingsTabNames[0]
}

func (m *Model) settingsView() {
	mygoUI.Column().Style(fillStyle, s.Grow(1), s.MinHeight(0)).Children(func() {
		mygoUI.Column().Style(fillStyle, s.MaxWidth(760), s.Padding(20), s.Gap(14)).Children(func() {
			mygoUI.Text(m.L("Settings")).Style(s.FontSize(26), s.FontWeight(s.Bold))
			m.settingsTabBar()
			mygoUI.TabPanels(m.extras.settingsTab,
				m.generalSettings,
				m.appearanceSettings,
				func() { m.settingsPanel(m.playbackSettings) },
				func() { m.settingsPanel(m.advancedSettings) },
			).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
		})
	})
}

func (m *Model) settingsTabBar() {
	mygoUI.Segmented(m.extras.settingsTab,
		m.L("General"), m.L("Appearance"), m.L("Playback"), m.L("Advanced"),
	).FillEqually().Label(m.L("Settings")).OnChange(func() {
		m.App.Config.Application.SettingsTab = settingsTabName(m.extras.settingsTab.Peek())
		m.App.SaveConfigFile()
	})
}

func (m *Model) settingsPanel(content func()) {
	mygoUI.ScrollView().Style(fillStyle).Children(func() {
		mygoUI.Column().Style(s.Width(s.Fill), s.Padding(0, 0, 20, 0), s.Gap(14)).Children(content)
	})
}

func (m *Model) generalSettings() {
	m.settingsPanel(func() {
		m.settingsSection(m.L("General"), func() {
			m.languageSetting()
			mygoUI.Row().Style(rowStyle).Children(func() {
				mygoUI.Text(m.L("Startup page")).Style(s.Grow(1))
				mygoUI.Select(m.settingsStartup, backend.SupportedStartupPages).Label(m.L("Startup page")).OnChange(func() {
					m.App.Config.Application.StartupPage = m.settingsStartup.Peek()
					m.App.SaveConfigFile()
				})
			})
			mygoUI.Checkbox(m.queueShow, m.L("Show play queue")).OnChange(func() {
				m.App.Config.Application.ShowSidebar = m.queueShow.Peek()
				m.App.SaveConfigFile()
			})
			mygoUI.Checkbox(m.settingsTray, m.L("Enable system tray")).OnChange(func() {
				enabled := m.settingsTray.Peek()
				m.App.Config.Application.EnableSystemTray = enabled
				if m.TrayVisibilityChanged != nil {
					m.TrayVisibilityChanged(enabled)
				}
				m.App.SaveConfigFile()
			})
			m.boolSetting(m.extras.settingsCloseTray, m.L("Close to system tray"), func(value bool) {
				m.App.Config.Application.CloseToSystemTray = value
			})
			m.boolSetting(m.settingsSaveQueue, m.L("Save play queue"), func(value bool) {
				m.App.Config.Application.SavePlayQueue = value
			})
			m.boolSetting(m.extras.settingsSaveQueueServer, m.L("Save play queue to server"), func(value bool) {
				m.App.Config.Application.SaveQueueToServer = value
			})
			m.boolSetting(m.settingsNotify, m.L("Show notification on track change"), func(value bool) {
				m.App.Config.Application.ShowTrackChangeNotification = value
			})
			m.boolSetting(m.extras.settingsShowYears, m.L("Show year in album grid and now playing"), func(value bool) {
				m.App.Config.AlbumsPage.ShowYears = value
			})
			m.boolSetting(m.extras.settingsShowFavoriteYears, m.L("Show year in favorite albums"), func(value bool) {
				m.App.Config.FavoritesPage.ShowAlbumYears = value
			})
		})
		m.settingsSection(m.L("Scrobbling"), func() {
			m.boolSetting(m.extras.settingsScrobble, m.L("Send playback statistics to server"), func(value bool) {
				m.App.Config.Scrobbling.Enabled = value
			})
			m.settingRow(m.L("Scrobble threshold (seconds)"), func() {
				m.intSetting(m.extras.settingsScrobbleTime, m.L("Scrobble threshold (seconds)"), 0, 3600, func(value int) {
					m.App.Config.Scrobbling.ThresholdTimeSeconds = value
				})
			})
			m.settingRow(m.L("Scrobble threshold (%)"), func() {
				m.intSetting(m.extras.settingsScrobblePercent, m.L("Scrobble threshold (%)"), 1, 100, func(value int) {
					m.App.Config.Scrobbling.ThresholdPercent = value
				})
			})
		})
		m.serverSettingsSection()
	})
}

func (m *Model) appearanceSettings() {
	m.settingsPanel(func() {
		m.settingsSection(m.L("Appearance"), func() {
			mygoUI.Row().Style(rowStyle).Children(func() {
				mygoUI.Text(m.L("Appearance")).Style(s.Grow(1))
				mygoUI.SelectNamed(m.settingsAppearance, []string{"Dark", "Light", "Auto"}, func(value string) string {
					if value == "Auto" {
						return m.L("System")
					}
					return m.L(value)
				}).Label(m.L("Appearance")).OnChange(func() {
					m.App.Config.Theme.Appearance = m.settingsAppearance.Peek()
					m.reloadTheme()
					m.App.SaveConfigFile()
				})
			})
			mygoUI.Row().Style(rowStyle).Children(func() {
				mygoUI.Text(m.L("Theme")).Style(s.Grow(1))
				mygoUI.SelectNamed(m.extras.settingsThemeFile, m.themes.filenames(), func(value string) string {
					return m.themes.displayName(value)
				}).Label(m.L("Theme")).OnChange(func() {
					m.App.Config.Theme.ThemeFile = m.extras.settingsThemeFile.Peek()
					m.reloadTheme()
					m.App.SaveConfigFile()
				})
			})
			mygoUI.Row().Style(rowStyle).Children(func() {
				mygoUI.Text(m.L("UI scale")).Style(s.Grow(1))
				mygoUI.SelectNamed(m.extras.settingsUIScale, []string{"Smaller", "Normal", "Larger"}, func(value string) string {
					return m.L(value)
				}).Label(m.L("UI scale")).OnChange(func() {
					m.App.Config.Application.UIScaleSize = m.extras.settingsUIScale.Peek()
					m.applyUIScale()
					m.App.SaveConfigFile()
				})
			})
			m.settingRow(m.L("Grid card size"), func() {
				mygoUI.Slider(m.extras.cardSizeSlider, 150, 350).Label(m.L("Grid card size")).Style(s.Width(240)).OnChange(func() {
					size := float32(m.extras.cardSizeSlider.Peek())
					m.extras.cardSize.Set(size)
					m.App.Config.GridView.CardSize = size
					m.App.SaveConfigFile()
				})
			})
			mygoUI.Checkbox(m.extras.settingsRoundedCorners, m.L("Use rounded image corners")).OnChange(func() {
				m.App.Config.Theme.UseRoundedImageCorners = m.extras.settingsRoundedCorners.Peek()
				m.reloadTheme()
				m.App.SaveConfigFile()
			})
			m.boolSetting(m.extras.settingsNowPlayingBackground, m.L("Use blurred album cover for Now Playing page background"), func(value bool) {
				m.App.Config.NowPlayingConfig.UseBackgroundImage = value
				m.updateNowPlayingBackground(true)
			})
			m.settingRow(m.L("Now Playing initial view"), func() {
				m.selectSetting(m.extras.settingsNowPlayingInitialView, []string{"Lyrics", "Related"}, m.L("Now Playing initial view"), func(value string) {
					m.App.Config.NowPlayingConfig.InitialView = value
				})
			})
			m.boolSetting(m.extras.settingsDisableFavorites, m.L("Disable favorite (heart) button for tracks"), func(value bool) {
				m.App.Config.Application.DisableFavoriteButton = value
			})
			m.boolSetting(m.extras.settingsDisableRatings, m.L("Disable 5-star ratings for tracks"), func(value bool) {
				m.App.Config.Application.DisableRatings = value
			})
			m.fontSetting(m.L("Normal font"), m.extras.settingsFontNormal, &m.App.Config.Application.FontNormalTTF)
			m.fontSetting(m.L("Bold font"), m.extras.settingsFontBold, &m.App.Config.Application.FontBoldTTF)
			m.fontSetting(m.L("Mono font"), m.extras.settingsFontMono, &m.App.Config.Application.FontMonoTTF)
		})
	})
}

func (m *Model) serverSettingsSection() {
	m.settingsSection(m.L("Servers"), func() {
		mygoUI.For(m.servers, func(conf *backend.ServerConfig) string {
			// Include mutable display fields in the key so editing a server
			// rebuilds its row instead of retaining stale static labels.
			return conf.ID.String() + "|" + conf.Nickname + "|" + conf.Hostname
		}, func(conf *backend.ServerConfig) {
			mygoUI.Row().Style(rowStyle).Children(func() {
				mygoUI.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					name := conf.Nickname
					if conf.Default {
						name += " · " + m.L("Default")
					}
					mygoUI.Text(name).Style(s.SingleLine(true), s.FontWeight(s.Bold))
					mygoUI.Text(conf.Hostname).Style(s.SingleLine(true), mutedStyle)
				})
				mygoUI.Button(m.L("Connect to Server")).OnClick(func() { m.connectSavedServer(conf) })
				mygoUI.Button(m.L("Edit")).OnClick(func() { m.editServer(conf) })
				mygoUI.Button(m.L("Delete")).OnClick(func() { m.confirmDeleteServer(conf) })
			})
		})
		mygoUI.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
			mygoUI.PrimaryButton(m.L("Add Server")).OnClick(m.newServer)
			mygoUI.Button(m.L("Switch Servers")).OnClick(func() {
				if conf := m.App.ServerManager.GetDefaultServer(); conf != nil {
					m.editServer(conf)
				} else {
					m.newServer()
				}
			})
			mygoUI.Button(m.L("Log Out")).OnClick(func() { m.App.ServerManager.Logout(false) })
			mygoUI.Button(m.L("Log Out") + " + " + m.L("Delete")).OnClick(func() { m.App.ServerManager.Logout(true) })
		})
	})
}

func (m *Model) librarySettingsSection() {
	m.settingsSection(m.L("Library"), func() {
		mygoUI.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
			mygoUI.Button(m.L("Rescan Library")).OnClick(m.rescanLibrary)
			mygoUI.Button(m.L("Clear caches")).OnClick(m.clearCaches)
		})
	})
}

func (m *Model) aboutSettingsSection() {
	m.settingsSection(m.L("About"), func() {
		mygoUI.Text(fmt.Sprintf("%s %s", res.DisplayName, res.AppVersion))
		mygoUI.Text(res.Copyright).Style(mutedStyle)
		m.styleLink(mygoUI.Link(res.GithubURL, res.GithubURL))
	})
}

func (m *Model) settingsSection(title string, content func()) {
	mygoUI.Column().Style(s.Width(s.Fill), s.Padding(14), s.Gap(10), s.Radius(10), s.Background(s.Palette.Surface)).Children(func() {
		mygoUI.Text(title).Style(s.FontSize(18), s.FontWeight(s.Bold))
		content()
	})
}

func (m *Model) applyAppearance() {
	switch m.settingsAppearance.Peek() {
	case "Dark":
		mygo.Theme.SetSource(mygo.ThemeDark)
	case "Light":
		mygo.Theme.SetSource(mygo.ThemeLight)
	default:
		mygo.Theme.SetSource(mygo.ThemeSystem)
	}
}

func (m *Model) connectSavedServer(conf *backend.ServerConfig) {
	go func() {
		password, _ := m.App.ServerManager.GetServerPassword(conf.ID)
		m.post(func() { m.connect(conf, password) })
	}()
}

func (m *Model) confirmDeleteServer(conf *backend.ServerConfig) {
	win := mygo.CurrentWindow()
	go func() {
		answer, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent:             win,
			Type:               mygo.MessageWarning,
			Message:            m.L("Confirm Delete Server"),
			Detail:             conf.Nickname,
			Buttons:            []string{m.L("Cancel"), m.L("Delete")},
			DestructiveButtons: []int{1},
			CancelButton:       0,
		})
		if err != nil || answer.Button != 1 {
			return
		}
		m.post(func() {
			if m.App.ServerManager.ServerID == conf.ID {
				m.App.ServerManager.Logout(false)
			}
			m.App.ServerManager.DeleteServer(conf.ID)
			m.servers.Set(m.App.Config.Servers)
			m.App.SaveConfigFile()
		})
	}()
}

func (m *Model) rescanLibrary() {
	server := m.App.ServerManager.GetServer()
	if server == nil {
		return
	}
	m.status.Set(m.L("Rescan Library") + "…")
	go func() {
		err := server.RescanLibrary()
		m.post(func() {
			if err != nil {
				m.errorText.Set(err.Error())
			}
			m.status.Set("")
		})
	}()
}

func (m *Model) clearCaches() {
	for _, cover := range m.covers {
		if cover.cancel != nil {
			cover.cancel()
		}
	}
	m.covers = make(map[string]*coverImage)
	m.coverVersion.Update(func(v int) int { return v + 1 })
	go func() {
		m.App.ClearCaches()
		m.post(func() { m.status.Set(m.L("Caches cleared")) })
	}()
}
