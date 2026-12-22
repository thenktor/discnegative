package ui

import "strings"

func (m *Model) configureNewRoute(route string) {
	kind, _, _ := strings.Cut(route, ":")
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
	state.filterGenre = m.extras.filterGenre.Peek()
	state.filterMinYear = m.extras.filterMinYear.Peek()
	state.filterMaxYear = m.extras.filterMaxYear.Peek()
	state.filterFav = m.extras.filterFavorites.Peek()
	state.viewMode = m.extras.viewMode.Peek()
	state.cardSize = m.extras.cardSize.Peek()
	state.compact = m.extras.compactHeader.Peek()
	state.columns = append([]string(nil), m.extras.columns.Peek()...)
	state.showYears = m.extras.settingsShowYears.Peek()
	state.showFavoriteYears = m.extras.settingsShowFavoriteYears.Peek()
}

func (m *Model) savePageState(route string) {
	if route == "" {
		return
	}
	state := m.pageState(route)
	m.rememberPageControls(route)
	state.albums = m.albums.Peek()
	state.artists = m.artists.Peek()
	state.tracks = m.tracks.Peek()
	state.playlists = m.playlists.Peek()
	state.genres = m.genres.Peek()
	state.radios = m.radios.Peek()
	state.results = m.results.Peek()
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
	state.topTracks = m.extras.topTracks.Peek()
	state.related = m.extras.related.Peek()
	state.currentLyric = m.extras.currentLyric.Peek()
	state.partial = m.extras.hasMore.Peek()
	// Navigating away while the first page is still loading must not turn an
	// empty snapshot into a successfully restored page.
	if !m.loading.Peek() || state.loaded {
		state.loaded = true
	}
}

func (m *Model) restorePageState(route string) bool {
	state := m.extras.pages[route]
	if state == nil || !state.loaded || state.partial {
		return false
	}
	m.cancelStream()
	m.loadGeneration++
	m.albums.Set(state.albums)
	m.artists.Set(state.artists)
	m.tracks.Set(state.tracks)
	m.playlists.Set(state.playlists)
	m.genres.Set(state.genres)
	m.radios.Set(state.radios)
	m.results.Set(state.results)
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
	m.extras.topTracks.Set(state.topTracks)
	m.extras.related.Set(state.related)
	m.extras.currentLyric.Set(state.currentLyric)
	m.detailTab.Set(state.tab)
	m.extras.pageQuery.Set(state.query)
	m.extras.albumSort.Set(state.albumSort)
	m.extras.artistSort.Set(state.artistSort)
	m.extras.discographySort.Set(state.discographySort)
	m.extras.trackSort.Set(state.trackSort)
	m.extras.filterGenre.Set(state.filterGenre)
	m.extras.filterMinYear.Set(state.filterMinYear)
	m.extras.filterMaxYear.Set(state.filterMaxYear)
	m.extras.filterFavorites.Set(state.filterFav)
	m.extras.viewMode.Set(state.viewMode)
	m.extras.cardSize.Set(state.cardSize)
	m.extras.cardSizeSlider.Set(float64(state.cardSize))
	m.extras.compactHeader.Set(state.compact)
	m.extras.columns.Set(state.columns)
	m.extras.settingsShowYears.Set(state.showYears)
	m.extras.settingsShowFavoriteYears.Set(state.showFavoriteYears)
	m.extras.hasMore.Set(false)
	m.loading.Set(false)
	return true
}
