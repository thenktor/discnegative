package ui

import (
	"image"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
)

func compositeSelectionColor(foreground, background s.Color) color.RGBA {
	alpha := float32(foreground.A) / 255
	channel := func(front, back uint8) uint8 {
		return uint8(float32(front)*alpha + float32(back)*(1-alpha) + 0.5)
	}
	return color.RGBA{
		R: channel(foreground.R, background.R),
		G: channel(foreground.G, background.G),
		B: channel(foreground.B, background.B),
		A: 255,
	}
}

func colorChannelDistance(a, b color.RGBA) int {
	distance := 0
	for _, pair := range [][2]uint8{{a.R, b.R}, {a.G, b.G}, {a.B, b.B}} {
		difference := int(pair[0]) - int(pair[1])
		if difference < 0 {
			difference = -difference
		}
		distance = max(distance, difference)
	}
	return distance
}

func countPixelsMatching(img *image.RGBA, rect mygoUI.Rect, match func(color.RGBA) bool) int {
	count := 0
	bounds := img.Bounds()
	x0 := max(bounds.Min.X, int(rect.X)-2)
	y0 := max(bounds.Min.Y, int(rect.Y)-2)
	x1 := min(bounds.Max.X, int(rect.X+rect.W)+2)
	y1 := min(bounds.Max.Y, int(rect.Y+rect.H)+2)
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if match(img.RGBAAt(x, y)) {
				count++
			}
		}
	}
	return count
}

func TestTrackSelectionUsesThemeSelectionColor(t *testing.T) {
	themes, _ := newBundledThemeTestManager(t, "")
	items := []string{"selected", "other"}
	selected := mygoUI.NewSet[string]("selected")
	tt := mygoUI.NewTester(func() {
		mygoUI.Current().SetTheme(themes.dark)
		list := mygoUI.List(items, func(item string) string { return item },
			func(item string, row mygoUI.ListRow) {
				mygoUI.Row().Style(rowStyle).Children(func() {
					mygoUI.Text("Title").Label("title-" + item).Style(s.Width(100))
					mygoUI.Spacer()
					mygoUI.Text("Artist").Label("artist-"+item).
						Style(s.Width(100), s.TextColor(themes.color("Hyperlink", true)))
				})
			}).RowHeight(40).SelectMany(selected)
		withTrackSelection(list)
	}, 400, 100)
	if err := tt.Click("title-selected"); err != nil {
		t.Fatalf("select and focus row: %v", err)
	}

	selection := themes.color("Selection", true)
	background := themes.color("PageBackground", true)
	expected := compositeSelectionColor(selection, background)
	if got := tt.Image().RGBAAt(200, 20); colorChannelDistance(got, expected) > 3 {
		t.Fatalf("selection background = %#v, want composite %#v (selection %+v over %+v)", got, expected, selection, background)
	}
	primary := themes.color("Hyperlink", true)
	primaryRGBA := color.RGBA{R: primary.R, G: primary.G, B: primary.B, A: primary.A}
	if got := tt.Image().RGBAAt(200, 20); colorChannelDistance(got, primaryRGBA) <= 3 {
		t.Fatalf("selection background is identical to the artist color %#v", got)
	}

	title, _ := tt.Find("title-selected")
	brightTitlePixels := countPixelsMatching(tt.Image(), title, func(c color.RGBA) bool {
		return c.R > 200 && c.G > 200 && c.B > 200
	})
	if brightTitlePixels == 0 {
		t.Fatal("selected title does not use the normal bright theme text color")
	}
	artist, _ := tt.Find("artist-selected")
	artistPixels := countPixelsMatching(tt.Image(), artist, func(c color.RGBA) bool {
		return colorChannelDistance(c, primaryRGBA) <= 12
	})
	if artistPixels == 0 {
		t.Fatal("artist link did not keep its hyperlink color")
	}
}
