package ui

import (
	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func (m *Model) routeLink(label, route string) mygoUI.Element {
	return m.styleLink(mygoUI.Link(label, "").OnClick(func() { m.navigate(route) }))
}

func (m *Model) routeLinkFunc(label func() string, route func() string) mygoUI.Element {
	return m.styleLink(mygoUI.Link(label, "").OnClick(func() { m.navigate(route()) }))
}

func (m *Model) multiRouteLinks(names, ids []string, prefix string, attrs ...s.Attr) {
	for i, name := range names {
		if i > 0 {
			mygoUI.Text(", ").Style(attrs...)
		}
		id := name
		if i < len(ids) && ids[i] != "" {
			id = ids[i]
		}
		name, id := name, id
		m.styleLink(mygoUI.Link(name, "").OnClick(func() { m.navigate(prefix + id) })).Style(attrs...)
	}
}

func (m *Model) tabLink(label string, active func() bool, onClick func()) mygoUI.Element {
	return m.styleLink(mygoUI.Link(label, "").OnClick(onClick)).Style(s.Dynamic(func() s.Attr {
		if active() {
			return s.Of(s.TextColor(s.Palette.Text), s.Underline(true), s.DecorationColor(s.Palette.Accent), s.FontWeight(s.Bold), s.Padding(8, 12))
		}
		return s.Of(m.themeText("Hyperlink"), s.Underline(false), s.Padding(8, 12))
	}))
}

func (m *Model) detailFavoriteIcon() *mygoUI.SVG {
	if m.extras.detailFavorite.Get() {
		return iconHeartFilled
	}
	return iconHeartOutline
}

func (m *Model) nowPlayingFavoriteIcon() *mygoUI.SVG {
	item := m.nowPlaying.Get()
	track, _ := item.(*mediaprovider.Track)
	if track != nil && track.Favorite {
		return iconHeartFilled
	}
	return iconHeartOutline
}

func (m *Model) compactHeaderIcon() *mygoUI.SVG {
	if m.extras.compactHeader.Get() {
		return iconPlus
	}
	return iconMinus
}

func (m *Model) toggleDetailFavorite(kind, id string) {
	favorite := !m.extras.detailFavorite.Peek()
	m.extras.detailFavorite.Set(favorite)
	m.setMediaFavorite(kind, id, favorite)
}

func (m *Model) toggleNowPlayingFavorite() {
	if track := m.currentTrack(); track != nil {
		m.setTrackFavorite([]*mediaprovider.Track{track}, !track.Favorite)
	}
}
