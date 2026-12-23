package ui

import (
	"slices"
	"strings"

	mygoUI "github.com/egoist/mygo/ui"
)

func (m *Model) configureNewRoute(route string) {
	kind, _, _ := strings.Cut(route, ":")
	if kind == routeFavorites {
		m.detailTab.Set(favoritesInitialTab(m.App.Config.FavoritesPage.InitialView))
	}
	var columns []string
	switch kind {
	case "album":
		m.extras.compactHeader.Set(m.App.Config.AlbumPage.CompactHeader)
		columns = m.App.Config.AlbumPage.TracklistColumns
	case "artist":
		m.extras.compactHeader.Set(m.App.Config.ArtistPage.CompactHeader)
		columns = m.App.Config.ArtistPage.TracklistColumns
	case "playlist":
		m.extras.compactHeader.Set(m.App.Config.PlaylistPage.CompactHeader)
		columns = m.App.Config.PlaylistPage.TracklistColumns
	case routeFavorites:
		columns = m.App.Config.FavoritesPage.TracklistColumns
	default:
		columns = m.App.Config.TracksPage.TracklistColumns
	}
	if len(columns) == 0 {
		columns = availableColumns
	}
	m.extras.columns.Set(append([]string(nil), columns...))

	// A new route must not inherit the previous route's query, filters or
	// sorting. Restored states overwrite these defaults in applyPageState.
	m.extras.pageQuery.Set("")
	m.extras.albumSort.Set(m.App.Config.AlbumsPage.SortOrder)
	m.extras.artistSort.Set(m.App.Config.ArtistsPage.SortOrder)
	discographySort := m.App.Config.ArtistPage.DiscographySort
	if discographySort == "" {
		discographySort = "Year (descending)"
	}
	m.extras.discographySort.Set(discographySort)
	m.extras.trackSort.Set("")
	m.extras.genreSort.Set("")
	m.extras.playlistSort.Set("")
	m.extras.filterGenres.Set(nil)
	m.extras.filterMinYear.Set("")
	m.extras.filterMaxYear.Set("")
	m.extras.filterFavorites.Set("all")
	m.extras.viewMode.Set("grid")
	cardSize := m.App.Config.GridView.CardSize
	if cardSize <= 0 {
		cardSize = 200
	}
	m.extras.cardSize.Set(cardSize)
	m.extras.cardSizeSlider.Set(float64(cardSize))
	m.extras.collapsedAlbumGroups.Clear()
}

func (m *Model) rememberPageControls(route string) {
	if route == "" {
		return
	}
	state := m.pageState(route)
	state.tab = m.detailTab.Peek()
	state.query = m.extras.pageQuery.Peek()
	state.albumSort = m.extras.albumSort.Peek()
	state.artistSort = m.extras.artistSort.Peek()
	state.discographySort = m.extras.discographySort.Peek()
	state.trackSort = m.extras.trackSort.Peek()
	state.genreSort = m.extras.genreSort.Peek()
	state.playlistSort = m.extras.playlistSort.Peek()
	state.filterGenres = slices.Clone(m.extras.filterGenres.Peek())
	state.filterMinYear = m.extras.filterMinYear.Peek()
	state.filterMaxYear = m.extras.filterMaxYear.Peek()
	state.filterFav = m.extras.filterFavorites.Peek()
	state.viewMode = m.extras.viewMode.Peek()
	state.cardSize = m.extras.cardSize.Peek()
	state.compact = m.extras.compactHeader.Peek()
	state.columns = append([]string(nil), m.extras.columns.Peek()...)
	state.showYears = m.extras.settingsShowYears.Peek()
	state.showFavoriteYears = m.extras.settingsShowFavoriteYears.Peek()
	state.collapsedAlbumGroups = make(map[string]bool)
	for _, title := range m.extras.collapsedAlbumGroups.PeekKeys() {
		state.collapsedAlbumGroups[title] = true
	}
}

func (m *Model) savePageState(route string) {
	if route == "" {
		return
	}
	state := m.pageState(route)
	m.rememberPageControls(route)
	state.albums = slices.Clone(m.albums.Peek())
	state.artists = slices.Clone(m.artists.Peek())
	state.tracks = slices.Clone(m.tracks.Peek())
	state.playlists = slices.Clone(m.playlists.Peek())
	state.genres = slices.Clone(m.genres.Peek())
	state.radios = slices.Clone(m.radios.Peek())
	state.results = slices.Clone(m.results.Peek())
	state.detailTitle = m.detailTitle.Peek()
	state.detailSubtitle = m.detailSubtitle.Peek()
	state.detailCoverID = m.detailCoverID.Peek()
	state.detailKind = m.detailKind.Peek()
	state.detailAlbum = m.extras.detailAlbum.Peek()
	state.detailArtist = m.extras.detailArtist.Peek()
	state.detailPlaylist = m.extras.detailPlaylist.Peek()
	state.detailArtistInfo = m.extras.detailArtistInfo.Peek()
	state.detailArtistImage = m.extras.detailArtistImage.Peek()
	state.detailFavorite = m.extras.detailFavorite.Peek()
	state.topTracks = slices.Clone(m.extras.topTracks.Peek())
	state.related = slices.Clone(m.extras.related.Peek())
	state.currentLyric = m.extras.currentLyric.Peek()
	state.partial = m.extras.hasMore.Peek()
	// Navigating away while the first page is still loading must not turn an
	// empty snapshot into a successfully restored page.
	if !m.loading.Peek() || state.loaded {
		state.loaded = true
	}
}

