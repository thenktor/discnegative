package ui

import (
	"image"
	"image/color"
	"testing"
	"time"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
)

func solidNowPlayingTestImage(c color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

func TestBlurNowPlayingCover(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 600, 400))
	for y := 0; y < 400; y++ {
		for x := 0; x < 600; x++ {
			value := uint8(0)
			if (x/10)%2 == 0 {
				value = 255
			}
			img.SetRGBA(x, y, color.RGBA{R: value, G: value, B: value, A: 255})
		}
	}
	blurred := blurNowPlayingCover(img)
	if got, want := blurred.Bounds().Size(), (image.Point{X: 300, Y: 200}); got != want {
		t.Fatalf("blurred cover size = %v, want %v", got, want)
	}
	intermediate := false
	bounds := blurred.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y && !intermediate; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, _ := blurred.At(x, y).RGBA()
			if r == g && g == b && r > 0 && r < 65535 {
				intermediate = true
				break
			}
		}
	}
	if !intermediate {
		t.Fatal("blur did not soften the sharp test pattern")
	}
}

func TestDominantNowPlayingColor(t *testing.T) {
	got := dominantNowPlayingColor(solidNowPlayingTestImage(color.RGBA{R: 255, A: 255}))
	if got.R < 200 || got.G > 60 || got.B > 60 || got.A != 255 {
		t.Fatalf("dominant color = %+v, want opaque red", got)
	}
}

func TestNowPlayingBackgroundLayers(t *testing.T) {
	previousThemeManager := currentThemeManager
	t.Cleanup(func() { currentThemeManager = previousThemeManager })
	themes := newThemeManager(&backend.App{Config: backend.DefaultConfig("test")})
	themes.rebuild()
	state := newNowPlayingBackgroundState()
	m := &Model{nowBackground: state, themes: themes}
	state.image.Set(mygoUI.NewBitmap(solidNowPlayingTestImage(color.RGBA{R: 255, A: 255})))

	tt := mygoUI.NewTester(func() {
		mygoUI.Current().SetTheme(themes.dark)
		m.nowPlayingBackgroundLayers()
	}, 200, 100)
	assertNowPlayingPixel := func(x, y int, want color.RGBA, tolerance uint8) {
		t.Helper()
		got := tt.Image().RGBAAt(x, y)
		channels := [][2]uint8{{got.R, want.R}, {got.G, want.G}, {got.B, want.B}}
		for _, pair := range channels {
			difference := int(pair[0]) - int(pair[1])
			if difference < 0 {
				difference = -difference
			}
			if difference > int(tolerance) {
				t.Fatalf("pixel (%d,%d) = %#v, want near %#v", x, y, got, want)
			}
		}
	}

	// The image is fully opaque at the top; the vertical gradient reaches the
	// theme's page background at the bottom.
	assertNowPlayingPixel(100, 2, color.RGBA{R: 255, A: 255}, 20)
	background := themes.color("PageBackground", true)
	assertNowPlayingPixel(100, 97, color.RGBA{R: background.R, G: background.G, B: background.B, A: 255}, 20)

	state.image.Set(mygoUI.NewBitmap(solidNowPlayingTestImage(color.RGBA{B: 255, A: 255})))
	tt.Advance(nowPlayingBackgroundFade + 100*time.Millisecond)
	assertNowPlayingPixel(100, 2, color.RGBA{B: 255, A: 255}, 20)

	// With no image, the dominant color takes over the gradient's start.
	state.image.Set(nil)
	state.color.Set(makeNowPlayingColor(color.RGBA{R: 255, A: 255}))
	tt.Frame()
	assertNowPlayingPixel(100, 2, color.RGBA{R: 255, A: 255}, 20)
}
