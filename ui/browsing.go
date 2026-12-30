package ui

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

var trackSortOptions = []string{
	"", "Title (A-Z)", "Title (Z-A)", "Artist (A-Z)", "Artist (Z-A)",
	"Album (A-Z)", "Album (Z-A)", "Album artist (A-Z)", "Album artist (Z-A)",
	"Composer (A-Z)", "Composer (Z-A)", "Genre (A-Z)", "Genre (Z-A)",
	"Duration (shortest)", "Duration (longest)", "Year (ascending)", "Year (descending)",
	"Favorite (ascending)", "Favorite (descending)", "Rating (ascending)", "Rating",
	"Play count (ascending)", "Play count", "Last played (oldest)", "Last played",
	"Comment (A-Z)", "Comment (Z-A)", "BPM (ascending)", "BPM (descending)",
	"Bitrate (ascending)", "Bitrate (descending)", "Size (ascending)", "Size (descending)",
	"File type (A-Z)", "File type (Z-A)", "Date added (ascending)", "Date added (descending)",
	"Path (A-Z)", "Path (Z-A)", "Track number", "Track number (descending)",
}

func (m *Model) columnVisiblePeek(name string) bool {
	for _, column := range m.extras.columns.Peek() {
		if column == name {
			return true
		}
	}
	return false
}

func (m *Model) columnVisible(name string) bool {
	for _, column := range m.extras.columns.Get() {
		if column == name {
			return true
		}
	}
	return false
}

func (m *Model) toggleColumn(name string) {
	columns := append([]string(nil), m.extras.columns.Peek()...)
	visible := false
	for _, column := range columns {
		if column == name {
			visible = true
			break
		}
	}
	if visible {
		filtered := columns[:0]
		for _, column := range columns {
			if column != name {
				filtered = append(filtered, column)
			}
		}
		columns = filtered
	} else {
		columns = append(columns, name)
	}
	m.extras.columns.Set(columns)
	m.saveColumnConfig()
	m.rememberPageControls(m.route.Peek())
}

func (m *Model) saveConfig() {
	if m.saveConfigFile != nil {
		m.saveConfigFile()
		return
	}
	m.App.SaveConfigFile()
}

func (m *Model) saveColumnConfig() {
	columns := m.extras.columns.Peek()
	kind, _, _ := strings.Cut(m.route.Peek(), ":")
	switch kind {
	case "album":
		m.App.Config.AlbumPage.TracklistColumns = columns
	case "artist":
		m.App.Config.ArtistPage.TracklistColumns = columns
	case "playlist":
		m.App.Config.PlaylistPage.TracklistColumns = columns
	case routeFavorites:
		m.App.Config.FavoritesPage.TracklistColumns = columns
	default:
		m.App.Config.TracksPage.TracklistColumns = columns
	}
	m.saveConfig()
}

func (m *Model) columnsButton() mygoUI.Element {
	return compactIconButton(iconColumns, m.L("Columns"), func() { m.extras.columnsOpen.Set(true) })
}

func (m *Model) sortMenu(label string, options []string, selected *mygoUI.Signal[string], apply func(string)) {
	iconMenuButton(iconSort, label, func(menu *mygoUI.Menu) {
		for _, option := range options {
			option := option
			name := option
			if name == "" {
				name = m.L("Default")
			}
			menu.Item(name).Radio(selected.Peek() == option).OnClick(func() { apply(option) })
		}
	})
}

func (m *Model) setAlbumSort(order string) {
	m.extras.albumSort.Set(order)
	m.App.Config.AlbumsPage.SortOrder = order
	m.App.SaveConfigFile()
	m.reloadRoute(m.route.Peek())
}

func (m *Model) setArtistSort(order string) {
	m.extras.artistSort.Set(order)
	m.App.Config.ArtistsPage.SortOrder = order
	m.App.SaveConfigFile()
	m.reloadRoute(m.route.Peek())
}

func (m *Model) setDiscographySort(order string) {
	m.extras.discographySort.Set(order)
	m.App.Config.ArtistPage.DiscographySort = order
	m.App.SaveConfigFile()
	m.rememberPageControls(m.route.Peek())
}

func (m *Model) setTrackSort(order string) {
	m.extras.trackSort.Set(order)
	m.rememberPageControls(m.route.Peek())
}

func (m *Model) setViewMode(mode string) {
	m.extras.viewMode.Set(mode)
	if m.route.Peek() == routePlaylists {
		if mode == "grid" {
			m.App.Config.PlaylistsPage.InitialView = "Grid"
		} else {
			m.App.Config.PlaylistsPage.InitialView = "List"
		}
		m.App.SaveConfigFile()
	}
	m.rememberPageControls(m.route.Peek())
}

func (m *Model) viewModeButtons() {
	mygoUI.Row().Label("view-mode-buttons").Style(s.Gap(2)).Children(func() {
		for _, mode := range []string{"grid", "list"} {
			mode := mode
			icon := iconGrid
			label := m.L("Grid")
			if mode == "list" {
				icon = iconList
				label = m.L("List")
			}
			compactIconButton(icon, label, func() { m.setViewMode(mode) }).
				Checked(func() bool { return m.extras.viewMode.Get() == mode }).
				Style(s.Checked(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)))
		}
	})
}

