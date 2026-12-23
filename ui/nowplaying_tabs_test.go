package ui

import (
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
)

func TestNowPlayingContentUsesRealTabs(t *testing.T) {
	m := newRightPanelTestModel(t)
	m.extras.settingsNowPlayingInitialView = mygoUI.NewSignal(m.App.Config.NowPlayingConfig.InitialView)
	saveCalls := 0
	m.saveConfigFile = func() { saveCalls++ }
	tt := mygoUI.NewTester(m.nowPlayingContentCard, 500, 400)
	for _, label := range []string{"Lyrics", "Related"} {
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
	if !tt.Checked("Lyrics") || !tt.HasText("Lyrics not available") {
		t.Fatal("lyrics tab is not initially selected with its panel")
	}

	if err := tt.Click("Related"); err != nil {
		t.Fatalf("select related tab: %v", err)
	}
	if m.detailTab.Peek() != 1 || !tt.Checked("Related") {
		t.Fatal("related tab did not become selected")
	}
	if m.App.Config.NowPlayingConfig.InitialView != "Related" || saveCalls != 1 {
		t.Fatalf("related tab was not remembered once: view=%q saves=%d", m.App.Config.NowPlayingConfig.InitialView, saveCalls)
	}

	if err := tt.Click("Lyrics"); err != nil {
		t.Fatalf("select lyrics tab: %v", err)
	}
	if m.detailTab.Peek() != 0 || !tt.Checked("Lyrics") || !tt.HasText("Lyrics not available") {
		t.Fatal("lyrics tab did not restore its panel")
	}
	if m.App.Config.NowPlayingConfig.InitialView != "Lyrics" || saveCalls != 2 {
		t.Fatalf("lyrics tab was not remembered once: view=%q saves=%d", m.App.Config.NowPlayingConfig.InitialView, saveCalls)
	}
}
