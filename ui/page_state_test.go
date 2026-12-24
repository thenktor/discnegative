package ui

import (
	"sync/atomic"
	"testing"
	"time"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

type sliceIterator[T any] struct {
	items []*T
	index int
}

func (i *sliceIterator[T]) Next() *T {
	if i.index >= len(i.items) {
		return nil
	}
	item := i.items[i.index]
	i.index++
	return item
}

type routeMockProvider struct {
	mediaprovider.MediaProvider
	albums         []*mediaprovider.Album
	searchResults  []*mediaprovider.Album
	favorites      mediaprovider.Favorites
	iterateCalls   atomic.Int32
	searchCalls    atomic.Int32
	favoritesCalls atomic.Int32
	lastFilter     atomic.Value
	clientDecides  bool
}

func (p *routeMockProvider) IterateAlbums(_ string, filter mediaprovider.AlbumFilter) mediaprovider.AlbumIterator {
	p.iterateCalls.Add(1)
	p.lastFilter.Store(filter.Options())
	return &sliceIterator[mediaprovider.Album]{items: p.albums}
}

func (p *routeMockProvider) SearchAlbums(_ string, filter mediaprovider.AlbumFilter) mediaprovider.AlbumIterator {
	p.searchCalls.Add(1)
	p.lastFilter.Store(filter.Options())
	items := p.searchResults
	if items == nil {
		items = p.albums
	}
	return &sliceIterator[mediaprovider.Album]{items: items}
}

func (p *routeMockProvider) GetFavorites() (mediaprovider.Favorites, error) {
	p.favoritesCalls.Add(1)
	return p.favorites, nil
}

func (p *routeMockProvider) ClientDecidesScrobble() bool {
	return p.clientDecides
}

func newPageStateTestModel() *Model {
	cfg := backend.DefaultConfig("test")
	cardSize := cfg.GridView.CardSize
	if cardSize <= 0 {
		cardSize = 200
	}
	discographySort := cfg.ArtistPage.DiscographySort
	if discographySort == "" {
		discographySort = "Year (descending)"
	}
	return &Model{
		App:            &backend.App{Config: cfg, ServerManager: &backend.ServerManager{}},
		tr:             newTranslator("en"),
		route:          mygoUI.NewSignal(routeAlbums),
		aboutOpen:      mygoUI.NewSignal(false),
		connected:      mygoUI.NewSignal(true),
		connecting:     mygoUI.NewSignal(false),
		loading:        mygoUI.NewSignal(false),
		status:         mygoUI.NewSignal(""),
		errorText:      mygoUI.NewSignal(""),
		loginOpen:      mygoUI.NewSignal(false),
		query:          mygoUI.NewSignal(""),
		detailTitle:    mygoUI.NewSignal(""),
		detailSubtitle: mygoUI.NewSignal(""),
		detailCoverID:  mygoUI.NewSignal(""),
		detailKind:     mygoUI.NewSignal(""),
		detailTab:      mygoUI.NewSignal(0),
		canBack:        mygoUI.NewSignal(false),
		canForward:     mygoUI.NewSignal(false),
		albums:         mygoUI.NewSignalFunc([]*mediaprovider.Album(nil), nil),
		artists:        mygoUI.NewSignalFunc([]*mediaprovider.Artist(nil), nil),
		tracks:         mygoUI.NewSignalFunc([]*mediaprovider.Track(nil), nil),
		playlists:      mygoUI.NewSignalFunc([]*mediaprovider.Playlist(nil), nil),
		genres:         mygoUI.NewSignalFunc([]*mediaprovider.Genre(nil), nil),
		radios:         mygoUI.NewSignalFunc([]*mediaprovider.RadioStation(nil), nil),
		results:        mygoUI.NewSignalFunc([]*mediaprovider.SearchResult(nil), nil),
		lyrics:         mygoUI.NewSignal[*mediaprovider.Lyrics](nil),
		extras: &modelExtras{
			pages:                     make(map[string]*pageState),
			hasMore:                   mygoUI.NewSignal(false),
			trackSelection:            mygoUI.NewSet[string](),
			albumSelection:            mygoUI.NewSet[string](),
			collapsedAlbumGroups:      mygoUI.NewSet[string](),
			artistSelection:           mygoUI.NewSet[string](),
			playlistSelection:         mygoUI.NewSet[string](),
			queueSelection:            mygoUI.NewSet[int](),
			relatedSelection:          mygoUI.NewSet[int](),
			quickOpen:                 mygoUI.NewSignal(false),
			quickQuery:                mygoUI.NewSignal(""),
			quickResults:              mygoUI.NewSignalFunc([]*mediaprovider.SearchResult(nil), nil),
			quickSelected:             mygoUI.NewSignal(""),
			libraries:                 mygoUI.NewSignalFunc([]mediaprovider.Library(nil), nil),
			selectedLibrary:           mygoUI.NewSignal(""),
			detailAlbum:               mygoUI.NewSignal[*mediaprovider.Album](nil),
			detailArtist:              mygoUI.NewSignal[*mediaprovider.Artist](nil),
			detailPlaylist:            mygoUI.NewSignal[*mediaprovider.Playlist](nil),
			detailArtistInfo:          mygoUI.NewSignal[*mediaprovider.ArtistInfo](nil),
			detailArtistImage:         mygoUI.NewSignal[mygoUI.ImageSource](nil),
			infoOpen:                  mygoUI.NewSignal(false),
			infoTrack:                 mygoUI.NewSignal[*mediaprovider.Track](nil),
			infoLinks:                 mygoUI.NewSignalFunc([]infoLink(nil), nil),
			infoTitle:                 mygoUI.NewSignal(""),
			infoBody:                  mygoUI.NewSignal(""),
			infoCoverID:               mygoUI.NewSignal(""),
			infoImage:                 mygoUI.NewSignal[mygoUI.ImageSource](nil),
			infoURL:                   mygoUI.NewSignal(""),
			infoCopyText:              mygoUI.NewSignal(""),
			infoKind:                  mygoUI.NewSignal(""),
			settingsRoundedCorners:    mygoUI.NewSignal(false),
			playlistEditOwner:         mygoUI.NewSignal(""),
			playlistEditOpen:          mygoUI.NewSignal(false),
			playlistEditID:            mygoUI.NewSignal(""),
			playlistName:              mygoUI.NewSignal(""),
			playlistDescription:       mygoUI.NewSignal(""),
			playlistPublic:            mygoUI.NewSignal(false),
			playlistDeleteOpen:        mygoUI.NewSignal(false),
			playlistPickerOpen:        mygoUI.NewSignal(false),
			playlistPickerQuery:       mygoUI.NewSignal(""),
			playlistPickerSelected:    mygoUI.NewSignal(""),
			playlistPickerSkip:        mygoUI.NewSignal(false),
			detailFavorite:            mygoUI.NewSignal(false),
			topTracks:                 mygoUI.NewSignalFunc([]*mediaprovider.Track(nil), nil),
			related:                   mygoUI.NewSignalFunc([]mediaprovider.MediaItem(nil), nil),
			currentLyric:              mygoUI.NewSignal(-1),
			pageQuery:                 mygoUI.NewSignal(""),
			albumSort:                 mygoUI.NewSignal(cfg.AlbumsPage.SortOrder),
			artistSort:                mygoUI.NewSignal(cfg.ArtistsPage.SortOrder),
			discographySort:           mygoUI.NewSignal(discographySort),
			trackSort:                 mygoUI.NewSignal(""),
			genreSort:                 mygoUI.NewSignal(""),
			playlistSort:              mygoUI.NewSignal(""),
			filterGenres:              mygoUI.NewSignalFunc([]string(nil), nil),
			filterGenreQuery:          mygoUI.NewSignal(""),
			filterMinYear:             mygoUI.NewSignal(""),
			filterMaxYear:             mygoUI.NewSignal(""),
			filterFavorites:           mygoUI.NewSignal("all"),
			viewMode:                  mygoUI.NewSignal("grid"),
			cardSize:                  mygoUI.NewSignal(cardSize),
			cardSizeSlider:            mygoUI.NewSignal(float64(cardSize)),
			compactHeader:             mygoUI.NewSignal(false),
			columns:                   mygoUI.NewSignalFunc([]string(nil), nil),
			settingsShowYears:         mygoUI.NewSignal(cfg.AlbumsPage.ShowYears),
			settingsShowFavoriteYears: mygoUI.NewSignal(cfg.FavoritesPage.ShowAlbumYears),
		},
	}
}

func TestNavigateClearsOldContentButSavedStateSurvives(t *testing.T) {
	m := newPageStateTestModel()
	m.albums.Set([]*mediaprovider.Album{{ID: "old-album"}})
	m.tracks.Set([]*mediaprovider.Track{{ID: "old-track"}})
	m.detailTitle.Set("Old detail")
	m.extras.topTracks.Set([]*mediaprovider.Track{{ID: "old-top"}})

	m.navigate(routeWelcome)

	if len(m.albums.Peek()) != 0 || len(m.tracks.Peek()) != 0 || len(m.extras.topTracks.Peek()) != 0 {
		t.Fatal("previous route content is still visible after navigation")
	}
	if m.detailTitle.Peek() != "" {
		t.Fatal("previous detail title is still visible after navigation")
	}
	saved := m.extras.pages[routeAlbums]
	if saved == nil || len(saved.albums) != 1 || saved.albums[0].ID != "old-album" {
		t.Fatal("navigation did not preserve the previous route snapshot")
	}
}

func TestClearRouteContentPreservesPlaybackState(t *testing.T) {
	m := newPageStateTestModel()
	m.albums.Set([]*mediaprovider.Album{{ID: "old"}})
	related := &mediaprovider.Track{ID: "related"}
	m.extras.related.Set([]mediaprovider.MediaItem{related})
	lyrics := &mediaprovider.Lyrics{Title: "Lyrics"}
	m.lyrics.Set(lyrics)
	m.extras.libraries.Set([]mediaprovider.Library{{ID: "library", Name: "Library"}})

	m.clearRouteContent()

	if len(m.albums.Peek()) != 0 {
		t.Fatal("collection was not cleared")
	}
	if got := m.extras.related.Peek(); len(got) != 1 || got[0] != related {
		t.Fatal("related playback state was cleared with route content")
	}
	if m.lyrics.Peek() != lyrics {
		t.Fatal("lyrics were cleared with route content")
	}
	if len(m.extras.libraries.Peek()) != 1 {
		t.Fatal("library selection was cleared with route content")
	}
}

func TestConfigureNewRouteResetsInheritedControls(t *testing.T) {
	m := newPageStateTestModel()
	m.extras.pageQuery.Set("stale")
	m.extras.albumSort.Set("Random")
	m.extras.artistSort.Set("Random")
	m.extras.trackSort.Set("Rating")
	m.extras.genreSort.Set("Name (Z-A)")
	m.extras.filterGenres.Set([]string{"Rock"})
	m.extras.filterMinYear.Set("1900")
	m.extras.filterMaxYear.Set("2000")
	m.extras.filterFavorites.Set("favorite")
	m.extras.viewMode.Set("list")
	m.extras.cardSize.Set(333)

	m.configureNewRoute(routeAlbums)

	if m.extras.pageQuery.Peek() != "" || m.extras.trackSort.Peek() != "" || m.extras.genreSort.Peek() != "" {
		t.Fatal("query or track/genre sort was inherited by the new route")
	}
	if m.extras.albumSort.Peek() != m.App.Config.AlbumsPage.SortOrder || m.extras.artistSort.Peek() != m.App.Config.ArtistsPage.SortOrder {
		t.Fatal("configured collection sort orders were not restored")
	}
	if len(m.extras.filterGenres.Peek()) != 0 || m.extras.filterMinYear.Peek() != "" || m.extras.filterMaxYear.Peek() != "" || m.extras.filterFavorites.Peek() != "all" {
		t.Fatal("album filters were inherited by the new route")
	}
	if m.extras.viewMode.Peek() != "grid" || m.extras.cardSize.Peek() != 200 {
		t.Fatalf("view defaults were not restored: mode=%q size=%v", m.extras.viewMode.Peek(), m.extras.cardSize.Peek())
	}
}

func TestClonePageStateIsIndependent(t *testing.T) {
	state := &pageState{
		albums:     []*mediaprovider.Album{{ID: "original"}},
		columns:    []string{"Artist"},
		scroll:     mygoUI.NewScrollState(),
		searchBase: &pageState{},
	}
	clone := clonePageState(state)
	state.albums[0] = &mediaprovider.Album{ID: "changed"}
	state.columns[0] = "Album"
	clone.albums = append(clone.albums, &mediaprovider.Album{ID: "new"})

	if clone == state || clone.scroll == state.scroll {
		t.Fatal("page state or scroll state was not cloned")
	}
	if clone.searchBase != nil {
		t.Fatal("clone recursively retained searchBase")
	}
	if clone.albums[0].ID != "original" || clone.columns[0] != "Artist" || len(state.albums) != 1 {
		t.Fatal("cloned slices share mutable state with the original")
	}
}

func TestPageSearchRestoresBaseSnapshot(t *testing.T) {
	m := newPageStateTestModel()
	state := m.pageState(routeAlbums)
	state.loaded = true
	state.albums = []*mediaprovider.Album{{ID: "base"}}
	m.albums.Set(state.albums)

	m.extras.pageQuery.Set("rock")
	m.pageSearchChanged(routeAlbums)
	if state.searchBase == nil || len(state.searchBase.albums) != 1 || state.searchBase.albums[0].ID != "base" {
		t.Fatal("starting a search did not create an independent base snapshot")
	}

	base := state.searchBase
	state.albums = []*mediaprovider.Album{{ID: "search-result"}}
	state.query = "rock"
	m.albums.Set(state.albums)
	m.extras.pageQuery.Set("")
	m.pageSearchChanged(routeAlbums)

	if m.extras.pages[routeAlbums] != base {
		t.Fatal("clearing search did not restore the base state")
	}
	if got := m.albums.Peek(); len(got) != 1 || got[0].ID != "base" {
		t.Fatalf("clearing search restored %+v instead of the base items", got)
	}
	if m.extras.pageQuery.Peek() != "" {
		t.Fatal("clearing search did not restore the base query")
	}
}

func TestRestorePartialPageStateResumesIterator(t *testing.T) {
	m := newPageStateTestModel()
	provider := &routeMockProvider{albums: []*mediaprovider.Album{{ID: "a0"}, {ID: "a1"}, {ID: "a2"}, {ID: "a3"}}}
	m.App.ServerManager = &backend.ServerManager{Server: provider}
	state := &pageState{
		loaded:  true,
		partial: true,
		albums:  []*mediaprovider.Album{{ID: "a0"}, {ID: "a1"}},
		scroll:  mygoUI.NewScrollState(),
	}
	m.extras.pages[routeAlbums] = state

	tt := mygoUI.NewTester(func() {
		m.ctx = mygoUI.Current()
		if !m.restorePageState(routeAlbums) {
			t.Error("partial page state was not restored")
		}
	}, 500, 400)
	deadline := time.Now().Add(5 * time.Second)
	for (len(m.albums.Peek()) != 4 || m.loading.Peek()) && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
		tt.Frame()
	}
	if got := m.albums.Peek(); len(got) != 4 {
		t.Fatalf("resumed album count = %d, want 4", len(got))
	} else {
		for i, want := range []string{"a0", "a1", "a2", "a3"} {
			if got[i].ID != want {
				t.Fatalf("album %d = %q, want %q", i, got[i].ID, want)
			}
		}
	}
	if provider.iterateCalls.Load() != 1 {
		t.Fatalf("iterator creations = %d, want 1", provider.iterateCalls.Load())
	}
	if state.partial {
		t.Fatal("completed resume left the page marked partial")
	}
}

func TestCollectionStateWaitsForLoading(t *testing.T) {
	m := newPageStateTestModel()
	m.loading.Set(true)
	tt := mygoUI.NewTester(func() {
		m.collectionState(func() bool { return false }, "No albums found", func() { mygoUI.Text("content") })
	}, 300, 100)
	if tt.HasText("No albums found") {
		t.Fatal("empty message is visible while loading")
	}
	m.loading.Set(false)
	tt.Frame()
	if !tt.HasText("No albums found") {
		t.Fatal("empty message did not appear after loading")
	}
}