func (m *Model) isLocalFilterRoute(route string) bool {
	kind, _, _ := strings.Cut(route, ":")
	if kind == routeFavorites {
		return m.detailTab != nil && m.detailTab.Peek() == 1
	}
	switch kind {
	case routeGenres, routeRadios, routePlaylists, routeSearch, "album", "artist", "playlist":
		return true
	default:
		return false
	}
}

func (m *Model) shouldFilterPageQueryLocally(route string) bool {
	kind, _, _ := strings.Cut(route, ":")
	if kind == routeFavorites {
		// Only favorite albums use a server search. Artists and tracks filter
		// their already loaded favorites locally.
		return m.detailTab == nil || m.detailTab.Get() != 0
	}
	return m.isLocalFilterRoute(route)
}

func (m *Model) localPageQuery(route string) string {
	if !m.shouldFilterPageQueryLocally(route) {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(m.extras.pageQuery.Get()))
}

func (m *Model) pageSearchField(route string) {
	m.pageSearchRoute = route
	label := m.L("Search page")
	mygoUI.SearchField(m.extras.pageQuery).Placeholder(label).
		OnChange(func() { m.pageSearchChanged(route) }).OnSubmit(func() {
		if m.isLocalFilterRoute(route) {
			m.savePageState(route)
			return
		}
		m.reloadRoute(route)
	}).
		Label(label).Ref(&m.pageSearchInput).Style(s.Width(220))
}

const browsingControlsMinHeight = 44

func (m *Model) browsingControls(route string) {
	kind, _, _ := strings.Cut(route, ":")
	mygoUI.Row().Label("browsing-controls").Style(s.Width(s.Fill), s.MinHeight(browsingControlsMinHeight), s.Padding(4, 16, 8, 16), s.Gap(6), s.Wrap(true), s.Align(s.Center), s.Background(s.Palette.Surface)).Children(func() {
		mygoUI.Show(func() bool { return kind != routeFavorites || m.detailTab.Get() != 2 }, func() {
			m.pageSearchField(route)
		})
		switch kind {
		case routeAlbums, "genre":
			if kind == routeAlbums {
				mygoUI.PrimaryButton(m.L("Play selection")).OnClick(func() { m.playAllAlbums(false) })
				mygoUI.Button(m.L("Shuffle selection")).OnClick(func() { m.playAllAlbums(true) })
				mygoUI.Button(m.L("Play random albums")).OnClick(func() { m.playRandomAlbums("") })
			}
			m.albumViewControls(route)
		case routeFavorites:
			mygoUI.DynamicOn(m.detailTab.Get, func(tab int) {
				switch tab {
				case 0:
					m.albumViewControls(route)
				case 2:
					mygoUI.PrimaryButton(m.L("Play")).OnClick(func() { m.playVisibleTracks(false) })
					mygoUI.Button(m.L("Shuffle")).OnClick(func() { m.playVisibleTracks(true) })
					mygoUI.Spacer()
					m.sortMenu(m.L("Sort"), trackSortOptions, m.extras.trackSort, m.setTrackSort)
					m.columnsButton()
				}
			})
		case routeArtists:
			mygoUI.Spacer()
			m.sortMenu(m.L("Sort"), m.artistSortOrders(), m.extras.artistSort, m.setArtistSort)
		case routeTracks, "album", "playlist":
			if kind == routeTracks {
				mygoUI.PrimaryButton(m.L("Play selection")).OnClick(func() { m.playVisibleTracksLimit(false, maxVisibleTracksPerAction) })
				mygoUI.Button(m.L("Shuffle selection")).OnClick(func() { m.playVisibleTracksLimit(true, maxVisibleTracksPerAction) })
				mygoUI.Button(m.L("Play random")).OnClick(func() { m.playRandomTracks("") })
			}
			mygoUI.Spacer()
			m.sortMenu(m.L("Sort"), trackSortOptions, m.extras.trackSort, m.setTrackSort)
			m.columnsButton()
		case routeGenres:
			mygoUI.Spacer()
			m.sortMenu(m.L("Sort"), genreSortOptions, m.extras.genreSort, m.setGenreSort)
		case routePlaylists:
			mygoUI.Spacer()
			m.viewModeButtons()
			m.sortMenu(m.L("Sort"), playlistSortOptions, m.extras.playlistSort, m.setPlaylistSort)
		case "artist":
			mygoUI.Spacer()
			m.viewModeButtons()
			m.sortMenu(m.L("Discography"), []string{"Year (ascending)", "Year (descending)", "Name (A-Z)"}, m.extras.discographySort, m.setDiscographySort)
			m.sortMenu(m.L("Sort tracks"), trackSortOptions, m.extras.trackSort, m.setTrackSort)
			m.columnsButton()
		}
	})
}

