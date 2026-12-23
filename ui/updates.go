package ui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/res"
)

func (m *Model) checkForUpdates() {
	if m.extras.updateChecking.Peek() {
		return
	}
	m.extras.updateChecking.Set(true)
	m.status.Set(m.L("Check for Updates") + "…")
	go func() {
		tag := m.App.UpdateChecker.CheckLatestVersionTag()
		m.post(func() {
			m.extras.updateChecking.Set(false)
			m.status.Set("")
			if tag == "" {
				m.actionDone(m.L("No new version found"), nil)
				return
			}
			if tag == m.App.VersionTag() {
				m.actionDone(m.L("You are running the latest version of")+" "+res.DisplayName, nil)
				return
			}
			m.showUpdate(tag)
		})
	}()
}

func (m *Model) showUpdate(tag string) {
	if tag == "" || tag == m.App.VersionTag() {
		return
	}
	m.extras.updateVersion.Set(tag)
	m.extras.updateOpen.Set(true)
}

func (m *Model) saveUpdateConfig() {
	if m.saveConfigFile != nil {
		m.saveConfigFile()
		return
	}
	m.App.SaveConfigFile()
}

func (m *Model) handleUpdatedVersionFound(tag string) {
	if tag == "" || tag == m.App.VersionTag() || tag == m.App.Config.Application.LastCheckedVersion {
		return
	}
	m.App.Config.Application.LastCheckedVersion = tag
	m.saveUpdateConfig()
	m.showUpdate(tag)
}

func (m *Model) finishUpdate() {
	if tag := m.extras.updateVersion.Peek(); tag != "" && tag != m.App.Config.Application.LastCheckedVersion {
		m.App.Config.Application.LastCheckedVersion = tag
		m.saveUpdateConfig()
	}
	m.extras.updateOpen.Set(false)
}

func (m *Model) skipUpdate() {
	m.finishUpdate()
}

func (m *Model) laterUpdate() {
	m.finishUpdate()
}

func (m *Model) releaseUpdate() {
	url := m.App.UpdateChecker.LatestReleaseURL().String()
	m.finishUpdate()
	m.openExternal(url)
}

func (m *Model) maybeShowWhatsNew() {
	current := m.App.VersionTag()
	if m.App.Config.Application.LastLaunchedVersion == current {
		return
	}
	if !m.App.IsFirstLaunch() {
		m.extras.whatsNewOpen.Set(true)
	}
	m.App.Config.Application.LastLaunchedVersion = current
	m.App.SaveConfigFile()
}

func (m *Model) updateDialogs() {
	mygoUI.Dialog(m.extras.updateOpen, func(panel mygoUI.Element) {
		panel.Label(m.L("A new version is available")).Style(s.Width(480), s.Padding(20))
		mygoUI.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			mygoUI.Text(m.L("A new version is available")).Style(s.FontSize(22), s.FontWeight(s.Bold))
			mygoUI.Text(func() string {
				return fmt.Sprintf("%s · %s · %s", res.DisplayName, m.extras.updateVersion.Get(), m.L("A new version is available"))
			}).Style(s.Width(s.Fill))
			mygoUI.Row().Style(s.Justify(s.End), s.Gap(8), s.Wrap(true)).Children(func() {
				mygoUI.Button(m.L("Skip this version")).OnClick(m.skipUpdate)
				mygoUI.Button(m.L("Later")).OnClick(m.laterUpdate)
				mygoUI.PrimaryButton(m.L("Go to release page")).OnClick(m.releaseUpdate)
			})
		})
	})
	mygoUI.Dialog(m.extras.whatsNewOpen, func(panel mygoUI.Element) {
		panel.Label("What's new in "+res.AppVersion).Style(s.Width(680), s.MaxWidth(680), s.MaxHeight(760), s.Padding(20))
		mygoUI.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			mygoUI.Text("What's new in "+res.AppVersion).Style(s.FontSize(22), s.FontWeight(s.Bold))
			mygoUI.ScrollView().Style(s.Width(s.Fill), s.Height(520)).Children(func() {
				mygoUI.Text(res.Changelog).Style(s.Width(s.Fill), s.FontSize(12)).Selectable()
			})
			mygoUI.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
				mygoUI.Button(m.L("Commit history")).OnClick(func() { m.openExternal(res.CommitsURL) })
				mygoUI.PrimaryButton(m.L("Close")).OnClick(func() { m.extras.whatsNewOpen.Set(false) })
			})
		})
	})
}
