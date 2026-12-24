package ui

import (
	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func (m *Model) selectedRelatedItems() []queueItem {
	selected := m.extras.relatedSelection.PeekKeys()
	wanted := make(map[int]bool, len(selected))
	for _, index := range selected {
		wanted[index] = true
	}
	var items []queueItem
	for _, item := range m.relatedItems()() {
		if wanted[item.Index] {
			items = append(items, item)
		}
	}
	return items
}

func (m *Model) selectAllRelated() {
	items := m.relatedItems()()
	indexes := make([]int, len(items))
	for i := range items {
		indexes[i] = i
	}
	m.extras.relatedSelection.Replace(indexes...)
}

func (m *Model) relatedList() {
	m.collectionOverlay(func() bool { return len(m.relatedItems()()) > 0 }, func() bool {
		return m.relatedLoad == nil || !m.relatedLoad.Get()
	}, m.L("No related tracks found"), m.relatedListContent)
}

func (m *Model) relatedListContent() {
	mygoUI.Column().Style(fillStyle, s.MinHeight(0)).Children(func() {
		list := mygoUI.List(m.relatedItems(), func(item queueItem) int { return item.Index },
			func(item queueItem, r mygoUI.ListRow) { m.queueRow(item, r, true) }).
			RowHeight(queueRowHeight).
			SelectMany(m.extras.relatedSelection).
			OnActivate(func(item queueItem) {
				m.App.PlaybackManager.LoadItems([]mediaprovider.MediaItem{item.Item}, backend.Replace, false)
				m.App.PlaybackManager.PlayFromBeginning()
			}).
			RowLabel(func(item queueItem) string { return item.Item.Metadata().Name }).
			Label(m.L("Related tracks")).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), scrollbarReserveStyle)
		withTrackSelection(list)
		list.TrackScroll(m.extras.relatedScroll)
		m.relatedFooter()
	})
}

func (m *Model) relatedFooter() {
	mygoUI.Row().Style(s.Width(s.Fill), s.Padding(6, 12), s.Align(s.Center)).Children(func() {
		mygoUI.Spacer()
		mygoUI.Text(func() string { return m.relatedFooterText() }).Style(s.FontSize(fyneTextSize), s.TextAlign(s.Center), m.monoStyle())
		mygoUI.Spacer()
		iconButton(iconReplaceList, m.L("Replace play queue with related tracks"), m.replaceQueueWithRelated)
	})
}