func (m *Model) albumViewControls(route string) {
	m.albumFilterButton()
	mygoUI.Spacer()
	m.albumCardSizeSlider(route)
	m.viewModeButtons()
	m.sortMenu(m.L("Sort"), m.albumSortOrders(), m.extras.albumSort, m.setAlbumSort)
}

func (m *Model) albumCardSizeSlider(route string) {
	mygoUI.Show(func() bool { return m.extras.viewMode.Get() == "grid" }, func() {
		mygoUI.Slider(m.extras.cardSizeSlider, 150, 350).Label(m.L("Card size")).Style(s.Width(120)).OnChange(func() {
			size := float32(m.extras.cardSizeSlider.Peek())
			m.extras.cardSize.Set(size)
			m.App.Config.GridView.CardSize = size
			m.App.SaveConfigFile()
			m.rememberPageControls(route)
		})
	})
}

func (m *Model) albumFilterButton() mygoUI.Element {
	return compactIconButtonBase(iconFilter, m.L("Filter albums")).
		Checked(func() bool { return m.albumFiltersActive() }).
		Style(s.TextColor(s.Palette.Text), s.Checked(s.TextColor(s.Palette.Accent))).
		OnClick(func() {
			m.extras.filterOpen.Set(true)
			m.ensureGenres()
		})
}

func (m *Model) albumFiltersActive() bool {
	route := ""
	if m.route != nil {
		route = m.route.Get()
	}
	if len(m.extras.filterGenres.Get()) > 0 {
		return true
	}
	if year, err := strconv.Atoi(m.extras.filterMinYear.Get()); err == nil && year != 0 {
		return true
	}
	if year, err := strconv.Atoi(m.extras.filterMaxYear.Get()); err == nil && year != 0 {
		return true
	}
	if route == routeFavorites {
		return false
	}
	switch m.extras.filterFavorites.Get() {
	case "favorite", "unfavorite":
		return true
	default:
		return false
	}
}

func (m *Model) albumSortOrders() []string {
	if server := m.App.ServerManager.GetServer(); server != nil {
		return server.AlbumSortOrders()
	}
	return []string{mediaprovider.AlbumSortRecentlyAdded, mediaprovider.AlbumSortTitleAZ, mediaprovider.AlbumSortArtistAZ, mediaprovider.AlbumSortYearAscending, mediaprovider.AlbumSortYearDescending}
}

func (m *Model) artistSortOrders() []string {
	if server := m.App.ServerManager.GetServer(); server != nil {
		return server.ArtistSortOrders()
	}
	return []string{mediaprovider.ArtistSortNameAZ, mediaprovider.ArtistSortAlbumCount, mediaprovider.ArtistSortRandom}
}

func (m *Model) pageSearchChanged(route string) {
	state := m.pageState(route)
	query := strings.TrimSpace(m.extras.pageQuery.Peek())
	if query == "" && state.searchBase != nil {
		if m.extras.pageSearchTimer != nil {
			m.extras.pageSearchTimer.Stop()
			m.extras.pageSearchTimer = nil
		}
		base := state.searchBase
		state.searchBase = nil
		m.extras.pages[route] = base
		if !m.restorePageState(route) {
			m.reloadRoute(route)
		}
		return
	}
	if query != "" && state.searchBase == nil {
		base := clonePageState(state)
		if strings.TrimSpace(state.query) != "" {
			// Without a known unfiltered snapshot, clearing the search must
			// reload instead of restoring an already filtered result set.
			base.loaded = false
			base.partial = false
		}
		state.searchBase = base
	}
	if m.isLocalFilterRoute(route) {
		// These pages filter their complete local result set. Avoid a server
		// round trip on every keystroke while retaining the search snapshot.
		m.savePageState(route)
		return
	}
	if m.extras.pageSearchTimer != nil {
		m.extras.pageSearchTimer.Stop()
	}
	m.extras.pageSearchTimer = time.AfterFunc(350*time.Millisecond, func() {
		m.post(func() {
			if m.route.Peek() == route {
				m.reloadRoute(route)
			}
		})
	})
}

func (m *Model) ensureGenres() {
	if len(m.genres.Peek()) > 0 {
		return
	}
	if m.extras.genresLoading != nil {
		if m.extras.genresLoading.Get() {
			return
		}
		m.extras.genresLoading.Set(true)
	}
	go func() {
		genres, err := m.App.ServerManager.Server.GetGenres()
		m.post(func() {
			if m.extras.genresLoading != nil {
				m.extras.genresLoading.Set(false)
			}
			if err != nil {
				m.actionDone(m.L("Genres"), err)
				return
			}
			m.genres.Set(genres)
		})
	}()
}

func filterYearDigits(value string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, value)
}

func filterYearValue(value string) string {
	digits := filterYearDigits(value)
	if len(digits) > 4 {
		return digits[:4]
	}
	return digits
}

func validFilterYear(value string) bool {
	return value == "" || len(value) == 4 && filterYearDigits(value) == value
}

func (m *Model) filterYearsValid() bool {
	return validFilterYear(m.extras.filterMinYear.Get()) && validFilterYear(m.extras.filterMaxYear.Get())
}

