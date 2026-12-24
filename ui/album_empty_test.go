package ui

import (
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func TestAlbumEmptyStateIsHorizontalAndDoesNotRemainBehindItems(t *testing.T) {
	for _, mode := range []string{"grid", "list"} {
		t.Run(mode, func(t *testing.T) {
			m := newTrackListTestModel(routeAlbums)
			m.tr = newTranslator("de")
			m.extras.viewMode.Set(mode)
			m.extras.cardSize.Set(200)
			tt := mygoUI.NewTester(func() { m.albumCollection(m.albums) }, 700, 400)
			defer tt.Close()

			requireHorizontalEmptyMessage := func() {
				t.Helper()
				empty, ok := tt.Find("Keine Alben gefunden")
				if !ok {
					t.Fatal("album empty message is missing")
				}
				if empty.W < 150 || empty.H > 60 {
					t.Fatalf("album empty message is wrapped vertically: %+v", empty)
				}
				if empty.X < 0 || empty.Y < 0 || empty.X+empty.W > 700 || empty.Y+empty.H > 400 {
					t.Fatalf("album empty message lies outside the content: %+v", empty)
				}
			}
			requireHorizontalEmptyMessage()

			m.albums.Set([]*mediaprovider.Album{{ID: "album", Name: "Visible Album", ArtistNames: []string{"Artist"}}})
			tt.Frame()
			if tt.HasText("Keine Alben gefunden") {
				t.Fatal("empty message remained visible after albums arrived")
			}
			if !tt.HasText("Visible Album") {
				t.Fatal("album is not visible after loading")
			}

			m.loading.Set(true)
			tt.Frame()
			if !tt.HasText("Visible Album") {
				t.Fatal("existing album disappeared during append loading")
			}
			if tt.HasText("Keine Alben gefunden") {
				t.Fatal("empty message appeared during append loading")
			}

			m.albums.Set(nil)
			tt.Frame()
			if tt.HasText("Keine Alben gefunden") {
				t.Fatal("empty message is visible while the initial load is still running")
			}
			m.loading.Set(false)
			tt.Frame()
			requireHorizontalEmptyMessage()
		})
	}
}
