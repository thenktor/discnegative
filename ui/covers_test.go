package ui

import (
	"bytes"
	"image"
	"image/color"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func newCoverTestModel() *Model {
	return &Model{
		tr:           newTranslator("en"),
		extras:       &modelExtras{settingsRoundedCorners: mygoUI.NewSignal(true)},
		covers:       make(map[string]*coverImage),
		coverVersion: mygoUI.NewSignal(0),
	}
}

func centralColorCount(img *image.RGBA) int {
	bounds := img.Bounds()
	x0 := bounds.Min.X + bounds.Dx()/4
	x1 := bounds.Max.X - bounds.Dx()/4
	y0 := bounds.Min.Y + bounds.Dy()/4
	y1 := bounds.Max.Y - bounds.Dy()/4
	colors := make(map[color.RGBA]struct{})
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			colors[img.RGBAAt(x, y)] = struct{}{}
		}
	}
	return len(colors)
}

func TestCoverPlaceholderUntilThumbnailArrives(t *testing.T) {
	m := newCoverTestModel()
	thumbnail := mygoUI.NewSignal[mygoUI.ImageSource](nil)
	m.covers["cover"] = &coverImage{signal: thumbnail}
	tt := mygoUI.NewTester(func() {
		m.coverView(func() string { return "cover" }, iconDisc, nil, nil).
			Style(s.Width(120), s.Height(120))
	}, 120, 120)

	if got := centralColorCount(tt.Image()); got < 2 {
		t.Fatalf("placeholder center has %d colors, want a visible icon over its background", got)
	}

	red := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for i := 0; i < len(red.Pix); i += 4 {
		red.Pix[i] = 255
		red.Pix[i+3] = 255
	}
	thumbnail.Set(mygoUI.NewBitmap(red))
	tt.Frame()
	if got := tt.Image().RGBAAt(60, 60); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("loaded thumbnail did not replace placeholder: center = %#v", got)
	}

	thumbnail.Set(nil)
	tt.Frame()
	if got := centralColorCount(tt.Image()); got < 2 {
		t.Fatalf("placeholder did not return when thumbnail became unavailable: %d center colors", got)
	}
}

func TestCoverPlayButtonHoverAndClick(t *testing.T) {
	m := newCoverTestModel()
	opens, plays := 0, 0
	tt := mygoUI.NewTester(func() {
		m.coverView(func() string { return "" }, iconDisc,
			func() { opens++ }, func() { plays++ }).
			Label("cover").Style(s.Width(200), s.Height(200), s.Margin(20))
	}, 240, 240)

	if err := tt.Click("Play"); err == nil {
		t.Fatal("play button took a click before the cover was hovered")
	}
	cover, ok := tt.Find("cover")
	if !ok {
		t.Fatal("cover not found")
	}
	corner := mygoUI.Point{X: cover.X + 5, Y: cover.Y + 5}
	tt.MoveTo(corner)
	tt.Advance(200 * time.Millisecond)
	play, ok := tt.Find("Play")
	if !ok || play.W != 40 || play.H != 40 {
		t.Fatalf("play button after cover hover = %+v, %v; want visible 40×40", play, ok)
	}

	tt.MoveTo(play.Center())
	tt.Advance(200 * time.Millisecond)
	play, ok = tt.Find("Play")
	if !ok || play.W != 50 || play.H != 50 {
		t.Fatalf("play button while directly hovered = %+v, %v; want 50×50", play, ok)
	}
	if err := tt.Click("Play"); err != nil {
		t.Fatalf("click play button: %v", err)
	}
	if plays != 1 || opens != 0 {
		t.Fatalf("play click produced plays=%d opens=%d, want 1 and 0", plays, opens)
	}

	tt.MoveTo(corner)
	tt.Advance(200 * time.Millisecond)
	tt.ClickAt(corner)
	if plays != 1 || opens != 1 {
		t.Fatalf("cover click produced plays=%d opens=%d, want 1 and 1", plays, opens)
	}

	tt.MoveTo(mygoUI.Point{})
	tt.Advance(200 * time.Millisecond)
	if err := tt.Click("Play"); err == nil {
		t.Fatal("play button remained clickable after the pointer left the cover")
	}
}

func TestCoverMoreButtonHoverAndMenu(t *testing.T) {
	m := newCoverTestModel()
	builds := 0
	menu := func(menu *mygoUI.Menu) {
		builds++
		menu.Item("Test action")
	}
	tt := mygoUI.NewTester(func() {
		m.coverView(func() string { return "" }, iconDisc, func() {}, nil, menu).
			Label("cover").Style(s.Width(200), s.Height(200), s.Margin(20))
	}, 240, 240)

	if err := tt.Click("Actions"); err == nil {
		t.Fatal("more button took a click before the cover was hovered")
	}
	if _, ok := tt.Find("Favorite"); ok {
		t.Fatal("unexpected favorite button on cover")
	}
	cover, _ := tt.Find("cover")
	corner := mygoUI.Point{X: cover.X + 5, Y: cover.Y + 5}
	tt.MoveTo(corner)
	tt.Advance(200 * time.Millisecond)
	more, ok := tt.Find("Actions")
	if !ok || more.W != 28 || more.H != 28 {
		t.Fatalf("more button after hover = %+v, %v; want visible 28×28", more, ok)
	}
	wantX := cover.X + cover.W - 34
	wantY := cover.Y + cover.H - 34
	if more.X-wantX > 1 || wantX-more.X > 1 || more.Y-wantY > 1 || wantY-more.Y > 1 {
		t.Fatalf("more button position = %+v, want x≈%v y≈%v", more, wantX, wantY)
	}

	if err := tt.Click("Actions"); err != nil {
		t.Fatalf("click more button: %v", err)
	}
	if builds == 0 || !slices.Contains(tt.Menu(), "Test action") {
		t.Fatalf("more menu did not open: builds=%d menu=%v", builds, tt.Menu())
	}
	tt.Key(0, mygoUI.KeyEscape)
	tt.MoveTo(mygoUI.Point{})
	tt.Advance(200 * time.Millisecond)
	if err := tt.Click("Actions"); err == nil {
		t.Fatal("more button remained clickable after the pointer left the cover")
	}
}

func TestAlbumCoverUsesDiscPlaceholder(t *testing.T) {
	m := newCoverTestModel()
	album := &mediaprovider.Album{}
	albumView := mygoUI.NewTester(func() {
		m.albumCover(album).Style(s.Width(120), s.Height(120), s.Margin(20))
	}, 160, 160)
	reference := mygoUI.NewTester(func() {
		m.coverView(func() string { return "" }, iconDisc, nil, nil).
			Style(s.Width(120), s.Height(120), s.Margin(20))
	}, 160, 160)
	if !bytes.Equal(albumView.Image().Pix, reference.Image().Pix) {
		t.Fatal("album cover placeholder differs from the original disc-icon placeholder")
	}
}
