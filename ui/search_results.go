package ui

import (
	"fmt"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func searchResultKey(result *mediaprovider.SearchResult) string {
	return fmt.Sprintf("%d:%s", result.Type, result.ID)
}

func (m *Model) searchCountLabel(singular string, size int) string {
	noun := m.L(singular)
	if size != 1 {
		noun = m.L(singular + "s")
	}
	return fmt.Sprintf("%d %s", size, noun)
}

func (m *Model) searchResultSecondary(result *mediaprovider.SearchResult) string {
	switch result.Type {
	case mediaprovider.ContentTypeAlbum, mediaprovider.ContentTypeTrack, mediaprovider.ContentTypeOther:
		return result.ArtistName
	case mediaprovider.ContentTypeArtist:
		return m.searchCountLabel("album", result.Size)
	case mediaprovider.ContentTypePlaylist:
		return m.searchCountLabel("track", result.Size)
	case mediaprovider.ContentTypeRadioStation, mediaprovider.ContentTypeGenre:
		if result.Size > 0 {
			return m.searchCountLabel("album", result.Size)
		}
	}
	return ""
}

func (m *Model) searchResultSubtitle(result *mediaprovider.SearchResult) string {
	secondary := m.searchResultSecondary(result)
	if result.Type == mediaprovider.ContentTypeOther {
		return secondary
	}
	subtitle := m.L(result.Type.String())
	if secondary != "" {
		subtitle += " · " + secondary
	}
	return subtitle
}

func (m *Model) searchResultIcon(data []byte) mygoUI.ImageSource {
	if len(data) == 0 {
		return nil
	}
	if m.searchIcons == nil {
		m.searchIcons = make(map[string]mygoUI.ImageSource)
	}
	key := string(data)
	if icon, ok := m.searchIcons[key]; ok {
		return icon
	}
	icon, err := mygoUI.DecodeImage(data)
	if err != nil {
		m.searchIcons[key] = nil
		return nil
	}
	m.searchIcons[key] = icon
	return icon
}

func (m *Model) searchResultPlaceholder(result *mediaprovider.SearchResult) mygoUI.ImageSource {
	if icon := m.searchResultIcon(result.Icon); icon != nil {
		return customCoverIcon{ImageSource: icon}
	}
	switch result.Type {
	case mediaprovider.ContentTypeAlbum:
		return iconDisc
	case mediaprovider.ContentTypeArtist:
		return iconPeople
	case mediaprovider.ContentTypePlaylist:
		return iconPlaylist
	case mediaprovider.ContentTypeGenre:
		return iconGenre
	case mediaprovider.ContentTypeRadioStation:
		return iconBroadcast
	default:
		return iconMusicNotes
	}
}
