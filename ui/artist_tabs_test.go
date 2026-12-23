package ui

import (
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
)

func TestArtistTrackTabsHaveColumnsButton(t *testing.T) {
	const route = "artist:1"
	m := newTrackListTestModel(route)
	m.saveConfigFile = func() {}
	m.extras.columnsOpen = mygoUI.NewSignal(false)
	tt := mygoUI.NewTester(func() { m.artistDetailView(route) }, 700, 400)
	if _, ok := tt.Find("Columns"); ok {
		t.Fatal("discography gained a duplicate direct Columns button")
	}

	for _, tab := range []string{"Top Tracks", "All Tracks"} {
		if err := tt.Click(tab); err != nil {
			t.Fatalf("select %s: %v", tab, err)
		}
		if _, ok := tt.Find("Columns"); !ok {
			t.Errorf("%s has no direct Columns button", tab)
			continue
		}
		m.extras.columnsOpen.Set(false)
		tt.Frame()
		if err := tt.Click("Columns"); err != nil {
			t.Fatalf("open Columns from %s: %v", tab, err)
		}
		if !m.extras.columnsOpen.Peek() {
			t.Errorf("Columns button on %s did not open the dialog", tab)
		}
	}
}

func TestArtistDetailUsesRealTabs(t *testing.T) {
	const route = "artist:1"
	m := newTrackListTestModel(route)
	saveCalls := 0
	m.saveConfigFile = func() { saveCalls++ }
	tt := mygoUI.NewTester(func() { m.artistDetailView(route) }, 700, 400)
	for _, label := range []string{"Discography", "Top Tracks", "All Tracks"} {
		if _, ok := tt.AccessByRole(mygoUI.RoleTab, label); !ok {
			t.Errorf("tab %q is missing", label)
		}
		if _, ok := tt.AccessByRole(mygoUI.RoleLink, label); ok {
			t.Errorf("tab %q is still implemented as a text link", label)
		}
	}
	if _, ok := tt.AccessByRole(mygoUI.RoleTabPanel, ""); !ok {
		t.Fatal("tab panel is missing")
	}
	if !tt.Checked("Discography") || !tt.HasText("No albums found") {
		t.Fatal("discography tab is not initially selected with its panel")
	}
	sort, ok := tt.Find("Sort")
	if !ok {
		t.Fatal("artist sort button is missing")
	}
	if difference := sort.X + sort.W - (700 - 12); difference < -1 || difference > 1 {
		t.Fatalf("artist sort button is not right-aligned: %+v", sort)
	}

	if err := tt.Click("Top Tracks"); err != nil {
		t.Fatalf("select top tracks tab: %v", err)
	}
	if m.detailTab.Peek() != 1 || !tt.Checked("Top Tracks") || !tt.HasText("No tracks found") {
		t.Fatal("top tracks tab did not select its panel")
	}
	if m.App.Config.ArtistPage.InitialView != "Top Tracks" || saveCalls != 1 {
		t.Fatalf("top tracks tab was not remembered once: view=%q saves=%d", m.App.Config.ArtistPage.InitialView, saveCalls)
	}

	if err := tt.Click("All Tracks"); err != nil {
		t.Fatalf("select all tracks tab: %v", err)
	}
	if m.detailTab.Peek() != 2 || !tt.Checked("All Tracks") {
		t.Fatal("all tracks tab did not become selected")
	}
	if m.App.Config.ArtistPage.InitialView != "All Tracks" || saveCalls != 2 {
		t.Fatalf("all tracks tab was not remembered once: view=%q saves=%d", m.App.Config.ArtistPage.InitialView, saveCalls)
	}

	if err := tt.Click("Discography"); err != nil {
		t.Fatalf("select discography tab: %v", err)
	}
	if m.detailTab.Peek() != 0 || !tt.Checked("Discography") || !tt.HasText("No albums found") {
		t.Fatal("discography tab did not restore its panel")
	}
	if m.App.Config.ArtistPage.InitialView != "Discography" || saveCalls != 3 {
		t.Fatalf("discography tab was not remembered once: view=%q saves=%d", m.App.Config.ArtistPage.InitialView, saveCalls)
	}
}