func clonePageState(state *pageState) *pageState {
	if state == nil {
		return nil
	}
	clone := *state
	clone.searchBase = nil
	clone.albums = slices.Clone(state.albums)
	clone.artists = slices.Clone(state.artists)
	clone.tracks = slices.Clone(state.tracks)
	clone.playlists = slices.Clone(state.playlists)
	clone.genres = slices.Clone(state.genres)
	clone.radios = slices.Clone(state.radios)
	clone.results = slices.Clone(state.results)
	clone.topTracks = slices.Clone(state.topTracks)
	clone.related = slices.Clone(state.related)
	clone.columns = slices.Clone(state.columns)
	clone.filterGenres = slices.Clone(state.filterGenres)
	clone.collapsedAlbumGroups = make(map[string]bool, len(state.collapsedAlbumGroups))
	for title, collapsed := range state.collapsedAlbumGroups {
		clone.collapsedAlbumGroups[title] = collapsed
	}
	if state.scroll != nil {
		clone.scroll = mygoUI.NewScrollState()
		clone.scroll.ScrollTo(state.scroll.X(), state.scroll.Y())
	}
	return &clone
}

func pageStateItemCount(route string, state *pageState) int {
	kind, _, _ := strings.Cut(route, ":")
	switch kind {
	case routeAlbums, "genre":
		return len(state.albums)
	case routeArtists:
		return len(state.artists)
	case routeTracks:
		return len(state.tracks)
	case routeFavorites:
		if state.tab == 0 {
			return len(state.albums)
		}
		return 0
	default:
		return 0
	}
}

func isStreamRoute(route string, state *pageState) bool {
	kind, _, _ := strings.Cut(route, ":")
	switch kind {
	case routeAlbums, routeArtists, routeTracks, "genre":
		return true
	case routeFavorites:
		return state != nil && state.tab == 0
	default:
		return false
	}
}

func (m *Model) applyPageState(state *pageState) {
	m.albums.Set(slices.Clone(state.albums))
	m.artists.Set(slices.Clone(state.artists))
	m.tracks.Set(slices.Clone(state.tracks))
	m.playlists.Set(slices.Clone(state.playlists))
	m.genres.Set(slices.Clone(state.genres))
	m.radios.Set(slices.Clone(state.radios))
	m.results.Set(slices.Clone(state.results))
	m.detailTitle.Set(state.detailTitle)
	m.detailSubtitle.Set(state.detailSubtitle)
	m.detailCoverID.Set(state.detailCoverID)
	m.detailKind.Set(state.detailKind)
	m.extras.detailAlbum.Set(state.detailAlbum)
	m.extras.detailArtist.Set(state.detailArtist)
	m.extras.detailPlaylist.Set(state.detailPlaylist)
	m.extras.detailArtistInfo.Set(state.detailArtistInfo)
	m.extras.detailArtistImage.Set(state.detailArtistImage)
	m.extras.detailFavorite.Set(state.detailFavorite)
	m.extras.topTracks.Set(slices.Clone(state.topTracks))
	m.extras.related.Set(slices.Clone(state.related))
	m.extras.currentLyric.Set(state.currentLyric)
	m.detailTab.Set(state.tab)
	m.extras.pageQuery.Set(state.query)
	m.extras.albumSort.Set(state.albumSort)
	m.extras.artistSort.Set(state.artistSort)
	m.extras.discographySort.Set(state.discographySort)
	m.extras.trackSort.Set(state.trackSort)
	m.extras.genreSort.Set(state.genreSort)
	m.extras.playlistSort.Set(state.playlistSort)
	m.extras.filterGenres.Set(slices.Clone(state.filterGenres))
	m.extras.filterMinYear.Set(state.filterMinYear)
	m.extras.filterMaxYear.Set(state.filterMaxYear)
	m.extras.filterFavorites.Set(state.filterFav)
	m.extras.viewMode.Set(state.viewMode)
	m.extras.cardSize.Set(state.cardSize)
	m.extras.cardSizeSlider.Set(float64(state.cardSize))
	m.extras.compactHeader.Set(state.compact)
	m.extras.columns.Set(slices.Clone(state.columns))
	m.extras.settingsShowYears.Set(state.showYears)
	m.extras.settingsShowFavoriteYears.Set(state.showFavoriteYears)
	collapsed := make([]string, 0, len(state.collapsedAlbumGroups))
	for title := range state.collapsedAlbumGroups {
		collapsed = append(collapsed, title)
	}
	m.extras.collapsedAlbumGroups.Replace(collapsed...)
	m.extras.hasMore.Set(state.partial)
	m.loading.Set(false)
}

func (m *Model) restorePageState(route string) bool {
	state := m.extras.pages[route]
	if state == nil || !state.loaded {
		return false
	}
	m.cancelStream()
	m.applyPageState(state)
	count := pageStateItemCount(route, state)
	if state.partial {
		if count > 0 && isStreamRoute(route, state) {
			// Recreate the iterator and skip the snapshot's items. The snapshot
			// stays visible while the remaining batches are loaded and appended.
			m.loadRouteWithOptions(route, streamOptions{skip: count, appendFirst: true})
		} else {
			m.loadRoute(route)
		}
		return true
	}
	m.loadGeneration++
	m.extras.hasMore.Set(false)
	m.loading.Set(false)
	return true
}
