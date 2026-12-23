package ui

import (
	"image/color"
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

func TestAlbumFiltersActiveOptions(t *testing.T) {
	m := newPageStateTestModel()
	m.route.Set(routeAlbums)
	for _, test := range []struct {
		name     string
		genres   []string
		minYear  string
		maxYear  string
		favorite string
		want     bool
	}{
		{name: "empty", favorite: "all", want: false},
		{name: "genres", genres: []string{"Rock"}, favorite: "all", want: true},
		{name: "minimum year", minYear: "2000", favorite: "all", want: true},
		{name: "maximum year", maxYear: "2020", favorite: "all", want: true},
		{name: "invalid year", minYear: "invalid", favorite: "all", want: false},
		{name: "favorites", favorite: "favorite", want: true},
		{name: "not favorites", favorite: "unfavorite", want: true},
	} {
		m.extras.filterGenres.Set(test.genres)
		m.extras.filterMinYear.Set(test.minYear)
		m.extras.filterMaxYear.Set(test.maxYear)
		m.extras.filterFavorites.Set(test.favorite)
		if got := m.albumFiltersActive(); got != test.want {
			t.Errorf("%s: albumFiltersActive = %v, want %v", test.name, got, test.want)
		}
	}

	m.route.Set(routeFavorites)
	m.extras.filterGenres.Set(nil)
	m.extras.filterMinYear.Set("")
	m.extras.filterMaxYear.Set("")
	m.extras.filterFavorites.Set("all")
	if m.albumFiltersActive() {
		t.Fatal("the fixed favorites-only baseline marks the button as an active additional filter")
	}
	m.extras.filterGenres.Set([]string{"Rock"})
	if !m.albumFiltersActive() {
		t.Fatal("an additional genre filter is not active on favorites")
	}
}

func TestAlbumFilterButtonHighlightFollowsActiveFilters(t *testing.T) {
	m := newPageStateTestModel()
	m.route.Set(routeAlbums)
	m.extras.filterOpen = mygoUI.NewSignal(false)
	m.genres.Set([]*mediaprovider.Genre{{Name: "Rock"}})
	theme := mygoUI.LightTheme()
	tt := mygoUI.NewTester(func() {
		mygoUI.Current().SetTheme(theme)
		mygoUI.Row().Children(func() { m.albumFilterButton() })
	}, 300, 100)
	button, ok := tt.Find("Filter albums")
	if !ok {
		t.Fatal("album filter icon button is missing")
	}
	if button.W != 26 || button.H != 26 {
		t.Fatalf("album filter icon button size = %vx%v, want 26x26", button.W, button.H)
	}
	if _, ok := tt.AccessByRole(mygoUI.RoleText, "Filter albums"); ok {
		t.Fatal("album filter button still renders a visible text label")
	}
	requireVisibleIconPixels(t, tt, button)

	countColor := func(want color.RGBA) int {
		count := 0
		for y := int(button.Y); y < int(button.Y+button.H+0.999); y++ {
			for x := int(button.X); x < int(button.X+button.W+0.999); x++ {
				if tt.Image().RGBAAt(x, y) == want {
					count++
				}
			}
		}
		return count
	}
	inactive := color.RGBA{R: theme.Text.R, G: theme.Text.G, B: theme.Text.B, A: theme.Text.A}
	accent := color.RGBA{R: theme.Accent.R, G: theme.Accent.G, B: theme.Accent.B, A: theme.Accent.A}
	if countColor(inactive) == 0 || countColor(accent) != 0 {
		t.Fatal("inactive filter icon does not use the foreground color")
	}

	if err := tt.Click("Filter albums"); err != nil {
		t.Fatalf("open album filter dialog: %v", err)
	}
	tt.Frame()
	if !m.extras.filterOpen.Peek() {
		t.Fatal("filter icon button did not open the dialog")
	}
	if countColor(accent) != 0 {
		t.Fatal("opening the dialog alone activates the filter icon")
	}

	m.extras.filterOpen.Set(false)
	m.extras.filterGenres.Set([]string{"Rock"})
	tt.Frame()
	if countColor(accent) == 0 {
		t.Fatal("active filter icon is not tinted with the accent color")
	}
	background := tt.Image().RGBAAt(int(button.X+2), int(button.Y+button.H/2))
	if background == accent {
		t.Fatal("active filter uses an accent background instead of only tinting the icon")
	}

	m.extras.filterGenres.Set(nil)
	tt.Frame()
	if countColor(accent) != 0 || countColor(inactive) == 0 {
		t.Fatal("cleared filters did not restore the inactive icon color")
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
