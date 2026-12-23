package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"runtime"

	"codeberg.org/unixery/buildinfo"
	"github.com/egoist/mygo"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
	"github.com/thenktor/discnegative/res"
	appUI "github.com/thenktor/discnegative/ui"
	"golang.org/x/term"
)

func main() {
	mygo.App.SetName(res.DisplayName)
	mygo.App.SetVersion(res.AppVersion)

	// Parse command-line flags before starting either UI toolkit or the
	// backend, so --help and --version remain usable without a window.
	flag.Parse()
	if *backend.FlagVersion {
		fmt.Printf("%s %s (git sha %s)\n", res.AppName, res.AppVersion, buildinfo.GitSha)
		return
	}
	if *backend.FlagHelp {
		flag.Usage()
		return
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		if *backend.FlagPlayAlbum {
			fmt.Scanln(&backend.PlayAlbumCLIArg)
		} else if *backend.FlagPlayPlaylist {
			fmt.Scanln(&backend.PlayPlaylistCLIArg)
		} else if *backend.FlagPlayTrack {
			fmt.Scanln(&backend.PlayTrackCLIArg)
		}
	}

	myApp, err := backend.StartupApp(res.AppName, res.DisplayName, res.AppVersion, res.AppVersionTag, res.LatestReleaseURL)
	if err != nil {
		if err != backend.ErrAnotherInstance {
			log.Fatalf("fatal startup error: %v", err)
		}
		return
	}
	applyTheme(myApp.Config.Theme.Appearance)

	var model *appUI.Model
	var window *mygo.Window
	var tray *mygo.Tray

	mygo.App.WhenReady(func() {
		model = appUI.NewModel(myApp)
		window = mygo.NewWindow(mygo.WindowOptions{
			Title:     res.DisplayName,
			Width:     myApp.Config.Application.WindowWidth,
			Height:    myApp.Config.Application.WindowHeight,
			MinWidth:  640,
			MinHeight: 480,
			Hidden:    *backend.FlagStartMinimized,
			StateKey:  "main",
			Content:   mygoUI.View(model.View),
		})

		setTrayVisible := func(enabled bool) {
			if !enabled {
				if tray != nil {
					tray.SetVisible(false)
				}
				return
			}
			if tray == nil {
				created, err := mygo.NewTray(mygo.TrayOptions{
					ID:      res.AppID + ".tray",
					Icon:    res.AppIconPNG,
					ToolTip: res.DisplayName,
					Menu:    trayMenu(model, window, func() *mygo.Tray { return tray }),
				})
				if err != nil {
					log.Printf("could not create tray icon: %v", err)
					return
				}
				tray = created
			} else {
				tray.SetVisible(true)
			}
		}
		model.TrayVisibilityChanged = setTrayVisible
		if myApp.Config.Application.EnableSystemTray {
			setTrayVisible(true)
		}

		mygo.App.SetMenu(applicationMenu(model, window))
		if runtime.GOOS == "darwin" {
			mygo.App.Dock.SetMenu(trayMenu(model, window, func() *mygo.Tray { return tray }))
		}

		window.OnClose(func(event *mygo.CloseEvent) {
			width, height := window.Size()
			model.SaveWindow(width, height)
			closeToTray := myApp.Config.Application.CloseToSystemTray && tray != nil
			if !event.Quitting && (runtime.GOOS == "darwin" || closeToTray) {
				event.PreventDefault()
				hideAppWindow(window, closeToTray)
			}
		})
	})

	mygo.App.OnActivate(func(hasVisibleWindows bool) {
		if !hasVisibleWindows && window != nil {
			showAppWindow(window, myApp.Config.Application.CloseToSystemTray && tray != nil)
		}
	})
	mygo.App.OnWindowAllClosed(func() {
		if runtime.GOOS != "darwin" {
			mygo.App.Quit()
		}
	})
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		if window != nil && model != nil {
			width, height := window.Size()
			model.SaveWindow(width, height)
		}
	})
	mygo.App.OnQuit(func() {
		if model != nil {
			model.Close()
		}
	})

	myApp.OnReactivate = func() {
		if window != nil {
			showAppWindow(window, myApp.Config.Application.CloseToSystemTray && tray != nil)
		}
	}
	myApp.OnExit = mygo.App.Quit
	myApp.OnReloadTheme = func() {
		if model != nil {
			model.ReloadTheme()
		}
	}

	if err := mygo.App.Run(); err != nil {
		log.Printf("MyGo event loop: %v", err)
	}
	log.Println("Running shutdown tasks...")
	myApp.Shutdown()
}

func applyTheme(appearance string) {
	switch appearance {
	case "Dark":
		mygo.Theme.SetSource(mygo.ThemeDark)
	case "Light":
		mygo.Theme.SetSource(mygo.ThemeLight)
	default:
		mygo.Theme.SetSource(mygo.ThemeSystem)
	}
}

