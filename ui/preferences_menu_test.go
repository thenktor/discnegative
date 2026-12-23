package ui

import (
	"slices"
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
	"github.com/thenktor/discnegative/res"
)

func TestPreferencesButtonOpensMenuInsteadOfNavigating(t *testing.T) {
	m := newPageStateTestModel()
	m.extras.libraries.Set([]mediaprovider.Library{{ID: "main", Name: "Main Library"}})
	m.extras.selectedLibrary.Set("main")
	tt := mygoUI.NewTester(m.toolbar, 1200, 250)

	if tt.HasText("Select Library") {
		t.Fatal("library selection is visible directly in the top bar before opening the menu")
	}
	if err := tt.Click("Settings"); err != nil {
		t.Fatalf("open preferences menu: %v", err)
	}
	if m.route.Peek() == routeSettings {
		t.Fatal("preferences button navigated directly instead of opening a menu")
	}
	for _, label := range []string{"Log Out", "Switch Servers", "Select Library", "Rescan Library", "Check for Updates", "Settings…", "About " + res.DisplayName + "…"} {
		if !slices.Contains(tt.Menu(), label) {
			t.Errorf("preferences menu item %q is missing from %v", label, tt.Menu())
		}
	}

	var submenu []string
	for _, item := range tt.SystemMenu().Items {
		if item.Label == "Select Library" && item.Submenu != nil {
			for _, sub := range item.Submenu.Items {
				submenu = append(submenu, sub.Label)
			}
		}
	}
	for _, label := range []string{"All Libraries", "Main Library"} {
		if !slices.Contains(submenu, label) {
			t.Errorf("library submenu item %q is missing from %v", label, submenu)
		}
	}
}