func (m *Model) filterYearInput(value *mygoUI.Signal[string], label string) mygoUI.Element {
	input := mygoUI.TextInput(value).Keyboard(mygoUI.KeyboardNumber).
		OnChange(func() {
			if sanitized := filterYearValue(value.Peek()); sanitized != value.Peek() {
				value.Set(sanitized)
			}
		}).
		OnPaste(func(text string) bool { return filterYearDigits(text) != text }).
		Placeholder(m.L(label) + " ...").
		Invalid(func() bool { return value.Get() != "" && !validFilterYear(value.Get()) })
	return input.Label(m.L(label)).Style(s.Grow(1), s.MinWidth(0))
}

func (m *Model) albumFilterOptions() mediaprovider.AlbumFilterOptions {
	options := mediaprovider.AlbumFilterOptions{}
	options.MinYear, _ = strconv.Atoi(m.extras.filterMinYear.Peek())
	options.MaxYear, _ = strconv.Atoi(m.extras.filterMaxYear.Peek())
	options.Genres = slices.Clone(m.extras.filterGenres.Peek())
	if m.route.Peek() == routeFavorites {
		options.ExcludeUnfavorited = true
		return options
	}
	switch m.extras.filterFavorites.Peek() {
	case "favorite":
		options.ExcludeUnfavorited = true
	case "unfavorite":
		options.ExcludeFavorited = true
	}
	return options
}

func (m *Model) resetFilters() {
	m.extras.filterGenres.Set(nil)
	m.extras.filterMinYear.Set("")
	m.extras.filterMaxYear.Set("")
	m.extras.filterFavorites.Set("all")
	m.reloadFilter(m.route.Peek())
}

func (m *Model) showAlbumYears() bool {
	if m.route.Peek() == routeFavorites {
		return m.extras.settingsShowFavoriteYears.Get()
	}
	return m.extras.settingsShowYears.Get()
}

func (m *Model) filteredTracks(items *mygoUI.Signal[[]*mediaprovider.Track]) func() []*mediaprovider.Track {
	return func() []*mediaprovider.Track {
		query := m.localPageQuery(m.route.Get())
		var tracks []*mediaprovider.Track
		for _, track := range items.Get() {
			if query == "" || strings.Contains(strings.ToLower(track.Title), query) || strings.Contains(strings.ToLower(track.Album), query) || strings.Contains(strings.ToLower(strings.Join(track.ArtistNames, " ")), query) {
				tracks = append(tracks, track)
			}
		}
		order := m.extras.trackSort.Get()
		if order != "" {
			sort.SliceStable(tracks, func(i, j int) bool { return lessTrack(tracks[i], tracks[j], order) })
		}
		return tracks
	}
}

func favoriteRank(track *mediaprovider.Track) int {
	if track.Favorite {
		return 1
	}
	return 0
}