func applicationMenu(model *appUI.Model, window *mygo.Window) *mygo.Menu {
	return mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{Role: mygo.RoleEditMenu},
		{Label: "Library", Submenu: []*mygo.MenuItem{
			{Label: "Albums", Click: func(*mygo.MenuItem, *mygo.Window) { model.Navigate("albums") }},
			{Label: "Artists", Click: func(*mygo.MenuItem, *mygo.Window) { model.Navigate("artists") }},
			{Label: "All Tracks", Click: func(*mygo.MenuItem, *mygo.Window) { model.Navigate("tracks") }},
			{Label: "Playlists", Click: func(*mygo.MenuItem, *mygo.Window) { model.Navigate("playlists") }},
			{Label: "Favorites", Click: func(*mygo.MenuItem, *mygo.Window) { model.Navigate("favorites") }},
			mygo.Separator(),
			{Label: "Settings…", Accelerator: "CmdOrCtrl+,", Click: func(*mygo.MenuItem, *mygo.Window) { model.Navigate("settings") }},
		}},
		{Label: "Playback", Submenu: []*mygo.MenuItem{
			{Label: "Play/Pause", Accelerator: "Space", Click: func(*mygo.MenuItem, *mygo.Window) { model.App.PlaybackManager.PlayPause() }},
			{Label: "Previous", Click: func(*mygo.MenuItem, *mygo.Window) { model.App.PlaybackManager.SeekBackOrPrevious() }},
			{Label: "Next", Click: func(*mygo.MenuItem, *mygo.Window) { model.App.PlaybackManager.SeekNext() }},
			{Label: "Stop", Click: func(*mygo.MenuItem, *mygo.Window) { model.App.PlaybackManager.Stop() }},
		}},
		{Role: mygo.RoleViewMenu},
		{Role: mygo.RoleWindowMenu},
		{Label: "Help", Submenu: []*mygo.MenuItem{
			{Label: "About " + res.DisplayName, Click: func(*mygo.MenuItem, *mygo.Window) { model.ShowAbout() }},
			{Label: "Project website", Click: func(*mygo.MenuItem, *mygo.Window) { _ = mygo.Shell.OpenExternal(res.GithubURL) }},
		}},
	})
}

func relativeVolume(volume int, factor float64) int {
	volume += int(float64(volume) * factor)
	return min(100, max(0, volume))
}

func adjustVolume(model *appUI.Model, factor float64) {
	model.App.PlaybackManager.SetVolume(relativeVolume(model.App.PlaybackManager.Volume(), factor))
}

type dockVisibility interface {
	Hide()
	Show()
}

func updateDockVisibility(dock dockVisibility, goos string, closeToTray, windowVisible bool) {
	if goos != "darwin" {
		return
	}
	if windowVisible {
		dock.Show()
		return
	}
	if closeToTray {
		dock.Hide()
	}
}

func showAppWindow(window *mygo.Window, closeToTray bool) {
	window.Show()
	updateDockVisibility(mygo.App.Dock, runtime.GOOS, closeToTray, true)
}

func hideAppWindow(window *mygo.Window, closeToTray bool) {
	window.Hide()
	updateDockVisibility(mygo.App.Dock, runtime.GOOS, closeToTray, false)
}

func trayMenu(model *appUI.Model, window *mygo.Window, getTray func() *mygo.Tray) *mygo.Menu {
	return mygo.NewMenu([]*mygo.MenuItem{
		{Label: model.L("Show") + " " + res.DisplayName, Click: func(*mygo.MenuItem, *mygo.Window) {
			showAppWindow(window, model.App.Config.Application.CloseToSystemTray && getTray() != nil)
			window.Focus()
		}},
		{Label: model.L("Hide"), Click: func(*mygo.MenuItem, *mygo.Window) {
			hideAppWindow(window, model.App.Config.Application.CloseToSystemTray && getTray() != nil)
		}},
		mygo.Separator(),
		{Label: model.L("Play") + "/" + model.L("Pause"), Click: func(*mygo.MenuItem, *mygo.Window) { model.App.PlaybackManager.PlayPause() }},
		{Label: model.L("Previous"), Click: func(*mygo.MenuItem, *mygo.Window) { model.App.PlaybackManager.SeekBackOrPrevious() }},
		{Label: model.L("Next"), Click: func(*mygo.MenuItem, *mygo.Window) { model.App.PlaybackManager.SeekNext() }},
		{Label: model.L("Volume") + " +10%", Click: func(*mygo.MenuItem, *mygo.Window) { adjustVolume(model, 0.1) }},
		{Label: model.L("Volume") + " -10%", Click: func(*mygo.MenuItem, *mygo.Window) { adjustVolume(model, -0.1) }},
		mygo.Separator(),
		{Label: model.L("Quit") + " " + res.DisplayName, Click: func(*mygo.MenuItem, *mygo.Window) {
			if tray := getTray(); tray != nil {
				tray.SetVisible(false)
			}
			mygo.App.Quit()
		}},
	})
}
