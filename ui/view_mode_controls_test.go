package ui

import (
	"image/color"
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
)

func viewModeButtonPixel(tt *mygoUI.Tester, button mygoUI.AccessInfo) color.RGBA {
	return tt.Image().RGBAAt(int(button.Bounds.X+2), int(button.Bounds.Y+button.Bounds.H/2))
}

func TestViewModeButtonsUseIcons(t *testing.T) {
	m := newPageStateTestModel()
	m.route.Set(routeAlbums)
	m.extras.viewMode.Set("grid")
	tt := mygoUI.NewTester(func() {
		mygoUI.Current().SetTheme(mygoUI.LightTheme())
		mygoUI.Row().Children(func() { m.viewModeButtons() })
	}, 200, 100)
	grid, gridOK := tt.AccessNamed("Grid")
	list, listOK := tt.AccessNamed("List")
	if !gridOK || !listOK {
		t.Fatalf("view-mode buttons are missing: grid=%+v/%v list=%+v/%v", grid, gridOK, list, listOK)
	}
	for _, button := range []mygoUI.AccessInfo{grid, list} {
		if button.Bounds.W != 32 || button.Bounds.H != 32 {
			t.Errorf("view-mode icon button %q size = %vx%v, want 32x32", button.Name, button.Bounds.W, button.Bounds.H)
		}
		if _, ok := tt.AccessByRole(mygoUI.RoleText, button.Name); ok {
			t.Errorf("view-mode button %q still renders a visible text label", button.Name)
		}
		requireVisibleIconPixels(t, tt, button.Bounds)
	}

	if !tt.Checked("Grid") || tt.Checked("List") {
		t.Fatal("initial checked state does not match Grid view")
	}

	accent := mygoUI.LightTheme().Accent
	wantActive := color.RGBA{R: accent.R, G: accent.G, B: accent.B, A: accent.A}
	if got := viewModeButtonPixel(tt, grid); got != wantActive {
		t.Fatalf("selected Grid background = %+v, want accent %+v", got, wantActive)
	}
	if got := viewModeButtonPixel(tt, list); got == wantActive {
		t.Fatal("unselected List has the selected accent background")
	}

	if err := tt.Click("List"); err != nil {
		t.Fatalf("select List view: %v", err)
	}
	tt.Frame()
	if m.extras.viewMode.Peek() != "list" {
		t.Fatalf("view mode = %q, want list", m.extras.viewMode.Peek())
	}
	if !tt.Checked("List") || tt.Checked("Grid") {
		t.Fatal("checked state did not follow List view")
	}
	list, _ = tt.AccessNamed("List")
	grid, _ = tt.AccessNamed("Grid")
	if got := viewModeButtonPixel(tt, list); got != wantActive {
		t.Fatalf("selected List background = %+v, want accent %+v", got, wantActive)
	}
	if got := viewModeButtonPixel(tt, grid); got == wantActive {
		t.Fatal("Grid retained the selected accent background after choosing List")
	}
}