func lessTrack(a, b *mediaprovider.Track, order string) bool {
	switch order {
	case "Title (A-Z)":
		return strings.ToLower(a.Title) < strings.ToLower(b.Title)
	case "Title (Z-A)":
		return strings.ToLower(a.Title) > strings.ToLower(b.Title)
	case "Artist (A-Z)":
		return strings.ToLower(strings.Join(a.ArtistNames, " ")) < strings.ToLower(strings.Join(b.ArtistNames, " "))
	case "Artist (Z-A)":
		return strings.ToLower(strings.Join(a.ArtistNames, " ")) > strings.ToLower(strings.Join(b.ArtistNames, " "))
	case "Album (A-Z)":
		return strings.ToLower(a.Album) < strings.ToLower(b.Album)
	case "Album (Z-A)":
		return strings.ToLower(a.Album) > strings.ToLower(b.Album)
	case "Album artist (A-Z)":
		return strings.ToLower(strings.Join(a.AlbumArtistNames, " ")) < strings.ToLower(strings.Join(b.AlbumArtistNames, " "))
	case "Album artist (Z-A)":
		return strings.ToLower(strings.Join(a.AlbumArtistNames, " ")) > strings.ToLower(strings.Join(b.AlbumArtistNames, " "))
	case "Composer (A-Z)":
		return strings.ToLower(strings.Join(a.ComposerNames, " ")) < strings.ToLower(strings.Join(b.ComposerNames, " "))
	case "Composer (Z-A)":
		return strings.ToLower(strings.Join(a.ComposerNames, " ")) > strings.ToLower(strings.Join(b.ComposerNames, " "))
	case "Genre (A-Z)":
		return strings.ToLower(strings.Join(a.Genres, " ")) < strings.ToLower(strings.Join(b.Genres, " "))
	case "Genre (Z-A)":
		return strings.ToLower(strings.Join(a.Genres, " ")) > strings.ToLower(strings.Join(b.Genres, " "))
	case "Duration (shortest)":
		return a.Duration < b.Duration
	case "Duration (longest)":
		return a.Duration > b.Duration
	case "Year (ascending)":
		return a.Year < b.Year
	case "Year (descending)":
		return a.Year > b.Year
	case "Favorite (ascending)":
		return favoriteRank(a) < favoriteRank(b)
	case "Favorite (descending)":
		return favoriteRank(a) > favoriteRank(b)
	case "Rating (ascending)":
		return a.Rating < b.Rating
	case "Rating":
		return a.Rating > b.Rating
	case "Play count (ascending)":
		return a.PlayCount < b.PlayCount
	case "Play count":
		return a.PlayCount > b.PlayCount
	case "Last played (oldest)":
		return a.LastPlayed.Before(b.LastPlayed)
	case "Last played":
		return a.LastPlayed.After(b.LastPlayed)
	case "Comment (A-Z)":
		return strings.ToLower(a.Comment) < strings.ToLower(b.Comment)
	case "Comment (Z-A)":
		return strings.ToLower(a.Comment) > strings.ToLower(b.Comment)
	case "BPM (ascending)":
		return a.BPM < b.BPM
	case "BPM (descending)":
		return a.BPM > b.BPM
	case "Bitrate (ascending)":
		return a.BitRate < b.BitRate
	case "Bitrate (descending)":
		return a.BitRate > b.BitRate
	case "Size (ascending)":
		return a.Size < b.Size
	case "Size (descending)":
		return a.Size > b.Size
	case "File type (A-Z)":
		return strings.ToLower(a.Extension) < strings.ToLower(b.Extension)
	case "File type (Z-A)":
		return strings.ToLower(a.Extension) > strings.ToLower(b.Extension)
	case "Date added (ascending)":
		return a.DateAdded.Before(b.DateAdded)
	case "Date added (descending)":
		return a.DateAdded.After(b.DateAdded)
	case "Path (A-Z)":
		return strings.ToLower(a.FilePath) < strings.ToLower(b.FilePath)
	case "Path (Z-A)":
		return strings.ToLower(a.FilePath) > strings.ToLower(b.FilePath)
	case "Track number":
		if a.DiscNumber != b.DiscNumber {
			return a.DiscNumber < b.DiscNumber
		}
		return a.TrackNumber < b.TrackNumber
	case "Track number (descending)":
		if a.DiscNumber != b.DiscNumber {
			return a.DiscNumber > b.DiscNumber
		}
		return a.TrackNumber > b.TrackNumber
	default:
		return false
	}
}

func (m *Model) filteredAlbums(items *mygoUI.Signal[[]*mediaprovider.Album]) func() []*mediaprovider.Album {
	return func() []*mediaprovider.Album {
		query := m.localPageQuery(m.route.Get())
		var albums []*mediaprovider.Album
		for _, album := range items.Get() {
			if query == "" || strings.Contains(strings.ToLower(album.Name), query) || strings.Contains(strings.ToLower(strings.Join(album.ArtistNames, " ")), query) {
				albums = append(albums, album)
			}
		}
		kind, _, _ := strings.Cut(m.route.Peek(), ":")
		order := m.extras.albumSort.Get()
		if kind == "artist" {
			order = m.extras.discographySort.Get()
		}
		if order != "" {
			sort.SliceStable(albums, func(i, j int) bool { return lessAlbum(albums[i], albums[j], order) })
		}
		return albums
	}
}

func lessAlbum(a, b *mediaprovider.Album, order string) bool {
	switch order {
	case mediaprovider.AlbumSortTitleAZ:
		return strings.ToLower(a.Name) < strings.ToLower(b.Name)
	case mediaprovider.AlbumSortArtistAZ:
		return strings.ToLower(strings.Join(a.ArtistNames, " ")) < strings.ToLower(strings.Join(b.ArtistNames, " "))
	case mediaprovider.AlbumSortYearAscending:
		return a.YearOrZero() < b.YearOrZero()
	case mediaprovider.AlbumSortYearDescending:
		return a.YearOrZero() > b.YearOrZero()
	case "Name (A-Z)":
		return strings.ToLower(a.Name) < strings.ToLower(b.Name)
	default:
		return false
	}
}

func (m *Model) filteredArtists() func() []*mediaprovider.Artist {
	return func() []*mediaprovider.Artist {
		query := m.localPageQuery(m.route.Get())
		var artists []*mediaprovider.Artist
		for _, artist := range m.artists.Get() {
			if query == "" || strings.Contains(strings.ToLower(artist.Name), query) {
				artists = append(artists, artist)
			}
		}
		return artists
	}
}

func (m *Model) filteredPlaylists() func() []*mediaprovider.Playlist {
	return func() []*mediaprovider.Playlist {
		query := strings.ToLower(strings.TrimSpace(m.extras.pageQuery.Get()))
		var playlists []*mediaprovider.Playlist
		for _, playlist := range m.playlists.Get() {
			if query == "" || strings.Contains(strings.ToLower(playlist.Name), query) ||
				strings.Contains(strings.ToLower(playlist.Description), query) || strings.Contains(strings.ToLower(playlist.Owner), query) {
				playlists = append(playlists, playlist)
			}
		}
		if order := m.extras.playlistSort.Get(); order != "" {
			sort.SliceStable(playlists, func(i, j int) bool { return lessPlaylist(playlists[i], playlists[j], order) })
		}
		return playlists
	}
}

