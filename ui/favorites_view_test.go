package ui

import (
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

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
			if !tt.HasText(test.empty) {
				t.Fatal("filtered empty message is missing")
			}
			if tt.HasText(test.itemText) {
				t.Fatal("unfiltered content remained visible after filtering to zero results")
			}
			tt.Close()
		})
	}
}
