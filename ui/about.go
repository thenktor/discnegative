package ui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/res"
)

func (m *Model) aboutDialogContent() {
	mygoUI.Dialog(m.aboutOpen, func(panel mygoUI.Element) {
		panel.Label(m.L("About")+" "+res.DisplayName).Style(s.Width(700), s.MaxWidth(700), s.MaxHeight(780), s.Padding(20))
		mygoUI.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			mygoUI.Segmented(m.extras.aboutTab, m.L("About"), m.L("Credits"), "GPL v3", "BSD-3-Clause", "MIT").FillEqually()
			mygoUI.TabPanels(m.extras.aboutTab,
				m.aboutMainTab,
				m.aboutCreditsTab,
				func() { m.licenseTab(res.GPLLicense) },
				func() { m.licenseTab(res.BSDLicense) },
				func() { m.licenseTab(res.MITLicense) },
			).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
			mygoUI.Row().Style(s.Justify(s.End)).Children(func() {
				mygoUI.PrimaryButton(m.L("Close")).OnClick(func() { m.aboutOpen.Set(false) })
			})
		})
	})
}

func (m *Model) aboutMainTab() {
	mygoUI.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12), s.Padding(16)).Children(func() {
		mygoUI.Image(appIcon).Style(s.Width(96), s.Height(96))
		mygoUI.Text(res.DisplayName).Style(s.FontSize(26), s.FontWeight(s.Bold))
		mygoUI.Text(fmt.Sprintf("%s %s", m.L("Version"), res.AppVersion)).Style(mutedStyle)
		mygoUI.Text(res.Copyright).Style(s.MaxWidth(480), mutedStyle)
		mygoUI.Text("GNU General Public License version 3 (GPL v3)")
		m.styleLink(mygoUI.Link(res.GithubURL, res.GithubURL))
	})
}

func (m *Model) aboutCreditsTab() {
	mygoUI.ScrollView().Style(s.Width(s.Fill), s.Height(480), scrollbarReserveStyle).Children(func() {
		mygoUI.Column().Style(s.Width(s.Fill), s.Padding(16), s.Gap(10)).Children(func() {
			mygoUI.Text(m.L("Credits")).Style(s.FontSize(20), s.FontWeight(s.Bold))
			mygoUI.Text("Major frameworks and modules used in this application include:")
			m.styleLink(mygoUI.Link("MyGo toolkit — MIT License", "https://mygo.run/"))
			m.styleLink(mygoUI.Link("go-subsonic — GPL v3 License", "https://github.com/supersonic-app/go-subsonic"))
			m.styleLink(mygoUI.Link("go-toml — MIT License", "https://github.com/pelletier/go-toml"))
			m.styleLink(mygoUI.Link("mpv — GPL v2 or later", "https://mpv.io/"))
			mygoUI.Text("Additional icons by Freepik on flaticon.com and the respective icon authors.")
			m.styleLink(mygoUI.Link("Freepik on flaticon.com", "https://www.flaticon.com/"))
			mygoUI.Text("The app icon was created using technical tools available these days.")
		})
	})
}

func (m *Model) licenseTab(text string) {
	mygoUI.ScrollView().Style(s.Width(s.Fill), s.Height(480), scrollbarReserveStyle).Children(func() {
		mygoUI.Text(text).Style(s.Width(s.Fill), s.Padding(16), s.FontSize(12)).Selectable()
	})
}
