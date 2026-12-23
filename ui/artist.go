package ui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func (m *Model) artistDetailView(route string) {
	mygoUI.Column().Style(fillStyle, s.MinHeight(0)).Children(func() {
		m.artistTabBar(route)
		mygoUI.TabPanels(m.detailTab,
			m.artistAlbumsView,
			func() {
				mygoUI.Column().Style(fillStyle, s.MinHeight(0)).Children(func() {
					m.trackListHeader()
					m.trackList(m.extras.topTracks)
				})
			},
			m.tracksPage,
		).Style(s.Grow(1), s.MinHeight(0))
	})
}

func (m *Model) artistTabBar(route string) {
	mygoUI.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(4, 12)).Children(func() {
		m.tabLink(m.L("Discography"), func() bool { return m.detailTab.Get() == 0 }, func() {
			m.detailTab.Set(0)
			m.rememberRouteTab(route)
		})
		m.tabLink(m.L("Top Tracks"), func() bool { return m.detailTab.Get() == 1 }, func() {
			m.detailTab.Set(1)
			m.rememberRouteTab(route)
		})
		m.tabLink(m.L("All Tracks"), func() bool { return m.detailTab.Get() == 2 }, func() {
			m.detailTab.Set(2)
			m.rememberRouteTab(route)
		})
		mygoUI.Spacer()
		iconMenuButton(iconSort, m.L("Sort"), m.artistSortMenu)
	})
}

func (m *Model) artistSortMenu(menu *mygoUI.Menu) {
	if m.detailTab.Peek() == 0 {
		for _, order := range []string{"Year (ascending)", "Year (descending)", "Name (A-Z)"} {
			order := order
			menu.Item(order).Radio(m.extras.discographySort.Peek() == order).OnClick(func() { m.setDiscographySort(order) })
		}
		menu.Separator()
		menu.Item(m.L("Grid")).OnClick(func() { m.setViewMode("grid") })
		menu.Item(m.L("List")).OnClick(func() { m.setViewMode("list") })
		menu.Item(m.L("Columns")).OnClick(func() { m.extras.columnsOpen.Set(true) })
		return
	}
	for _, order := range trackSortOptions {
		order := order
		name := order
		if name == "" {
			name = m.L("Default")
		}
		menu.Item(name).Radio(m.extras.trackSort.Peek() == order).OnClick(func() { m.setTrackSort(order) })
	}
}

type albumGroup struct {
	title  string
	albums []*mediaprovider.Album
}

func (m *Model) computeAlbumGroups() []albumGroup {
	albums := m.filteredAlbums(m.albums)()
	groups := make(map[string][]*mediaprovider.Album)
	for _, album := range albums {
		title := "Albums"
		switch {
		case album.ReleaseTypes&mediaprovider.ReleaseTypeCompilation != 0:
			title = "Compilations"
		case album.ReleaseTypes&mediaprovider.ReleaseTypeEP != 0:
			title = "EPs"
		case album.ReleaseTypes&mediaprovider.ReleaseTypeSingle != 0:
			title = "Singles"
		case album.ReleaseTypes&mediaprovider.ReleaseTypeLive != 0:
			title = "Live"
		case album.ReleaseTypes&mediaprovider.ReleaseTypeRemix != 0:
			title = "Remixes"
		case album.ReleaseTypes&^mediaprovider.ReleaseTypeAlbum != 0:
			title = "Other releases"
		}
		groups[title] = append(groups[title], album)
	}
	ordered := make([]albumGroup, 0, len(groups))
	for _, title := range []string{"Albums", "Compilations", "EPs", "Singles", "Live", "Remixes", "Other releases"} {
		if items := groups[title]; len(items) > 0 {
			ordered = append(ordered, albumGroup{title: m.L(title), albums: items})
		}
	}
	return ordered
}

func (m *Model) artistAlbumsView() {
	mygoUI.DynamicOn(m.extras.viewMode.Get, func(mode string) {
		if mode == "list" {
			m.albumList(m.albums)
			return
		}
		state := m.pageState(m.route.Peek()).scroll
		mygoUI.ScrollView().Style(fillStyle).TrackScroll(state).Children(func() {
			mygoUI.Dynamic(m.artistAlbumGroupsContent)
		})
	})
}

func (m *Model) artistAlbumGroupsContent() {
	groups := m.computeAlbumGroups()
	if len(groups) == 0 {
		mygoUI.Text(m.L("No albums found")).Style(s.Padding(20), mutedStyle)
		return
	}
	mygoUI.Column().Style(s.Width(s.Fill), s.Gap(12), s.Padding(8)).Children(func() {
		for _, group := range groups {
			m.artistAlbumGroup(group, len(groups) > 1 || group.title != m.L("Albums"))
		}
	})
}

func (m *Model) artistAlbumGroup(group albumGroup, showTitle bool) {
	mygoUI.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		mygoUI.Show(showTitle, func() {
			mygoUI.Text(fmt.Sprintf("%s (%d)", group.title, len(group.albums))).Style(s.FontSize(18), s.FontWeight(s.Bold))
		})
		rows := (len(group.albums) + 3) / 4
		height := float32(rows)*m.extras.cardSize.Peek() + float32(rows+1)*70
		if height < 160 {
			height = 160
		}
		grid := mygoUI.GridView(group.albums, func(album *mediaprovider.Album) string { return album.ID },
			func(album *mediaprovider.Album, r mygoUI.ListRow) {
				r.Element().ContextMenu(func(menu *mygoUI.Menu) { m.albumMenu(menu, album) })
				mygoUI.Column().Style(fillStyle, s.Gap(4)).Children(func() {
					m.albumCover(album, func(menu *mygoUI.Menu) { m.albumMenu(menu, album) }).Style(s.Grow(1), s.MinHeight(0))
					m.routeLink(album.Name, "album:"+album.ID).Style(s.SingleLine(true), s.FontWeight(s.Bold))
					mygoUI.Text(fmt.Sprintf("%d", album.YearOrZero())).Style(s.TextColor(s.Palette.Text), s.FontSize(fyneSuffixSize))
				})
			}).CellSize(m.extras.cardSize.Peek(), m.extras.cardSize.Peek()+60).
			SelectMany(m.extras.albumSelection).
			OnActivate(func(album *mediaprovider.Album) { m.navigate("album:" + album.ID) }).
			ItemLabel(func(album *mediaprovider.Album) string { return album.Name }).
			Style(s.Width(s.Fill), s.Height(height))
		grid.Children(func() { mygoUI.Text(m.L("No albums found")).Style(mutedStyle) })
	})
}
