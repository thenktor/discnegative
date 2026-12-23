package ui

import (
	"slices"
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
)

func TestSortMenuUsesIconButton(t *testing.T) {
	m := newPageStateTestModel()
	tt := mygoUI.NewTester(func() {
		mygoUI.Row().Children(func() {
			m.sortMenu("Sort", []string{"Name (A-Z)"}, m.extras.albumSort, func(string) {})
		})
	}, 200, 100)
	button, ok := tt.AccessNamed("Sort")
	if !ok {
		t.Fatal("sort button with accessible label is missing")
	}
	if button.Bounds.W != 26 || button.Bounds.H != 26 {
		t.Fatalf("sort icon button size = %vx%v, want 26x26", button.Bounds.W, button.Bounds.H)
	}
	if _, ok := tt.AccessByRole(mygoUI.RoleText, "Sort"); ok {
		t.Fatal("sort button still renders a visible text label")
	}
	colors := make(map[[4]uint8]struct{})
	for y := int(button.Bounds.Y); y < int(button.Bounds.Y+button.Bounds.H+0.999); y++ {
		for x := int(button.Bounds.X); x < int(button.Bounds.X+button.Bounds.W+0.999); x++ {
			pixel := tt.Image().RGBAAt(x, y)
			colors[[4]uint8{pixel.R, pixel.G, pixel.B, pixel.A}] = struct{}{}
		}
	}
	if len(colors) < 2 {
		t.Fatal("sort button has no visible icon pixels")
	}
	if err := tt.Click("Sort"); err != nil {
		t.Fatalf("open sort menu: %v", err)
	}
	if !slices.Contains(tt.Menu(), "Name (A-Z)") {
		t.Fatalf("sort menu options are missing: %v", tt.Menu())
	}
}
