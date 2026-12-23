package ui

import (
	"fmt"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
	"github.com/thenktor/discnegative/res"
)

// finishServerConnection applies the saved library before the first route is
// loaded, then retrieves the libraries offered by the server.
func (m *Model) finishServerConnection(conf *backend.ServerConfig) {
	m.status.Set(m.L("Loading") + "…")
	go func() {
		server := m.App.ServerManager.GetServer()
		var libraryErr error
		if server == nil {
			libraryErr = fmt.Errorf("%s", m.L("Not connected"))
		} else {
			if conf.SelectedLibrary != "" {
				libraryErr = server.SetLibrary(conf.SelectedLibrary)
			}
			libraries, err := server.GetLibraries()
			if libraryErr == nil {
				libraryErr = err
			}
			m.post(func() {
				m.extras.libraries.Set(libraries)
				m.extras.selectedLibrary.Set(conf.SelectedLibrary)
				m.status.Set("")
				if libraryErr != nil {
					m.actionDone(m.L("Select Library"), libraryErr)
				}
				m.navigate(m.startupRoute())
				m.maybeShowWhatsNew()
			})
			return
		}
		m.post(func() {
			m.status.Set("")
			m.actionDone(m.L("Select Library"), libraryErr)
			m.navigate(m.startupRoute())
			m.maybeShowWhatsNew()
		})
	}()
}

func (m *Model) selectLibrary(id string) {
	server := m.App.ServerManager.GetServer()
	if server == nil {
		return
	}
	m.extras.selectedLibrary.Set(id)
	for _, conf := range m.App.Config.Servers {
		if conf.ID == m.App.ServerManager.ServerID {
			conf.SelectedLibrary = id
			break
		}
	}
	m.App.SaveConfigFile()
	m.status.Set(m.L("Select Library") + "…")
	go func() {
		err := server.SetLibrary(id)
		m.post(func() {
			m.status.Set("")
			m.actionDone(m.L("Select Library"), err)
			if err == nil {
				m.history = nil
				m.future = nil
				m.extras.pages = make(map[string]*pageState)
				m.navigate(m.route.Peek())
			}
		})
	}()
}

func (m *Model) preferencesMenuButton() {
	iconMenuButton(iconSettings, m.L("Settings"), m.preferencesMenu)
}

func (m *Model) preferencesMenu(menu *mygoUI.Menu) {
	menu.Item(m.L("Log Out")).OnClick(func() { m.App.ServerManager.Logout(true) })
	menu.Item(m.L("Switch Servers")).OnClick(func() { m.App.ServerManager.Logout(false) })
	menu.Submenu(m.L("Select Library"), m.libraryMenuItems)
	menu.Item(m.L("Rescan Library")).OnClick(m.rescanLibrary)
	menu.Separator()
	menu.Item(m.L("Check for Updates")).OnClick(m.checkForUpdates)
	menu.Item(m.L("Settings") + "…").OnClick(func() { m.navigate(routeSettings) })
	menu.Item(m.L("About") + " " + res.DisplayName + "…").OnClick(func() { m.aboutOpen.Set(true) })
}

func (m *Model) libraryMenuItems(menu *mygoUI.Menu) {
	selected := m.extras.selectedLibrary.Peek()
	menu.Item(m.L("All Libraries")).Radio(selected == "").OnClick(func() { m.selectLibrary("") })
	for _, library := range m.extras.libraries.Peek() {
		library := library
		menu.Item(library.Name).Radio(selected == library.ID).OnClick(func() { m.selectLibrary(library.ID) })
	}
}
