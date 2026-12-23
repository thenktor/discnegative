package ui

import (
	"slices"
	"testing"
	"time"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func newTrackListTestModel(route string) *Model {
	m := newPageStateTestModel()
	m.route = mygoUI.NewSignal(route)
	m.nowPlaying = mygoUI.NewSignalFunc[mediaprovider.MediaItem](nil, nil)
	m.nowCoverID = mygoUI.NewSignal("")
	m.App.ServerManager.Server = ratingProvider{}
	m.selectedTrack = mygoUI.NewSignal("")
	m.extras.columns = mygoUI.NewSignalFunc(append([]string(nil), availableColumns...), nil)
	m.extras.settingsDisableFavorites = mygoUI.NewSignal(false)
	m.extras.settingsDisableRatings = mygoUI.NewSignal(false)
	m.extras.settingsRoundedCorners = mygoUI.NewSignal(false)
	m.covers = make(map[string]*coverImage)
	m.coverVersion = mygoUI.NewSignal(0)
	m.themes = newThemeManager(m.App)
	m.themes.rebuild()
	return m
}

func TestTrackListWidthCompactAndExpanded(t *testing.T) {
	m := newTrackListTestModel(routeTracks)
	m.extras.columns.Set([]string{"Artist", "Album"})
	if got := m.trackListWidth(); got != 542 {
		t.Fatalf("expanded width = %v, want 542", got)
	}
	m.route.Set("artist:1")
	if got := m.trackListWidth(); got != 542 {
		t.Fatalf("artist expanded width = %v, want 542", got)
	}
	m.route.Set(routeFavorites)
	if got := m.trackListWidth(); got != 542 {
		t.Fatalf("favorites expanded width = %v, want 542", got)
	}
	m.route.Set("album:1")
	if got := m.trackListWidth(); got != 670 {
		t.Fatalf("compact width = %v, want 670", got)
	}
}

func fullTracklistTestTrack() *mediaprovider.Track {
	return &mediaprovider.Track{
		ID: "track", Title: "Song", TrackNumber: 2, DiscNumber: 1,
		ArtistNames: []string{"Artist"}, ArtistIDs: []string{"artist"},
		Album: "Album", AlbumID: "album", AlbumArtistNames: []string{"Album Artist"}, AlbumArtistIDs: []string{"album-artist"},
		ComposerNames: []string{"Composer"}, ComposerIDs: []string{"composer"}, Genres: []string{"Rock"},
		Duration: 65 * time.Second, Year: 2024, Favorite: true, Rating: 3, PlayCount: 7,
		LastPlayed: time.Now().Add(-2 * time.Hour), Comment: "Line1\nLine2", BPM: 120,
		BitRate: 320, Size: 1000, Extension: "flac",
		DateAdded: time.Date(2024, time.January, 2, 12, 0, 0, 0, time.Local),
		FilePath:  "/music/song.flac",
	}
}

func TestTrackListRendersColumnsAndDirectControls(t *testing.T) {
	m := newTrackListTestModel(routeTracks)
	track := fullTracklistTestTrack()
	m.tracks.Set([]*mediaprovider.Track{track})
	m.nowPlaying.Set(track)
	tt := mygoUI.NewTester(func() { m.trackList(m.tracks) }, 4000, 500)

	for _, label := range []string{
		"Title / Artist", "Album artist", "Composer", "Genre", "Year", "Last played",
		"Comment", "BPM", "Bit rate", "Size", "File type", "Date added", "File path",
		"Album Artist", "Rock", "2024", "2 hours ago", "Line1 Line2", "120", "320", "1000 B", "flac", "/music/song.flac",
	} {
		if !tt.HasText(label) {
			t.Errorf("track list is missing %q", label)
		}
	}
	if !tt.HasText(m.formatTrackDate(track.DateAdded)) {
		t.Error("formatted DateAdded value is missing")
	}
	for _, label := range []string{"Favorite", "Set rating 1", "Set rating 5", "Play"} {
		if _, ok := tt.Find(label); !ok {
			t.Errorf("direct track control %q is missing", label)
		}
	}
}

func TestTrackListScrollsHorizontallyWithManyColumns(t *testing.T) {
	m := newTrackListTestModel(routeTracks)
	m.tracks.Set([]*mediaprovider.Track{fullTracklistTestTrack()})
	tt := mygoUI.NewTester(func() { m.trackList(m.tracks) }, 400, 300)
	tt.Scroll(mygoUI.Point{X: 100, Y: 100}, 300, 0)
	tt.Frame()
	if got := m.extras.trackListElement.ScrollX(); got <= 0 {
		t.Fatalf("track list did not scroll horizontally: %v", got)
	}
}

func TestRatingValueForClick(t *testing.T) {
	if got := ratingValueForClick(3, 3); got != 0 {
		t.Fatalf("clicking the current rating = %d, want 0", got)
	}
	if got := ratingValueForClick(3, 4); got != 4 {
		t.Fatalf("clicking a new rating = %d, want 4", got)
	}
}

func TestTrackSortingNewFields(t *testing.T) {
	old := time.Date(2020, time.January, 1, 0, 0, 0, 0, time.UTC)
	recent := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
	a := &mediaprovider.Track{
		Title: "A", Album: "A", AlbumArtistNames: []string{"Alpha"}, ComposerNames: []string{"Zulu"},
		Genres: []string{"Rock"}, Year: 2020, LastPlayed: old, Comment: "Alpha", BPM: 90,
		BitRate: 100, Size: 100, Extension: "flac", DateAdded: old, FilePath: "/a",
		Rating: 1, PlayCount: 1, DiscNumber: 1, TrackNumber: 1,
	}
	b := &mediaprovider.Track{
		Title: "B", Album: "B", AlbumArtistNames: []string{"Zulu"}, ComposerNames: []string{"Alpha"},
		Genres: []string{"Jazz"}, Year: 2024, LastPlayed: recent, Comment: "Zulu", BPM: 120,
		BitRate: 200, Size: 200, Extension: "mp3", DateAdded: recent, FilePath: "/z",
		Favorite: true, Rating: 5, PlayCount: 5, DiscNumber: 2, TrackNumber: 1,
	}
	for _, test := range []struct {
		name  string
		order string
		a     *mediaprovider.Track
		b     *mediaprovider.Track
		want  bool
	}{
		{name: "album artist", order: "Album artist (A-Z)", a: a, b: b, want: true},
		{name: "composer", order: "Composer (Z-A)", a: a, b: b, want: true},
		{name: "genre", order: "Genre (Z-A)", a: a, b: b, want: true},
		{name: "year", order: "Year (ascending)", a: a, b: b, want: true},
		{name: "last played", order: "Last played (oldest)", a: a, b: b, want: true},
		{name: "comment", order: "Comment (A-Z)", a: a, b: b, want: true},
		{name: "bpm", order: "BPM (ascending)", a: a, b: b, want: true},
		{name: "bitrate", order: "Bitrate (ascending)", a: a, b: b, want: true},
		{name: "size", order: "Size (ascending)", a: a, b: b, want: true},
		{name: "file type", order: "File type (A-Z)", a: a, b: b, want: true},
		{name: "date added", order: "Date added (ascending)", a: a, b: b, want: true},
		{name: "path", order: "Path (A-Z)", a: a, b: b, want: true},
		{name: "favorite", order: "Favorite (ascending)", a: a, b: b, want: true},
		{name: "rating", order: "Rating (ascending)", a: a, b: b, want: true},
		{name: "plays", order: "Play count (ascending)", a: a, b: b, want: true},
		{name: "track number", order: "Track number", a: a, b: b, want: true},
		{name: "track number descending", order: "Track number (descending)", a: b, b: a, want: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := lessTrack(test.a, test.b, test.order); got != test.want {
				t.Fatalf("lessTrack(%s) = %v, want %v", test.order, got, test.want)
			}
		})
	}
}

