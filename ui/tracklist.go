package ui

import (
	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
)

func withTrackSelection[T any, K comparable](list *mygoUI.ListElement[T, K]) *mygoUI.ListElement[T, K] {
	// Fyne paints selected rows with SelectionColor and leaves title and
	// hyperlink colors unchanged. MyGo otherwise uses Accent/AccentText when
	// the list has focus, which makes the row and artist the same color.
	return list.SelectionColor(s.Palette.Selection).SelectionTextColor(s.Palette.Text)
}

func (m *Model) trackListHeader() {
	mygoUI.Row().Style(s.Width(s.Fill), s.Padding(6, 12), s.Gap(8), s.Align(s.Center), m.themeBackground("ListHeader")).Children(func() {
		mygoUI.Text("#").Style(s.Width(30), s.FontWeight(s.Bold))
		mygoUI.Text(m.L("Title")).Style(s.Grow(1), s.FontWeight(s.Bold))
		mygoUI.Show(func() bool { return m.columnVisible("Artist") }, func() {
			mygoUI.Text(m.L("Artist")).Style(s.Width(180), s.FontWeight(s.Bold))
		})
		mygoUI.Show(func() bool { return m.columnVisible("Album") }, func() {
			mygoUI.Text(m.L("Album")).Style(s.Width(180), s.FontWeight(s.Bold))
		})
		mygoUI.Show(func() bool { return m.columnVisible("Time") }, func() {
			mygoUI.Text(m.L("Time")).Style(s.Width(56), s.FontWeight(s.Bold))
		})
		mygoUI.Show(func() bool { return m.columnVisible("Favorite") }, func() {
			mygoUI.Text(m.L("Fav.")).Style(s.Width(40), s.FontWeight(s.Bold))
		})
		mygoUI.Show(func() bool { return m.columnVisible("Rating") && !m.extras.settingsDisableRatings.Get() }, func() {
			mygoUI.Text(m.L("Rating")).Style(s.Width(48), s.FontWeight(s.Bold))
		})
		mygoUI.Show(func() bool { return m.columnVisible("Plays") }, func() {
			mygoUI.Text(m.L("Plays")).Style(s.Width(56), s.FontWeight(s.Bold))
		})
		iconMenuButton(iconSort, m.L("Sort"), m.trackSortMenu)
	})
}

func (m *Model) trackSortMenu(menu *mygoUI.Menu) {
	for _, order := range trackSortOptions {
		order := order
		name := order
		if name == "" {
			name = m.L("Default")
		}
		menu.Item(name).Radio(m.extras.trackSort.Peek() == order).OnClick(func() { m.setTrackSort(order) })
	}
	menu.Separator()
	menu.Item(m.L("Columns")).OnClick(func() { m.extras.columnsOpen.Set(true) })
}