var playlistSortOptions = []string{
	"", "Name (A-Z)", "Name (Z-A)",
	"Description (A-Z)", "Description (Z-A)",
	"Owner (A-Z)", "Owner (Z-A)",
	"Track count (ascending)", "Track count (descending)",
}

func (m *Model) setPlaylistSort(order string) {
	m.extras.playlistSort.Set(order)
	m.rememberPageControls(m.route.Peek())
}

func lessPlaylist(a, b *mediaprovider.Playlist, order string) bool {
	switch order {
	case "Name (A-Z)":
		return strings.ToLower(a.Name) < strings.ToLower(b.Name)
	case "Name (Z-A)":
		return strings.ToLower(a.Name) > strings.ToLower(b.Name)
	case "Description (A-Z)":
		return strings.ToLower(a.Description) < strings.ToLower(b.Description)
	case "Description (Z-A)":
		return strings.ToLower(a.Description) > strings.ToLower(b.Description)
	case "Owner (A-Z)":
		return strings.ToLower(a.Owner) < strings.ToLower(b.Owner)
	case "Owner (Z-A)":
		return strings.ToLower(a.Owner) > strings.ToLower(b.Owner)
	case "Track count (ascending)":
		return a.TrackCount < b.TrackCount
	case "Track count (descending)":
		return a.TrackCount > b.TrackCount
	default:
		return false
	}
}

var genreSortOptions = []string{
	"", "Name (A-Z)", "Name (Z-A)",
	"Album count (ascending)", "Album count (descending)",
	"Track count (ascending)", "Track count (descending)",
}

func (m *Model) setGenreSort(order string) {
	m.extras.genreSort.Set(order)
	m.rememberPageControls(m.route.Peek())
}

func lessGenre(a, b *mediaprovider.Genre, order string) bool {
	switch order {
	case "Name (A-Z)":
		return strings.ToLower(a.Name) < strings.ToLower(b.Name)
	case "Name (Z-A)":
		return strings.ToLower(a.Name) > strings.ToLower(b.Name)
	case "Album count (ascending)":
		return a.AlbumCount < b.AlbumCount
	case "Album count (descending)":
		return a.AlbumCount > b.AlbumCount
	case "Track count (ascending)":
		return a.TrackCount < b.TrackCount
	case "Track count (descending)":
		return a.TrackCount > b.TrackCount
	default:
		return false
	}
}

func (m *Model) filteredGenres() func() []*mediaprovider.Genre {
	return func() []*mediaprovider.Genre {
		query := strings.ToLower(strings.TrimSpace(m.extras.pageQuery.Get()))
		var genres []*mediaprovider.Genre
		for _, genre := range m.genres.Get() {
			if query == "" || strings.Contains(strings.ToLower(genre.Name), query) {
				genres = append(genres, genre)
			}
		}
		if order := m.extras.genreSort.Get(); order != "" {
			sort.SliceStable(genres, func(i, j int) bool { return lessGenre(genres[i], genres[j], order) })
		}
		return genres
	}
}

func (m *Model) filteredRadios() func() []*mediaprovider.RadioStation {
	return func() []*mediaprovider.RadioStation {
		query := strings.ToLower(strings.TrimSpace(m.extras.pageQuery.Get()))
		var stations []*mediaprovider.RadioStation
		for _, station := range m.radios.Get() {
			if query == "" || strings.Contains(strings.ToLower(station.StationName), query) {
				stations = append(stations, station)
			}
		}
		return stations
	}
}

func (m *Model) filteredSearchResults() func() []*mediaprovider.SearchResult {
	return func() []*mediaprovider.SearchResult {
		query := strings.ToLower(strings.TrimSpace(m.extras.pageQuery.Get()))
		var results []*mediaprovider.SearchResult
		for _, result := range m.results.Get() {
			if query == "" || strings.Contains(strings.ToLower(result.Name), query) || strings.Contains(strings.ToLower(result.ArtistName), query) {
				results = append(results, result)
			}
		}
		return results
	}
}

func formatOptionalCount(value int) string {
	if value < 0 {
		return ""
	}
	return strconv.Itoa(value)
}

func (m *Model) openQuickSearch() {
	m.extras.quickQuery.Set("")
	m.setQuickResults(nil)
	m.extras.quickOpen.Set(true)
}

func (m *Model) setQuickResults(results []*mediaprovider.SearchResult) {
	m.extras.quickResults.Set(results)
	m.extras.quickSelected.Set("")
	if len(results) > 0 {
		m.extras.quickSelected.Set(searchResultKey(results[0]))
	}
}

func (m *Model) moveQuickSelection(delta int) {
	results := m.extras.quickResults.Peek()
	if len(results) == 0 {
		return
	}
	selected := m.extras.quickSelected.Peek()
	index := 0
	for i, result := range results {
		if searchResultKey(result) == selected {
			index = i
			break
		}
	}
	index += delta
	if index < 0 {
		index = 0
	}
	if index >= len(results) {
		index = len(results) - 1
	}
	m.extras.quickSelected.Set(searchResultKey(results[index]))
}

