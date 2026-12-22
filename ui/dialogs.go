package ui

import (
	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
)

func (m *Model) loginDialog() {
	mygoUI.Dialog(m.loginOpen, func(panel mygoUI.Element) {
		panel.Label(m.L("Connect to Server")).Style(s.Width(480), s.MaxWidth(480), s.Padding(20))
		mygoUI.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			mygoUI.Text(func() string {
				if m.loginServerID.Get() == "" {
					return m.L("Add Server")
				}
				return m.L("Connect to Server")
			}).Style(s.FontSize(22), s.FontWeight(s.Bold))
			mygoUI.TextInput(m.loginNickname).Placeholder(m.L("Nickname")).Label(m.L("Nickname")).Style(s.Width(s.Fill))
			mygoUI.TextInput(m.loginURL).Placeholder("https://music.example.com").Label(m.L("URL")).Style(s.Width(s.Fill))
			mygoUI.TextInput(m.loginAltURL).Placeholder(m.L("Alt. URL")).Label(m.L("Alt. URL")).Style(s.Width(s.Fill))
			mygoUI.TextInput(m.loginUsername).Placeholder(m.L("Username")).Label(m.L("Username")).Style(s.Width(s.Fill))
			mygoUI.TextInput(m.loginPassword).Password(true).Placeholder(m.L("Password")).
				OnSubmit(m.submitLogin).Label(m.L("Password")).Style(s.Width(s.Fill))
			mygoUI.Checkbox(m.loginLegacy, m.L("Legacy authentication"))
			mygoUI.Checkbox(m.loginInsecure, m.L("Skip SSL certificate verification"))
			mygoUI.Show(func() bool { return m.errorText.Get() != "" }, func() {
				mygoUI.Text(m.errorText).Style(s.TextColor(s.Palette.Danger), s.Width(s.Fill))
			})
			mygoUI.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
				mygoUI.Button(m.L("Cancel")).OnClick(func() { m.loginOpen.Set(false) })
				mygoUI.PrimaryButton(func() string {
					if m.connecting.Get() {
						return m.L("Connecting") + "…"
					}
					return m.L("Connect to Server")
				}).Disabled(m.connecting).OnClick(m.submitLogin)
			})
		})
	})
}

func (m *Model) aboutDialog() {
	m.aboutDialogContent()
}
