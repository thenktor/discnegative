package ui

import (
	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func (m *Model) canRate() bool {
	if m.App == nil || m.App.ServerManager == nil {
		return false
	}
	_, ok := m.App.ServerManager.Server.(mediaprovider.SupportsRating)
	return ok
}

func (m *Model) canShare() bool {
	if m.App == nil || m.App.ServerManager == nil {
		return false
	}
	_, ok := m.App.ServerManager.Server.(mediaprovider.SupportsSharing)
	return ok
}

func (m *Model) canShareArtists() bool {
	if m.App == nil || m.App.ServerManager == nil {
		return false
	}
	provider, ok := m.App.ServerManager.Server.(mediaprovider.SupportsSharing)
	return ok && provider.CanShareArtists()
}

func (m *Model) canShareKind(kind string) bool {
	switch kind {
	case "artist":
		return m.canShareArtists()
	case "radio":
		return false
	default:
		return m.canShare()
	}
}

func (m *Model) canSaveQueueToServer() bool {
	if m.App == nil || m.App.ServerManager == nil {
		return false
	}
	_, ok := m.App.ServerManager.Server.(mediaprovider.CanSavePlayQueue)
	return ok
}

func (m *Model) addShareMenuItem(menu *mygoUI.Menu, id, kind string, disabled ...bool) {
	if !m.canShareKind(kind) {
		return
	}
	item := menu.Item(m.L("Share") + "…")
	if len(disabled) > 0 {
		item.Disabled(disabled[0])
	}
	item.OnClick(func() { m.showShare(id) })
}

func (m *Model) mediaArtistLinks(item mediaprovider.MediaItem) {
	if item == nil {
		return
	}
	if station, ok := item.(*mediaprovider.RadioStation); ok {
		if station.HomePageURL != "" {
			m.styleLink(mygoUI.Link(station.HomePageURL, "").OnClick(func() {
				m.openInfoURL(station.HomePageURL)
			})).Style(s.SingleLine(true))
		}
		return
	}
	meta := item.Metadata()
	m.multiRouteLinks(meta.Artists, meta.ArtistIDs, "artist:")
}
