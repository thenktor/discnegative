package ui

import (
	"strings"

	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
)

func (m *Model) detailOrCollectionHeader(route string) {
	kind, _, _ := strings.Cut(route, ":")
	if kind == "artist" {
		// Keep the full detail structure while artist data is loading so the
		// header does not pop in and move the page content.
		m.detailHeader(route)
		return
	}
	mygoUI.Dynamic(func() {
		if m.detailTitle.Get() != "" {
			m.detailHeader(route)
		} else {
			m.collectionHeader(route)
		}
	})
}

func (m *Model) collectionHeader(route string) {
	mygoUI.Column().Style(s.Width(s.Fill), s.Background(s.Palette.Surface)).Children(func() {
		mygoUI.Text(m.routeTitle(route)).Style(s.FontSize(24), s.FontWeight(s.Bold), s.Width(s.Fill), s.Padding(12, 16, 4, 16))
		m.browsingControls(route)
	})
}

func (m *Model) detailHeader(route string) {
	mygoUI.Column().Style(s.Width(s.Fill)).Children(func() {
		mygoUI.Row().Group().Style(s.Width(s.Fill), s.Margin(12), s.Padding(12, 16), s.Gap(16), s.Align(s.Start), m.themeBackground("PageHeader"), s.Radius(8)).Children(func() {
			m.detailCover()
			mygoUI.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(8)).Children(func() {
				mygoUI.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
					dynamicIconButton(m.compactHeaderIcon, m.L("Compact header"), func() { m.toggleCompactHeader(route) }).
						Disabled(func() bool { return m.detailTitle.Get() == "" }).
						Style(s.Invisible(true), s.GroupHover(s.Invisible(false)))
				})
				mygoUI.Text(func() string {
					if title := m.detailTitle.Get(); title != "" {
						return title
					}
					return m.L("Loading")
				}).Style(s.FontSize(24), s.FontWeight(s.Bold), s.Width(s.Fill), s.SingleLine(true))
				mygoUI.Show(func() bool {
					kind, _, _ := strings.Cut(route, ":")
					return (kind == "artist" || m.detailSubtitle.Get() != "") && !m.extras.compactHeader.Get()
				}, func() {
					m.detailByline(route)
				})
				m.detailActions(route)
			})
		})
		mygoUI.Row().Style(s.Width(s.Fill), s.Padding(4, 16, 8, 16)).Children(func() {
			m.pageSearchField(route)
		})
	})
}

func (m *Model) detailCover() {
	mygoUI.Show(func() bool { return m.extras.detailArtistImage.Get() != nil }, func() {
		mygoUI.Image(m.extras.detailArtistImage).Fit(mygoUI.Cover).Style(m.detailCoverStyle()).OnClick(m.showDetailImage)
	}, func() {
		kind, _, _ := strings.Cut(m.route.Peek(), ":")
		placeholder := iconDisc
		switch kind {
		case "album":
		case "artist":
			placeholder = iconPeople
		case "playlist":
			placeholder = iconPlaylist
		default:
			return
		}
		m.coverView(func() string { return m.detailCoverID.Get() }, placeholder, m.showDetailImage, nil).
			Style(m.detailCoverStyle())
	})
}

func (m *Model) detailCoverStyle() s.Attr {
	return s.Dynamic(func() s.Attr {
		if m.extras.compactHeader.Get() {
			return s.Of(s.Width(95), s.Height(95), m.imageRadius(), s.NoShrink(true))
		}
		return s.Of(s.Width(225), s.Height(225), m.imageRadius(), s.NoShrink(true))
	})
}