func (m *Model) openQuickSearchResult(result *mediaprovider.SearchResult) {
	m.extras.quickOpen.Set(false)
	if m.openSearchResultFunc != nil {
		m.openSearchResultFunc(result)
		return
	}
	m.openSearchResult(result)
}

func (m *Model) submitQuickSearch() {
	results := m.extras.quickResults.Peek()
	selected := m.extras.quickSelected.Peek()
	for _, result := range results {
		if searchResultKey(result) == selected {
			m.openQuickSearchResult(result)
			return
		}
	}
	if len(results) > 0 {
		m.openQuickSearchResult(results[0])
	}
}

func (m *Model) quickSearchChanged() {
	if m.extras.quickTimer != nil {
		m.extras.quickTimer.Stop()
	}
	m.extras.quickTimer = time.AfterFunc(250*time.Millisecond, func() { m.post(m.runQuickSearch) })
}

func (m *Model) runQuickSearch() {
	m.extras.quickGeneration++
	generation := m.extras.quickGeneration
	query := strings.TrimSpace(m.extras.quickQuery.Peek())
	if query == "" {
		m.setQuickResults(nil)
		return
	}
	go func() {
		results, err := m.App.ServerManager.Server.SearchAll(query, 50)
		m.post(func() {
			if generation != m.extras.quickGeneration {
				return
			}
			if err != nil {
				m.setQuickResults(nil)
				m.actionDone(m.L("Search"), err)
				return
			}
			m.setQuickResults(results)
		})
	}()
}

func (m *Model) browsingDialogs() {
	m.columnsDialog()
	m.filterDialog()
	m.quickSearchDialog()
}

func (m *Model) columnsDialog() {
	mygoUI.Dialog(m.extras.columnsOpen, func(panel mygoUI.Element) {
		panel.Label(m.L("Columns")).Style(s.Width(360), s.Padding(20))
		mygoUI.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			mygoUI.Text(m.L("Columns")).Style(s.FontSize(22), s.FontWeight(s.Bold))
			for _, name := range availableColumns {
				name := name
				visible := mygoUI.NewSignal(m.trackColumnVisiblePeek(name))
				mygoUI.Checkbox(visible, m.trackColumnLabel(name)).OnChange(func() { m.toggleColumn(name) }).
					Disabled(func() bool { return m.trackColumnDisabledReason(name) != "" }).
					Tooltip(func() string { return m.trackColumnDisabledReason(name) })
			}
			mygoUI.PrimaryButton(m.L("Close")).OnClick(func() { m.extras.columnsOpen.Set(false) })
		})
	})
}

func (m *Model) filterDialog() {
	mygoUI.Dialog(m.extras.filterOpen, func(panel mygoUI.Element) {
		panel.Label(m.L("Album filters")).Style(s.Width(440), s.Padding(20))
		mygoUI.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			mygoUI.Text(m.L("Album filters")).Style(s.FontSize(22), s.FontWeight(s.Bold))
			mygoUI.Show(m.serverPageSearchLoading, func() {
				mygoUI.Row().Label("filter-loading").Style(s.Gap(8), s.Padding(12), s.Radius(8), s.Background(s.Palette.Surface), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					mygoUI.Spinner().Label(m.L("Loading")).Style(s.Width(20), s.Height(20))
					mygoUI.Text(m.L("Loading")+"…").Style(s.FontSize(fyneSubHeadingSize), s.TextColor(s.Palette.TextMuted), s.NoWrap(true)).Label("filter-loading-message")
				})
			})
			mygoUI.TextInput(m.extras.filterGenreQuery).Placeholder(m.L("Filter genres")).Label(m.L("Filter genres")).Style(s.Width(s.Fill))
			mygoUI.Text(func() string {
				return fmt.Sprintf("%d %s", len(m.extras.filterGenres.Get()), m.L("selected"))
			}).Style(mutedStyle)
			mygoUI.List(m.filteredFilterGenres(), func(name string) string { return name },
				func(name string, _ mygoUI.ListRow) {
					mygoUI.Dynamic(func() {
						checked := mygoUI.NewSignal(slices.Contains(m.extras.filterGenres.Get(), name))
						mygoUI.Checkbox(checked, name).OnChange(func() { m.setGenreSelected(name, checked.Peek()) })
					})
				}).RowHeight(36).Label(m.L("Genres")).Style(s.Width(s.Fill), s.Height(220), scrollbarReserveStyle)
			mygoUI.Row().Style(s.Gap(8)).Children(func() {
				mygoUI.Button(m.L("Select all")).OnClick(func() { m.setVisibleGenres(true) })
				mygoUI.Button(m.L("Unselect all")).OnClick(func() { m.setVisibleGenres(false) })
			})
			mygoUI.Row().Label("album-year-range").Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				mygoUI.Text(m.L("Year label")).Style(mutedStyle, s.NoWrap(true)).Label("album-year-label")
				m.filterYearInput(m.extras.filterMinYear, "from")
				m.filterYearInput(m.extras.filterMaxYear, "to")
			})
			mygoUI.Show(func() bool { return !m.filterYearsValid() }, func() {
				mygoUI.Text(m.L("Year must have four digits")).Style(s.FontSize(fyneSubTextSize), s.TextColor(s.Palette.Danger)).Label("filter-year-error")
			})
			mygoUI.Show(func() bool { return m.route.Peek() != routeFavorites }, func() {
				mygoUI.SelectNamed(m.extras.filterFavorites, []string{"all", "favorite", "unfavorite"}, func(value string) string {
					switch value {
					case "favorite":
						return m.L("Favorites")
					case "unfavorite":
						return m.L("Not favorite")
					default:
						return m.L("All")
					}
				}).Label(m.L("Favorites"))
			})
			mygoUI.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
				mygoUI.Button(m.L("Reset")).OnClick(m.resetFilters)
				mygoUI.Button(m.L("Cancel")).OnClick(func() { m.extras.filterOpen.Set(false) })
				mygoUI.PrimaryButton(m.L("Apply")).Disabled(func() bool { return !m.filterYearsValid() }).OnClick(func() {
					if !m.filterYearsValid() {
						return
					}
					m.extras.filterOpen.Set(false)
					m.reloadFilter(m.route.Peek())
				})
			})
		})
	})
}

