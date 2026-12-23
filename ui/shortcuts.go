package ui

import (
	"github.com/egoist/mygo"
	mygoUI "github.com/egoist/mygo/ui"
)

var shortcutRoutes = []string{
	routeNowPlaying, routeFavorites, routeAlbums, routeArtists,
	routeGenres, routePlaylists, routeTracks, routeRadios,
}

func (m *Model) focusPageSearch() {
	if m.pageSearchRoute == "" || m.pageSearchRoute != m.route.Peek() {
		return
	}
	m.pageSearchInput.Focus()
}

func (m *Model) installAllShortcuts() {
	mygoUI.Shortcut(mygoUI.Cmd, mygoUI.KeyF, m.focusPageSearch)
	mygoUI.Shortcut(mygoUI.Cmd, mygoUI.KeyG, m.openQuickSearch)
	mygoUI.Shortcut(mygoUI.Cmd, mygoUI.KeyR, m.refresh)
	mygoUI.Shortcut(mygoUI.Cmd, mygoUI.KeyW, func() {
		if win := mygo.CurrentWindow(); win != nil {
			win.Close()
		}
	})
	mygoUI.Shortcut(mygoUI.Cmd, mygoUI.KeyComma, func() { m.navigate(routeSettings) })
	mygoUI.Shortcut(mygoUI.Cmd, mygoUI.KeyA, m.selectAllCurrent)
	mygoUI.Shortcut(mygoUI.Cmd|mygoUI.Shift, mygoUI.KeyA, m.unselectAll)
	mygoUI.Shortcut(0, mygoUI.KeySpace, func() { m.App.PlaybackManager.PlayPause() })
	mygoUI.Shortcut(0, mygoUI.KeyLeft, func() { m.App.PlaybackManager.SeekBySeconds(-10) })
	mygoUI.Shortcut(0, mygoUI.KeyRight, func() { m.App.PlaybackManager.SeekBySeconds(10) })
	mygoUI.Shortcut(mygoUI.Cmd, mygoUI.KeyLeft, m.back)
	mygoUI.Shortcut(mygoUI.Cmd, mygoUI.KeyRight, m.forward)
	mygoUI.Shortcut(mygoUI.Cmd, mygoUI.KeyBracketLeft, m.back)
	mygoUI.Shortcut(mygoUI.Cmd, mygoUI.KeyBracketRight, m.forward)
	mygoUI.Shortcut(0, mygoUI.KeyBack, m.back)
	mygoUI.Shortcut(0, mygoUI.KeyForward, m.forward)
	mygoUI.Shortcut(0, mygoUI.KeyPageUp, func() { m.scrollBy(-400) })
	mygoUI.Shortcut(0, mygoUI.KeyPageDown, func() { m.scrollBy(400) })

	keys := []mygoUI.Key{mygoUI.Key1, mygoUI.Key2, mygoUI.Key3, mygoUI.Key4, mygoUI.Key5, mygoUI.Key6, mygoUI.Key7, mygoUI.Key8}
	for i, route := range shortcutRoutes {
		route := route
		mygoUI.Shortcut(mygoUI.Cmd, keys[i], func() { m.navigate(route) })
	}
}

func (m *Model) scrollBy(delta float32) {
	state := m.pageState(m.route.Peek()).scroll
	y := state.Y() + delta
	if y < 0 {
		y = 0
	}
	if maxY := state.MaxY(); y > maxY {
		y = maxY
	}
	state.ScrollTo(0, y)
}
