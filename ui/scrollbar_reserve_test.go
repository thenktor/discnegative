package ui

import (
	"fmt"
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func requireScrollbarReserve(t *testing.T, container, content mygoUI.Rect) {
	t.Helper()
	remaining := container.X + container.W - (content.X + content.W)
	if remaining < contentScrollbarReserve-1 {
		t.Fatalf("content reaches into the scrollbar: only %v DIP remain, want %v (container %+v content %+v)", remaining, contentScrollbarReserve, container, content)
	}
}

func TestCollectionContentReservesScrollbarSpace(t *testing.T) {
	t.Run("genre list", func(t *testing.T) {
		m := newTrackListTestModel(routeGenres)
		genres := make([]*mediaprovider.Genre, 20)
		for i := range genres {
			genres[i] = &mediaprovider.Genre{Name: fmt.Sprintf("Genre %02d", i)}
		}
		m.genres.Set(genres)
		tt := mygoUI.NewTester(m.genreList, 400, 200)
		list, ok := tt.AccessByRole(mygoUI.RoleList, "Genres")
		if !ok {
			t.Fatal("genre list is missing")
		}
		row, ok := tt.AccessByRole(mygoUI.RoleListItem, "Genre 00")
		if !ok {
			t.Fatal("first genre row is missing")
		}
		if list.Bounds.W != 400 {
			t.Fatalf("genre list outer width = %v, want 400", list.Bounds.W)
		}
		requireScrollbarReserve(t, list.Bounds, row.Bounds)
	})

	t.Run("album grid", func(t *testing.T) {
		m := newTrackListTestModel(routeAlbums)
		m.extras.cardSize.Set(100)
		albums := make([]*mediaprovider.Album, 20)
		for i := range albums {
			albums[i] = &mediaprovider.Album{ID: fmt.Sprintf("album-%02d", i), Name: fmt.Sprintf("Album %02d", i)}
		}
		m.albums.Set(albums)
		tt := mygoUI.NewTester(func() { m.albumGrid(m.albums) }, 500, 300)
		grid, ok := tt.AccessByRole(mygoUI.RoleList, "Albums")
		if !ok {
			t.Fatal("album grid is missing")
		}
		cell, ok := tt.AccessByRole(mygoUI.RoleListItem, "Album 00")
		if !ok {
			t.Fatal("first album cell is missing")
		}
		if grid.Bounds.W != 500 {
			t.Fatalf("album grid outer width = %v, want 500", grid.Bounds.W)
		}
		requireScrollbarReserve(t, grid.Bounds, cell.Bounds)
	})

	t.Run("settings scroll view", func(t *testing.T) {
		m := newPageStateTestModel()
		tt := mygoUI.NewTester(func() {
			m.settingsPanel(func() {
				mygoUI.Column().Style(fillStyle).Children(func() {
					for i := 0; i < 20; i++ {
						mygoUI.Text(fmt.Sprintf("Settings row %02d", i)).Style(fillStyle)
					}
				})
			})
		}, 400, 150)
		scroll, ok := tt.Find("settings-scroll")
		if !ok {
			t.Fatal("settings scroll view is missing")
		}
		text, ok := tt.AccessByRole(mygoUI.RoleText, "Settings row 00")
		if !ok {
			t.Fatal("first settings row is missing")
		}
		if scroll.W != 400 {
			t.Fatalf("settings scroll outer width = %v, want 400", scroll.W)
		}
		requireScrollbarReserve(t, scroll, text.Bounds)
	})
}