func TestTranslatorPluralForms(t *testing.T) {
	tr := newTranslator("en")
	if got := tr.LPlural("x_minutes_ago", 1, map[string]string{"minutes": "1"}); got != "a minute ago" {
		t.Fatalf("singular plural form = %q", got)
	}
	if got := tr.LPlural("x_minutes_ago", 2, map[string]string{"minutes": "2"}); got != "2 minutes ago" {
		t.Fatalf("plural form = %q", got)
	}
	if got := tr.LPlural("{{.trackCount}} tracks", 1, map[string]string{"trackCount": "1"}); got != "1 track" {
		t.Fatalf("track singular = %q", got)
	}
	if got := tr.LPlural("{{.trackCount}} tracks", 2, map[string]string{"trackCount": "2"}); got != "2 tracks" {
		t.Fatalf("track plural = %q", got)
	}
}

func TestTrackListHeaderMatchesViewportAndCells(t *testing.T) {
	m := newTrackListTestModel(routeTracks)
	m.extras.columns.Set([]string{"Album", "Time", "Favorite", "Plays"})
	track := fullTracklistTestTrack()
	track.Album = "Record"
	m.tracks.Set([]*mediaprovider.Track{track})
	tt := mygoUI.NewTester(func() { m.trackList(m.tracks) }, 1200, 400)
	for range 2 {
		tt.Frame()
	}

	header, ok := tt.Find("track-header")
	if !ok {
		t.Fatal("track header is missing")
	}
	listWidth := m.extras.trackListElement.LayoutBounds().W - contentScrollbarReserve
	if diff := header.W - listWidth; diff < -1 || diff > 1 {
		t.Fatalf("header width = %v, list width = %v", header.W, listWidth)
	}
	for _, pair := range []struct{ header, row string }{
		{header: "Album", row: "Record"},
		{header: "Time", row: "1:05"},
		{header: "Fav.", row: "Favorite"},
		{header: "Plays", row: "7"},
	} {
		headerCell, ok := tt.Find(pair.header)
		if !ok {
			t.Errorf("header cell %q is missing", pair.header)
			continue
		}
		rowCell, ok := tt.Find(pair.row)
		if !ok {
			t.Errorf("row cell %q is missing", pair.row)
			continue
		}
		if diff := headerCell.X - rowCell.X; diff < -1 || diff > 1 {
			t.Errorf("%s header x = %v, row x = %v", pair.header, headerCell.X, rowCell.X)
		}
	}
}

