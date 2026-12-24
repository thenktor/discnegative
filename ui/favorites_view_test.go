package ui

import (
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func TestFavoritesUsesRealTabs(t *testing.T) {
	m := newTrackListTestModel(routeFavorites)
	m.loadRouteFunc = func(string) {}
	saveCalls := 0
	m.saveConfigFile = func() { saveCalls++ }
	tt := mygoUI.NewTester(func() { m.routeContent(routeFavorites) }, 700, 500)
	for _, label := range []string{"Albums", "Artists", "Tracks"} {
		if _, ok := tt.AccessByRole(mygoUI.RoleTab, label); !ok {
			t.Errorf("tab %q is missing", label)
		}
		if _, ok := tt.AccessByRole(mygoUI.RoleLink, label); ok {
			t.Errorf("tab %q is implemented as a link", label)
		}
		if _, ok := tt.AccessByRole(mygoUI.RoleRadio, label); ok {
			t.Errorf("tab %q is still a segmented radio control", label)
		}
	}
	if _, ok := tt.AccessByRole(mygoUI.RoleTabPanel, ""); !ok {
		t.Fatal("tab panel is missing")
	}
	tabList, ok := tt.AccessByRole(mygoUI.RoleTabList, "")
	if !ok {
		t.Fatal("tab list is missing")
	}
	if tabList.Bounds.W >= 699 {
		t.Fatalf("tabs still fill the window width: %+v", tabList.Bounds)
	}
	if !tt.Checked("Albums") || !tt.HasText("No albums found") {
		t.Fatal("albums tab is not initially selected with its panel")
	}

	if err := tt.Click("Artists"); err != nil {
		t.Fatalf("select artists tab: %v", err)
	}
	if m.detailTab.Peek() != 1 || !tt.Checked("Artists") || !tt.HasText("No artists found") {
		t.Fatal("artists tab did not select its panel")
	}
	if m.App.Config.FavoritesPage.InitialView != "Artists" || saveCalls != 1 {
		t.Fatalf("artists tab was not remembered once: view=%q saves=%d", m.App.Config.FavoritesPage.InitialView, saveCalls)
	}

	if err := tt.Click("Tracks"); err != nil {
		t.Fatalf("select tracks tab: %v", err)
	}
	if m.detailTab.Peek() != 2 || !tt.Checked("Tracks") || !tt.HasText("No tracks found") {
		t.Fatal("tracks tab did not select its panel")
	}
	if m.App.Config.FavoritesPage.InitialView != "Songs" || saveCalls != 2 {
		t.Fatalf("tracks tab was not remembered once: view=%q saves=%d", m.App.Config.FavoritesPage.InitialView, saveCalls)
	}

	if err := tt.Click("Albums"); err != nil {
		t.Fatalf("select albums tab: %v", err)
	}
	if m.detailTab.Peek() != 0 || !tt.Checked("Albums") || !tt.HasText("No albums found") {
		t.Fatal("albums tab did not restore its panel")
	}
	if m.App.Config.FavoritesPage.InitialView != "Albums" || saveCalls != 3 {
		t.Fatalf("albums tab was not remembered once: view=%q saves=%d", m.App.Config.FavoritesPage.InitialView, saveCalls)
	}
}

func TestFavoritesPanelsLoadingEmptyAndContentStates(t *testing.T) {
	for _, test := range []struct {
		name     string
		tab      int
		empty    string
		itemText string
		setItems func(*Model)
	}{
		{
			name: "albums", tab: 0, empty: "Keine Alben gefunden", itemText: "Favorite Album",
			setItems: func(m *Model) { m.albums.Set([]*mediaprovider.Album{{ID: "album", Name: "Favorite Album"}}) },
		},
		{
			name: "artists", tab: 1, empty: "Keine Künstler gefunden", itemText: "Favorite Artist",
			setItems: func(m *Model) { m.artists.Set([]*mediaprovider.Artist{{ID: "artist", Name: "Favorite Artist"}}) },
		},
		{
			name: "tracks", tab: 2, empty: "Keine Titel gefunden", itemText: "Favorite Track",
			setItems: func(m *Model) { m.tracks.Set([]*mediaprovider.Track{{ID: "track", Title: "Favorite Track"}}) },
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			m := newTrackListTestModel(routeFavorites)
			m.tr = newTranslator("de")
			m.detailTab.Set(test.tab)
			m.loading.Set(true)
			tt := mygoUI.NewTester(func() { m.routeContent(routeFavorites) }, 700, 500)
			if !tt.HasText("Wird geladen…") {
				t.Fatal("favorites loading text is missing")
			}
			if _, ok := tt.AccessByRole(mygoUI.RoleProgress, "Wird geladen"); !ok {
				t.Fatal("favorites spinner is missing")
			}
			if tt.HasText(test.empty) {
				t.Fatal("empty message is visible while loading")
			}

			m.loading.Set(false)
			tt.Frame()
			if !tt.HasText(test.empty) {
				t.Fatalf("empty message %q is missing", test.empty)
			}
			if tt.HasText("Wird geladen…") {
				t.Fatal("loading text remained after loading finished")
			}
			icon, ok := tt.Find("favorites-empty-icon")
			if !ok || icon.W != 20 || icon.H != 20 {
				t.Fatalf("empty-state info icon = %+v, %v; want 20x20", icon, ok)
			}

			test.setItems(m)
			m.loading.Set(true)
			tt.Frame()
			if tt.HasText("Wird geladen…") {
				t.Fatal("spinner replaced existing content during append loading")
			}
			if !tt.HasText(test.itemText) {
				t.Fatal("existing content disappeared during append loading")
			}
			if tt.HasText(test.empty) {
				t.Fatal("empty message appeared despite existing content")
			}

			m.loading.Set(false)
			m.extras.pageQuery.Set("no-match")
			tt.Frame()
			if test.tab == 0 {
				if !tt.HasText(test.itemText) {
					t.Fatal("favorite albums were locally prefiltered while server search was pending")
				}
				if tt.HasText(test.empty) {
					t.Fatal("favorite albums showed an empty message before the server answered")
				}
			} else {
				if !tt.HasText(test.empty) {
					t.Fatal("filtered empty message is missing")
				}
				if tt.HasText(test.itemText) {
					t.Fatal("unfiltered content remained visible after filtering to zero results")
				}
			}
			tt.Close()
		})
	}
}