func (m *Model) filteredFilterGenres() func() []string {
	return func() []string {
		query := strings.ToLower(strings.TrimSpace(m.extras.filterGenreQuery.Get()))
		var names []string
		for _, genre := range m.genres.Get() {
			if query == "" || strings.Contains(strings.ToLower(genre.Name), query) {
				names = append(names, genre.Name)
			}
		}
		return names
	}
}

func (m *Model) setGenreSelected(name string, selected bool) {
	current := slices.Clone(m.extras.filterGenres.Peek())
	if selected {
		if !slices.Contains(current, name) {
			current = append(current, name)
		}
	} else {
		current = slices.DeleteFunc(current, func(value string) bool { return value == name })
	}
	m.extras.filterGenres.Set(current)
}

func (m *Model) setVisibleGenres(selected bool) {
	visible := m.filteredFilterGenres()()
	current := slices.Clone(m.extras.filterGenres.Peek())
	if selected {
		for _, name := range visible {
			if !slices.Contains(current, name) {
				current = append(current, name)
			}
		}
	} else {
		current = slices.DeleteFunc(current, func(name string) bool { return slices.Contains(visible, name) })
	}
	m.extras.filterGenres.Set(current)
}

func (m *Model) quickSearchDialog() {
	mygoUI.Dialog(m.extras.quickOpen, func(panel mygoUI.Element) {
		panel.Label(m.L("Search Everywhere")).Style(s.Width(640), s.MaxWidth(640), s.Padding(20))
		mygoUI.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			quickInput := mygoUI.TextInput(m.extras.quickQuery).Placeholder(m.L("Search Everywhere")).
				OnChange(m.quickSearchChanged).OnSubmit(m.submitQuickSearch).
				OnKey(func(event mygoUI.KeyEvent) bool {
					switch event.Key {
					case mygoUI.KeyDown:
						m.moveQuickSelection(1)
						return true
					case mygoUI.KeyUp:
						m.moveQuickSelection(-1)
						return true
					}
					return false
				}).Label(m.L("Search Everywhere")).Style(s.Width(s.Fill))
			quickInput.Focus()
			mygoUI.List(m.extras.quickResults, searchResultKey,
				func(result *mediaprovider.SearchResult, r mygoUI.ListRow) {
					r.Element().ContextMenu(func(menu *mygoUI.Menu) { m.searchResultMenu(menu, result) })
					mygoUI.Row().Style(rowStyle).Children(func() {
						m.coverView(func() string { return result.CoverID }, m.searchResultPlaceholder(result),
							func() { m.showCover(result.CoverID) }, nil).
							Label(result.Name).Style(s.Width(42), s.Height(42), s.NoShrink(true))
						mygoUI.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
							mygoUI.Text(result.Name).Style(s.SingleLine(true), s.FontWeight(s.Bold))
							mygoUI.Text(m.searchResultSubtitle(result)).Style(s.SingleLine(true), mutedStyle)
						})
						iconMenuButton(iconMore, m.L("Actions"), func(menu *mygoUI.Menu) { m.searchResultMenu(menu, result) })
					})
				}).RowHeight(52).Select(m.extras.quickSelected).OnActivate(func(result *mediaprovider.SearchResult) {
				m.openQuickSearchResult(result)
			}).RowLabel(func(result *mediaprovider.SearchResult) string { return result.Name }).
				Label(m.L("Search")).Style(s.Width(s.Fill), s.Height(400), scrollbarReserveStyle)
			mygoUI.PrimaryButton(m.L("Close")).OnClick(func() { m.extras.quickOpen.Set(false) })
		})
	})
}
