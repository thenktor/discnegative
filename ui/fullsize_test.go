package ui

import (
	"context"
	"image"
	"image/color"
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func TestShowCoverLoadsFullsizeAndIgnoresStaleRequests(t *testing.T) {
	m := newCoverTestModel()
	m.extras.infoImage = mygoUI.NewSignal[mygoUI.ImageSource](nil)
	m.extras.infoCoverID = mygoUI.NewSignal("")
	m.extras.coverOpen = mygoUI.NewSignal(false)
	callbacks := make(map[string]func(image.Image, error))
	canceled := make(map[string]bool)
	m.fullCoverLoader = func(id string, callback func(image.Image, error)) context.CancelFunc {
		callbacks[id] = callback
		return func() { canceled[id] = true }
	}

	tt := mygoUI.NewTester(func() {
		m.ctx = mygoUI.Current()
		m.coverDialog()
		m.showCover("one")
		m.showCover("two")
	}, 240, 240)
	if m.extras.coverOpen.Peek() {
		t.Fatal("cover dialog opened before the full-size image arrived")
	}
	if !canceled["one"] {
		t.Fatal("superseded cover request was not canceled")
	}

	callbacks["one"](solidNowPlayingTestImage(color.RGBA{R: 255, A: 255}), nil)
	tt.Frame()
	if m.extras.coverOpen.Peek() || m.extras.infoImage.Peek() != nil {
		t.Fatal("stale cover response was applied")
	}

	callbacks["two"](solidNowPlayingTestImage(color.RGBA{B: 255, A: 255}), nil)
	tt.Frame()
	if !m.extras.coverOpen.Peek() || m.extras.infoImage.Peek() == nil {
		t.Fatal("full-size cover did not open the dialog")
	}
	if got := tt.Image().RGBAAt(120, 120); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("dialog center = %#v, want full-size blue image", got)
	}
}

func TestNowPlayingCardPrefersFullsizeCover(t *testing.T) {
	m := newNowPlayingLayoutModel(t)
	m.nowBackground = newNowPlayingBackgroundState()
	track := m.nowPlaying.Peek().(*mediaprovider.Track)
	track.CoverArtID = "cover"
	m.nowCoverID.Set("cover")
	m.covers["cover"] = &coverImage{signal: mygoUI.NewSignal[mygoUI.ImageSource](
		mygoUI.NewBitmap(solidNowPlayingTestImage(color.RGBA{R: 255, A: 255})),
	)}
	m.nowBackground.fullImage.Set(mygoUI.NewBitmap(solidNowPlayingTestImage(color.RGBA{B: 255, A: 255})))

	tt := mygoUI.NewTester(func() { nowPlayingPercentCell(m.nowPlayingCoverCard) }, 1000, 700)
	for range 3 {
		tt.Frame()
	}
	cover, _ := tt.Find("now-playing-cover")
	center := cover.Center()
	if got := tt.Image().RGBAAt(int(center.X), int(center.Y)); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("card center = %#v, want full-size blue image", got)
	}

	m.nowBackground.fullImage.Set(nil)
	tt.Frame()
	if got := tt.Image().RGBAAt(int(center.X), int(center.Y)); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("thumbnail fallback center = %#v, want red thumbnail", got)
	}
}

func TestPlaylistCoverIDFallback(t *testing.T) {
	playlist := &mediaprovider.PlaylistWithTracks{Playlist: mediaprovider.Playlist{ID: "playlist-id"}}
	if got := playlistCoverID(playlist); got != "playlist-id" {
		t.Fatalf("empty CoverArtID fallback = %q, want playlist-id", got)
	}
	playlist.CoverArtID = "cover-id"
	if got := playlistCoverID(playlist); got != "cover-id" {
		t.Fatalf("CoverArtID = %q, want cover-id", got)
	}
}
