package ui

import (
	"slices"
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func TestFilteredGenresSearchSortAndPageState(t *testing.T) {
	m := newPageStateTestModel()
	m.genres.Set([]*mediaprovider.Genre{
		{Name: "Zeta", AlbumCount: 2, TrackCount: 10},
		{Name: "Alpha", AlbumCount: 5, TrackCount: 1},
		{Name: "Beta", AlbumCount: -1, TrackCount: -1},
	})
	m.extras.pageQuery.Set("alpha")
	if got := m.filteredGenres()(); len(got) != 1 || got[0].Name != "Alpha" {
		t.Fatalf("genre search returned %+v", got)
	}

	m.extras.pageQuery.Set("")
	m.extras.genreSort.Set("Name (A-Z)")
	got := m.filteredGenres()()
	if got[0].Name != "Alpha" || got[1].Name != "Beta" || got[2].Name != "Zeta" {
		t.Fatalf("name sort returned %+v", got)
	}
	m.extras.genreSort.Set("Album count (descending)")
	got = m.filteredGenres()()
	if got[0].Name != "Alpha" || got[1].Name != "Zeta" || got[2].Name != "Beta" {
		t.Fatalf("album count sort returned %+v", got)
	}
	m.extras.genreSort.Set("Track count (ascending)")
	got = m.filteredGenres()()
	if got[0].Name != "Beta" || got[1].Name != "Alpha" || got[2].Name != "Zeta" {
		t.Fatalf("track count sort returned %+v", got)
	}

	m.route.Set(routeGenres)
	m.rememberPageControls(routeGenres)
	state := m.pageState(routeGenres)
	if state.genreSort != "Track count (ascending)" {
		t.Fatalf("genre sort was not saved in page state: %q", state.genreSort)
	}
	m.extras.genreSort.Set("")
	m.applyPageState(state)
	if m.extras.genreSort.Peek() != "Track count (ascending)" {
		t.Fatal("genre sort was not restored from page state")
	}
	if formatOptionalCount(-1) != "" || formatOptionalCount(3) != "3" {
		t.Fatal("optional genre counts are formatted incorrectly")
	}
}

func TestFilteredRadiosAndSearchResults(t *testing.T) {
	m := newPageStateTestModel()
	m.radios.Set([]*mediaprovider.RadioStation{{ID: "jazz", StationName: "Jazz Radio"}, {ID: "rock", StationName: "Rock Radio"}})
	m.extras.pageQuery.Set("jazz")
	if got := m.filteredRadios()(); len(got) != 1 || got[0].ID != "jazz" {
		t.Fatalf("radio search returned %+v", got)
	}

	m.results.Set([]*mediaprovider.SearchResult{
		{ID: "one", Name: "Alpha", ArtistName: "First"},
		{ID: "two", Name: "Beta", ArtistName: "Second"},
	})
	m.extras.pageQuery.Set("second")
	if got := m.filteredSearchResults()(); len(got) != 1 || got[0].ID != "two" {
		t.Fatalf("search result artist filter returned %+v", got)
	}
	m.extras.pageQuery.Set("alpha")
	if got := m.filteredSearchResults()(); len(got) != 1 || got[0].ID != "one" {
		t.Fatalf("search result name filter returned %+v", got)
	}
}

func TestLocalPageSearchDoesNotStartReloadTimer(t *testing.T) {
	for _, route := range []string{routeGenres, routeRadios, routePlaylists, routeSearch} {
		t.Run(route, func(t *testing.T) {
			m := newPageStateTestModel()
			m.route.Set(route)
			m.pageState(route).loaded = true
			m.extras.pageQuery.Set("query")
			m.pageSearchChanged(route)
			if m.extras.pageSearchTimer != nil {
				t.Fatal("local page search started a reload timer")
			}
			if m.pageState(route).searchBase == nil {
				t.Fatal("local page search did not retain its base snapshot")
			}
		})
	}
}

func TestVisibleGenreSelection(t *testing.T) {
	m := newPageStateTestModel()
	m.genres.Set([]*mediaprovider.Genre{{Name: "Rock"}, {Name: "Jazz"}, {Name: "Blues"}})
	m.extras.filterGenres.Set([]string{"Jazz"})
	m.extras.filterGenreQuery.Set("rock")
	m.setVisibleGenres(true)
	if got := m.extras.filterGenres.Peek(); !slices.Contains(got, "Rock") || !slices.Contains(got, "Jazz") || slices.Contains(got, "Blues") {
		t.Fatalf("select visible genres produced %v", got)
	}
	m.setVisibleGenres(false)
	if got := m.extras.filterGenres.Peek(); len(got) != 1 || got[0] != "Jazz" {
		t.Fatalf("unselect visible genres produced %v", got)
	}
	m.setGenreSelected("Blues", true)
	m.setGenreSelected("Jazz", false)
	if got := m.extras.filterGenres.Peek(); len(got) != 1 || got[0] != "Blues" {
		t.Fatalf("individual genre selection produced %v", got)
	}
}

func TestAlbumFilterOptionsUseMultipleGenres(t *testing.T) {
	m := newPageStateTestModel()
	m.route.Set(routeAlbums)
	m.extras.filterGenres.Set([]string{"Rock", "Jazz"})
	options := m.albumFilterOptions()
	if len(options.Genres) != 2 || options.Genres[0] != "Rock" || options.Genres[1] != "Jazz" {
		t.Fatalf("album filter genres = %v", options.Genres)
	}
}

func TestGenreFilterDialogMultiSelect(t *testing.T) {
	m := newPageStateTestModel()
	m.route.Set(routeAlbums)
	m.extras.filterOpen = mygoUI.NewSignal(true)
	m.genres.Set([]*mediaprovider.Genre{{Name: "Rock"}, {Name: "Jazz"}, {Name: "Blues"}})
	tt := mygoUI.NewTester(m.filterDialog, 500, 650)

	if err := tt.Click("Rock"); err != nil {
		t.Fatalf("select Rock checkbox: %v", err)
	}
	if !slices.Contains(m.extras.filterGenres.Peek(), "Rock") {
		t.Fatal("clicking a genre checkbox did not select it")
	}
	if err := tt.Click("Select all"); err != nil {
		t.Fatalf("select all genres: %v", err)
	}
	if got := len(m.extras.filterGenres.Peek()); got != 3 {
		t.Fatalf("select all selected %d genres, want 3", got)
	}

	m.extras.filterGenreQuery.Set("rock")
	tt.Frame()
	if err := tt.Click("Unselect all"); err != nil {
		t.Fatalf("unselect visible genres: %v", err)
	}
	got := m.extras.filterGenres.Peek()
	if slices.Contains(got, "Rock") || !slices.Contains(got, "Jazz") || !slices.Contains(got, "Blues") {
		t.Fatalf("unselect visible left %v", got)
	}
}
