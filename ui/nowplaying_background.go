package ui

import (
	"context"
	"image"
	"image/color"
	"log"
	"time"

	"github.com/boxes-ltd/imaging"
	"github.com/cenkalti/dominantcolor"
	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
)

const nowPlayingBackgroundFade = 225 * time.Millisecond

type nowPlayingBackgroundState struct {
	image      *mygoUI.Signal[mygoUI.ImageSource]
	fullImage  *mygoUI.Signal[mygoUI.ImageSource]
	color      *mygoUI.Signal[s.Color]
	id         string
	generation uint64
	cancel     context.CancelFunc
}

func newNowPlayingBackgroundState() *nowPlayingBackgroundState {
	return &nowPlayingBackgroundState{
		image:     mygoUI.NewSignal[mygoUI.ImageSource](nil),
		fullImage: mygoUI.NewSignal[mygoUI.ImageSource](nil),
		color:     mygoUI.NewSignal(s.Transparent),
	}
}

func (b *nowPlayingBackgroundState) close() {
	b.generation++
	if b.cancel != nil {
		b.cancel()
		b.cancel = nil
	}
}

// updateNowPlayingBackground fetches the full-size cover used by the original
// Now Playing page. A forced update invalidates the old request when the user
// changes the background setting, even while the settings page is visible.
func (m *Model) updateNowPlayingBackground(force bool) {
	state := m.nowBackground
	if state == nil {
		return
	}
	if force {
		state.close()
		state.id = ""
		state.image.Set(nil)
		state.fullImage.Set(nil)
		state.color.Set(s.Transparent)
	}
	if m.route == nil || m.route.Peek() != routeNowPlaying || m.nowCoverID == nil {
		return
	}
	id := m.nowCoverID.Peek()
	if !force && state.id == id {
		return
	}
	if state.cancel != nil {
		state.cancel()
		state.cancel = nil
	}
	state.generation++
	generation := state.generation
	state.id = id
	if id == "" {
		state.image.Set(nil)
		state.fullImage.Set(nil)
		state.color.Set(s.Transparent)
		return
	}
	if m.App == nil || m.App.ImageManager == nil {
		return
	}

	blurred := true
	if m.extras != nil && m.extras.settingsNowPlayingBackground != nil {
		blurred = m.extras.settingsNowPlayingBackground.Peek()
	}
	state.cancel = m.App.ImageManager.GetFullSizeCoverArtAsync(id, func(img image.Image, err error) {
		if err != nil {
			log.Printf("error loading Now Playing background: %v", err)
		}
		var processed image.Image
		var dominant s.Color
		if img != nil {
			if blurred {
				processed = blurNowPlayingCover(img)
			} else {
				dominant = dominantNowPlayingColor(img)
			}
		}
		m.post(func() {
			if generation != state.generation || id != m.nowCoverID.Peek() {
				return
			}
			state.cancel = nil
			if img == nil {
				state.image.Set(nil)
				state.fullImage.Set(nil)
				state.color.Set(s.Transparent)
				return
			}
			state.fullImage.Set(mygoUI.NewBitmap(img))
			if blurred {
				state.color.Set(s.Transparent)
				state.image.Set(mygoUI.NewBitmap(processed))
			} else {
				state.image.Set(nil)
				state.color.Set(dominant)
			}
		})
	})
}

// blurNowPlayingCover matches the original 300-pixel resize and blur before
// the image is stretched across the page.
func blurNowPlayingCover(img image.Image) image.Image {
	resized := imaging.Resize(img, 300, 0, imaging.NearestNeighbor)
	return imaging.Blur(resized, 10.0)
}

func dominantNowPlayingColor(img image.Image) s.Color {
	return makeNowPlayingColor(dominantcolor.Find(img))
}

func makeNowPlayingColor(c color.Color) s.Color {
	r, g, b, a := c.RGBA()
	return s.RGBA(uint8(r>>8), uint8(g>>8), uint8(b>>8), float32(a)/65535)
}

func (m *Model) nowPlayingBackgroundLayers() {
	state := m.nowBackground
	if state == nil || m.themes == nil {
		return
	}
	mygoUI.Show(func() bool { return state.image.Get() != nil }, func() {
		mygoUI.Image(state.image).Fit(mygoUI.FillBox).
			Style(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Left(0)).
			ContentTransition(mygoUI.ContentTransition{
				Animation: mygoUI.Animation{Duration: nowPlayingBackgroundFade},
			})
	})
	mygoUI.Box().Style(
		s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Left(0),
		s.Dynamic(func() s.Attr {
			m.themes.revision.Get()
			return mygoUI.GradientFill(mygoUI.LinearGradient{
				From:  state.color.Get(),
				To:    m.themes.color("PageBackground", mygoUI.Current().Theme().Dark),
				Angle: 180,
			})
		}),
	)
}