func TestTrackListHeaderScrollsWithRows(t *testing.T) {
	m := newTrackListTestModel(routeTracks)
	track := fullTracklistTestTrack()
	track.Album = "Record"
	m.tracks.Set([]*mediaprovider.Track{track})
	tt := mygoUI.NewTester(func() { m.trackList(m.tracks) }, 400, 300)
	for range 2 {
		tt.Frame()
	}
	headerBefore, _ := tt.Find("Album")
	rowBefore, _ := tt.Find("Record")
	tt.Scroll(mygoUI.Point{X: 100, Y: 100}, 300, 0)
	tt.Frame()
	headerAfter, _ := tt.Find("Album")
	rowAfter, _ := tt.Find("Record")
	headerDelta := headerBefore.X - headerAfter.X
	rowDelta := rowBefore.X - rowAfter.X
	if diff := headerDelta - rowDelta; diff < -1 || diff > 1 {
		t.Fatalf("header scrolled %v, rows scrolled %v", headerDelta, rowDelta)
	}
	header, _ := tt.Find("track-header")
	wantWidth := max(m.trackListWidth(), float64(m.extras.trackListElement.LayoutBounds().W-contentScrollbarReserve))
	if diff := header.W - float32(wantWidth); diff < -1 || diff > 1 {
		t.Fatalf("header width = %v, want %v", header.W, wantWidth)
	}
}

func TestTrackHeaderSortIconOnlyWhereNeeded(t *testing.T) {
	for _, test := range []struct {
		route    string
		wantSort bool
	}{
		{route: routeTracks, wantSort: false},
		{route: "artist:1", wantSort: false},
		{route: "album:1", wantSort: true},
		{route: "playlist:1", wantSort: true},
		{route: routeFavorites, wantSort: false},
	} {
		m := newTrackListTestModel(test.route)
		m.tracks.Set([]*mediaprovider.Track{fullTracklistTestTrack()})
		tt := mygoUI.NewTester(func() { m.trackList(m.tracks) }, 1000, 300)
		_, found := tt.Find("Sort")
		if found != test.wantSort {
			t.Errorf("route %q: track-header sort icon present = %v, want %v", test.route, found, test.wantSort)
		}
		tt.Close()
	}
}

