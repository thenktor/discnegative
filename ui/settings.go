package ui

import (
	"fmt"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
	"github.com/thenktor/discnegative/res"
)

func (m *Model) settingsView() {
	mygoUI.ScrollView().Style(fillStyle).Children(func() {
		mygoUI.Column().Style(s.Width(s.Fill), s.MaxWidth(760), s.Padding(20), s.Gap(14)).Children(func() {
			mygoUI.Text(m.L("Settings")).Style(s.FontSize(26), s.FontWeight(s.Bold))

			m.settingsSection(m.L("General"), func() {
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
				mygoUI.Checkbox(m.extras.settingsRoundedCorners, m.L("Use rounded image corners")).OnChange(func() {
					m.App.Config.Theme.UseRoundedImageCorners = m.extras.settingsRoundedCorners.Peek()
					m.reloadTheme()
					m.App.SaveConfigFile()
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
				mygoUI.Checkbox(m.settingsNotify, m.L("Show notification on track change")).OnChange(func() {
					m.App.Config.Application.ShowTrackChangeNotification = m.settingsNotify.Peek()
					m.App.SaveConfigFile()
				})
				mygoUI.Checkbox(m.settingsSaveQueue, m.L("Save play queue")).OnChange(func() {
					m.App.Config.Application.SavePlayQueue = m.settingsSaveQueue.Peek()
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
			})

			m.playbackSettings()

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

			m.settingsSection(m.L("Library"), func() {
				mygoUI.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
					mygoUI.Button(m.L("Rescan Library")).OnClick(m.rescanLibrary)
					mygoUI.Button(m.L("Clear caches")).OnClick(m.clearCaches)
				})
			})

			m.advancedSettings()

			m.settingsSection(m.L("About"), func() {
				mygoUI.Text(fmt.Sprintf("%s %s", res.DisplayName, res.AppVersion))
				mygoUI.Text(res.Copyright).Style(mutedStyle)
				m.styleLink(mygoUI.Link(res.GithubURL, res.GithubURL))
			})
		})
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
