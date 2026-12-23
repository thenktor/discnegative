package ui

import (
	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
)

func (m *Model) favoritesAlbumsPanel() {
	hasItems := mygoUI.NewMemo(func() bool { return len(m.filteredAlbums(m.albums)()) > 0 })
	m.favoritesPanel(hasItems.Get, m.L("No albums found"), m.albumsPage)
}

func (m *Model) favoritesArtistsPanel() {
	hasItems := mygoUI.NewMemo(func() bool { return len(m.filteredArtists()()) > 0 })
	m.favoritesPanel(hasItems.Get, m.L("No artists found"), m.artistsPage)
}

func (m *Model) favoritesTracksPanel() {
	hasItems := mygoUI.NewMemo(func() bool { return len(m.filteredTracks(m.tracks)()) > 0 })
	m.favoritesPanel(hasItems.Get, m.L("No tracks found"), m.tracksPage)
}

func (m *Model) favoritesPanel(hasItems func() bool, emptyText string, content func()) {
	mygoUI.Column().Style(fillStyle, s.MinHeight(0)).Children(func() {
		mygoUI.Show(hasItems, content)
		mygoUI.Show(func() bool { return m.loading.Get() && !hasItems() }, func() {
			m.favoritesLoadingState()
		})
		mygoUI.Show(func() bool { return !m.loading.Get() && !hasItems() }, func() {
			m.favoritesEmptyState(emptyText)
		})
	})
}

func (m *Model) favoritesLoadingState() {
	mygoUI.Box().Style(fillStyle, s.Align(s.Center), s.Justify(s.Center)).Label("favorites-loading").Children(func() {
		mygoUI.Row().Style(s.Gap(8), s.Align(s.Center), s.Justify(s.Center)).Label("favorites-loading-content").Children(func() {
			mygoUI.Spinner().Label(m.L("Loading")).Style(s.Width(20), s.Height(20))
			mygoUI.Text(m.L("Loading")+"…").Style(s.FontSize(fyneSubHeadingSize), s.TextColor(s.Palette.TextMuted), s.NoWrap(true)).Label("favorites-loading-message")
		})
	})
}

func (m *Model) favoritesEmptyState(text string) {
	mygoUI.Box().Style(fillStyle, s.Align(s.Center), s.Justify(s.Center)).Label("favorites-empty").Children(func() {
		mygoUI.Row().Style(s.Gap(8), s.Align(s.Center), s.Justify(s.Center)).Label("favorites-empty-content").Children(func() {
			mygoUI.Icon(iconInfo).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.TextMuted)).Label("favorites-empty-icon")
			mygoUI.Text(text).Style(s.FontSize(fyneSubHeadingSize), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text), s.NoWrap(true)).Label("favorites-empty-message")
		})
	})
}
