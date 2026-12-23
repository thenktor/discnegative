package ui

import (
	"fmt"
	"math"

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

func shouldGroupAlbums(albums []*mediaprovider.Album) bool {
	if len(albums) == 0 || len(albums) > 50 {
		return false
	}
	for _, album := range albums {
		if album.ReleaseTypes&(mediaprovider.ReleaseTypeEP|mediaprovider.ReleaseTypeCompilation|mediaprovider.ReleaseTypeSingle) != 0 {
			return true
		}
	}
	return false
}

func (m *Model) computeAlbumGroups() []albumGroup {
	albums := m.filteredAlbums(m.albums)()
	groups := make(map[string][]*mediaprovider.Album)
	for _, album := range albums {
		title := "Albums"
		switch {
		case album.ReleaseTypes&mediaprovider.ReleaseTypeEP != 0:
			title = "EPs"
		case album.ReleaseTypes&mediaprovider.ReleaseTypeCompilation != 0:
			title = "Compilations"
		case album.ReleaseTypes&mediaprovider.ReleaseTypeSingle != 0:
			title = "Singles"
		}
		groups[title] = append(groups[title], album)
	}
	ordered := make([]albumGroup, 0, len(groups))
	for _, title := range []string{"Albums", "Compilations", "EPs", "Singles"} {
		if items := groups[title]; len(items) > 0 {
			ordered = append(ordered, albumGroup{title: title, albums: items})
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
		if !shouldGroupAlbums(m.albums.Peek()) {
			m.albumGrid(m.albums)
			return
		}
		state := m.pageState(m.route.Peek()).scroll
		mygoUI.ScrollView().Style(fillStyle, scrollbarReserveStyle).TrackScroll(state).Children(func() {
			mygoUI.Dynamic(m.artistAlbumGroupsContent)
		})
	})
}

func (m *Model) artistAlbumGroupsContent() {
	groups := m.computeAlbumGroups()
	if len(groups) == 0 {
		m.emptyCollectionMessage(m.L("No albums found"))
		return
	}
	mygoUI.Column().Style(s.Width(s.Fill), s.Gap(12), s.Padding(8)).Children(func() {
		for _, group := range groups {
			m.artistAlbumGroup(group, len(groups) > 1 || group.title != "Albums")
		}
	})
}

func (m *Model) toggleAlbumGroup(title string) {
	m.extras.collapsedAlbumGroups.Toggle(title)
	m.rememberPageControls(m.route.Peek())
}

func (m *Model) artistAlbumGroup(group albumGroup, showTitle bool) {
	title := m.L(group.title)
	collapsed := func() bool { return m.extras.collapsedAlbumGroups.Has(group.title) }
	height := mygoUI.NewSignal(float32(160))
	var grid *mygoUI.GridElement[*mediaprovider.Album, string]
	mygoUI.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		mygoUI.Show(showTitle, func() {
			mygoUI.ButtonBase().Label(title).OnClick(func() { m.toggleAlbumGroup(group.title) }).
				Style(s.Width(s.Fill), s.Padding(4)).Children(func() {
				mygoUI.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					mygoUI.Dynamic(func() {
						icon := iconMinus
						if collapsed() {
							icon = iconPlus
						}
						mygoUI.Icon(icon).Style(s.Width(16), s.Height(16))
					})
					mygoUI.Text(fmt.Sprintf("%s (%d)", title, len(group.albums))).Style(s.FontSize(18), s.FontWeight(s.Bold))
				})
			})
		})
		mygoUI.Show(func() bool { return !showTitle || !collapsed() }, func() {
			grid = mygoUI.GridView(group.albums, func(album *mediaprovider.Album) string { return album.ID },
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
				Label(m.L("Albums")).
				Style(s.Width(s.Fill), s.Height(height))
			grid.Children(func() { m.emptyCollectionMessage(m.L("No albums found")) })
			mygoUI.AfterFrame(func() {
				width := grid.LayoutBounds().W
				cardSize := m.extras.cardSize.Peek()
				gap := float32(8)
				columns := max(1, int(math.Floor(float64((width+gap)/(cardSize+gap)))))
				rows := (len(group.albums) + columns - 1) / columns
				cellHeight := cardSize + 60
				computed := float32(rows)*cellHeight + float32(max(0, rows-1))*gap + 16
				height.Set(max(160, computed))
			})
		})
	})
}