func TestTrackListColumnsAreConfigurable(t *testing.T) {
	m := newTrackListTestModel("album:1")
	m.extras.columnsOpen = mygoUI.NewSignal(false)
	m.extras.columns.Set([]string{"Artist", "Album"})
	saveCalls := 0
	m.saveConfigFile = func() { saveCalls++ }
	m.tracks.Set([]*mediaprovider.Track{fullTracklistTestTrack()})
	tt := mygoUI.NewTester(func() {
		m.trackList(m.tracks)
		m.columnsDialog()
	}, 1000, 600)

	if err := tt.Click("Sort"); err != nil {
		t.Fatalf("open track sort menu: %v", err)
	}
	if !slices.Contains(tt.Menu(), "Columns") {
		t.Fatal("track header menu has no Columns item")
	}
	if err := tt.ChooseMenuItem("Columns"); err != nil {
		t.Fatalf("open columns dialog: %v", err)
	}
	if !m.extras.columnsOpen.Peek() {
		t.Fatal("columns dialog did not open")
	}
	if err := tt.Click("Album artist"); err != nil {
		t.Fatalf("toggle Album artist column: %v", err)
	}
	if !slices.Contains(m.extras.columns.Peek(), "AlbumArtist") || saveCalls != 1 {
		t.Fatalf("AlbumArtist was not enabled and saved: columns=%v calls=%d", m.extras.columns.Peek(), saveCalls)
	}
	if err := tt.Click("Close"); err != nil {
		t.Fatalf("close columns dialog: %v", err)
	}
	if !tt.HasText("Album artist") || !tt.HasText("Album Artist") {
		t.Fatal("enabled column did not appear in the track header and row")
	}

	m.extras.columnsOpen.Set(true)
	tt.Frame()
	if err := tt.Click("Album artist"); err != nil {
		t.Fatalf("toggle Album artist column off: %v", err)
	}
	if slices.Contains(m.extras.columns.Peek(), "AlbumArtist") || saveCalls != 2 {
		t.Fatalf("AlbumArtist was not disabled and saved: columns=%v calls=%d", m.extras.columns.Peek(), saveCalls)
	}
	if err := tt.Click("Close"); err != nil {
		t.Fatalf("close columns dialog again: %v", err)
	}
	if tt.HasText("Album artist") || tt.HasText("Album Artist") {
		t.Fatal("disabled column is still visible in the track header or row")
	}
}

func TestEveryOptionalColumnTogglesRenderedVisibility(t *testing.T) {
	for _, name := range availableColumns {
		t.Run(name, func(t *testing.T) {
			m := newTrackListTestModel("album:1")
			m.extras.columns.Set([]string{})
			m.saveConfigFile = func() {}
			m.tracks.Set([]*mediaprovider.Track{{ID: "track", Title: "Song"}})
			tt := mygoUI.NewTester(func() { m.trackList(m.tracks) }, 2500, 300)
			label := m.trackColumnLabel(name)
			if tt.HasText(label) {
				t.Fatalf("column %q is visible before being enabled", label)
			}
			m.toggleColumn(name)
			tt.Frame()
			if !tt.HasText(label) {
				t.Fatalf("column %q did not appear after being enabled", label)
			}
			m.toggleColumn(name)
			tt.Frame()
			if tt.HasText(label) {
				t.Fatalf("column %q is still visible after being disabled", label)
			}
		})
	}
}

func TestColumnsDialogDisablesUnavailableFeatures(t *testing.T) {
	m := newTrackListTestModel(routeTracks)
	m.extras.columnsOpen = mygoUI.NewSignal(true)
	m.extras.settingsDisableFavorites.Set(true)
	m.extras.settingsDisableRatings.Set(true)
	tt := mygoUI.NewTester(m.columnsDialog, 600, 700)
	for _, label := range []string{"Fav.", "Rating", "Artist"} {
		info, ok := tt.AccessNamed(label)
		if !ok || !info.Disabled {
			t.Errorf("unavailable column %q is not disabled", label)
		}
	}
	if info, ok := tt.AccessNamed("Artist"); !ok || info.Description != "Title / Artist" {
		t.Errorf("expanded Artist reason = %q, want Title / Artist", info.Description)
	}
	if info, ok := tt.AccessNamed("Album artist"); !ok || info.Disabled {
		t.Error("available Album artist column is disabled")
	}

	m.route.Set("album:1")
	tt.Frame()
	if info, ok := tt.AccessNamed("Artist"); !ok || info.Disabled {
		t.Error("compact Artist column did not become available")
	}
}

func TestTrackSortOptionsCoverEveryColumn(t *testing.T) {
	for _, option := range []string{
		"Album artist (A-Z)", "Composer (A-Z)", "Genre (A-Z)", "Year (ascending)",
		"Last played (oldest)", "Comment (A-Z)", "BPM (ascending)", "Bitrate (ascending)",
		"Size (ascending)", "File type (A-Z)", "Date added (ascending)", "Path (A-Z)",
	} {
		found := false
		for _, candidate := range trackSortOptions {
			if candidate == option {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("track sort options do not contain %q", option)
		}
	}
}
