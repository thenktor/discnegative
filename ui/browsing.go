package ui

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

var trackSortOptions = []string{
	"", "Title (A-Z)", "Title (Z-A)", "Artist (A-Z)", "Album (A-Z)",
	"Duration (shortest)", "Duration (longest)", "Play count", "Last played", "Rating", "Track number",
}

var availableColumns = []string{"Artist", "Album", "Time", "Plays", "Favorite", "Rating"}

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
	m.App.SaveConfigFile()
}

func (m *Model) sortMenu(label string, options []string, selected *mygoUI.Signal[string], apply func(string)) {
	mygoUI.MenuButton(label, func(menu *mygoUI.Menu) {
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
	m.loadRoute(m.route.Peek())
}

func (m *Model) setArtistSort(order string) {
	m.extras.artistSort.Set(order)
	m.App.Config.ArtistsPage.SortOrder = order
	m.App.SaveConfigFile()
	m.loadRoute(m.route.Peek())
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
	mygoUI.Row().Style(s.Gap(2)).Children(func() {
		for _, mode := range []string{"grid", "list"} {
			mode := mode
			label := m.L("Grid")
			if mode == "list" {
				label = m.L("List")
			}
			mygoUI.Button(label).Style(s.Dynamic(func() s.Attr {
				if m.extras.viewMode.Get() == mode {
					return s.Of(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
				}
				return s.Attr{}
			})).OnClick(func() { m.setViewMode(mode) })
		}
	})
}

func (m *Model) pageSearchField(route string) {
	m.pageSearchRoute = route
	mygoUI.TextInput(m.extras.pageQuery).Placeholder(m.L("Search page")).
		OnChange(func() { m.pageSearchChanged(route) }).OnSubmit(func() { m.loadRoute(route) }).
		Label(m.L("Search page")).Ref(&m.pageSearchInput).Style(s.Width(220))
}

func (m *Model) browsingControls(route string) {
	kind, _, _ := strings.Cut(route, ":")
	mygoUI.Row().Style(s.Width(s.Fill), s.Padding(4, 16, 8, 16), s.Gap(6), s.Wrap(true), s.Align(s.Center), s.Background(s.Palette.Surface)).Children(func() {
		m.pageSearchField(route)
		switch kind {
		case routeAlbums, "genre", routeFavorites:
			if kind == routeAlbums {
				mygoUI.PrimaryButton(func() string {
					if m.extras.settingsPlayInOrder.Get() {
						return m.L("Play albums")
					}
					return m.L("Shuffle albums")
				}).OnClick(func() { m.playAllAlbums(!m.extras.settingsPlayInOrder.Peek()) })
				mygoUI.MenuButton(m.L("Play random"), func(menu *mygoUI.Menu) {
					menu.Item(m.L("Tracks")).OnClick(func() { m.playRandomTracks("") })
					menu.Item(m.L("Albums")).OnClick(func() { m.playRandomAlbums("") })
				})
			}
			if kind == routeFavorites {
				mygoUI.PrimaryButton(m.L("Play")).OnClick(func() { m.playVisibleTracks(false) })
				mygoUI.Button(m.L("Shuffle")).OnClick(func() { m.playVisibleTracks(true) })
			}
			m.sortMenu(m.L("Sort"), m.albumSortOrders(), m.extras.albumSort, m.setAlbumSort)
			mygoUI.Button(m.L("Album filters")).OnClick(func() {
				m.extras.filterOpen.Set(true)
				m.ensureGenres()
			})
			m.viewModeButtons()
			mygoUI.Show(func() bool { return m.extras.viewMode.Get() == "grid" }, func() {
				mygoUI.Slider(m.extras.cardSizeSlider, 150, 350).Label(m.L("Card size")).Style(s.Width(120)).OnChange(func() {
					size := float32(m.extras.cardSizeSlider.Peek())
					m.extras.cardSize.Set(size)
					m.App.Config.GridView.CardSize = size
					m.App.SaveConfigFile()
					m.rememberPageControls(route)
				})
			})
		case routeArtists:
			m.sortMenu(m.L("Sort"), m.artistSortOrders(), m.extras.artistSort, m.setArtistSort)
		case routeTracks, "album", "playlist":
			if kind == routeTracks {
				mygoUI.PrimaryButton(m.L("Play")).OnClick(func() { m.playVisibleTracks(false) })
				mygoUI.Button(m.L("Shuffle")).OnClick(func() { m.playVisibleTracks(true) })
				mygoUI.Button(m.L("Play random")).OnClick(func() { m.playRandomTracks("") })
			}
			m.sortMenu(m.L("Sort"), trackSortOptions, m.extras.trackSort, m.setTrackSort)
			mygoUI.Button(m.L("Columns")).OnClick(func() { m.extras.columnsOpen.Set(true) })
		case routePlaylists:
			m.viewModeButtons()
		case "artist":
			m.sortMenu(m.L("Discography"), []string{"Year (ascending)", "Year (descending)", "Name (A-Z)"}, m.extras.discographySort, m.setDiscographySort)
			m.sortMenu(m.L("Sort tracks"), trackSortOptions, m.extras.trackSort, m.setTrackSort)
			mygoUI.Button(m.L("Columns")).OnClick(func() { m.extras.columnsOpen.Set(true) })
			m.viewModeButtons()
		}
	})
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
	if m.extras.pageSearchTimer != nil {
		m.extras.pageSearchTimer.Stop()
	}
	m.extras.pageSearchTimer = time.AfterFunc(350*time.Millisecond, func() {
		m.post(func() {
			if m.route.Peek() == route {
				m.loadRoute(route)
			}
		})
	})
}

func (m *Model) ensureGenres() {
	if len(m.genres.Peek()) > 0 {
		return
	}
	go func() {
		genres, err := m.App.ServerManager.Server.GetGenres()
		m.post(func() {
			if err != nil {
				m.actionDone(m.L("Genres"), err)
				return
			}
			m.genres.Set(genres)
		})
	}()
}

func (m *Model) albumFilterOptions() mediaprovider.AlbumFilterOptions {
	options := mediaprovider.AlbumFilterOptions{}
	options.MinYear, _ = strconv.Atoi(m.extras.filterMinYear.Peek())
	options.MaxYear, _ = strconv.Atoi(m.extras.filterMaxYear.Peek())
	if genre := m.extras.filterGenre.Peek(); genre != "" {
		options.Genres = []string{genre}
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
	m.extras.filterGenre.Set("")
	m.extras.filterMinYear.Set("")
	m.extras.filterMaxYear.Set("")
	m.extras.filterFavorites.Set("all")
	m.loadRoute(m.route.Peek())
}

func (m *Model) showAlbumYears() bool {
	if m.route.Peek() == routeFavorites {
		return m.extras.settingsShowFavoriteYears.Get()
	}
	return m.extras.settingsShowYears.Get()
}

func (m *Model) filteredTracks(items *mygoUI.Signal[[]*mediaprovider.Track]) func() []*mediaprovider.Track {
	return func() []*mediaprovider.Track {
		query := strings.ToLower(strings.TrimSpace(m.extras.pageQuery.Get()))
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

func lessTrack(a, b *mediaprovider.Track, order string) bool {
	switch order {
	case "Title (A-Z)":
		return strings.ToLower(a.Title) < strings.ToLower(b.Title)
	case "Title (Z-A)":
		return strings.ToLower(a.Title) > strings.ToLower(b.Title)
	case "Artist (A-Z)":
		return strings.ToLower(strings.Join(a.ArtistNames, " ")) < strings.ToLower(strings.Join(b.ArtistNames, " "))
	case "Album (A-Z)":
		return strings.ToLower(a.Album) < strings.ToLower(b.Album)
	case "Duration (shortest)":
		return a.Duration < b.Duration
	case "Duration (longest)":
		return a.Duration > b.Duration
	case "Play count":
		return a.PlayCount > b.PlayCount
	case "Last played":
		return a.LastPlayed.After(b.LastPlayed)
	case "Rating":
		return a.Rating > b.Rating
	case "Track number":
		if a.DiscNumber != b.DiscNumber {
			return a.DiscNumber < b.DiscNumber
		}
		return a.TrackNumber < b.TrackNumber
	default:
		return false
	}
}

func (m *Model) filteredAlbums(items *mygoUI.Signal[[]*mediaprovider.Album]) func() []*mediaprovider.Album {
	return func() []*mediaprovider.Album {
		query := strings.ToLower(strings.TrimSpace(m.extras.pageQuery.Get()))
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
		query := strings.ToLower(strings.TrimSpace(m.extras.pageQuery.Get()))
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
			if query == "" || strings.Contains(strings.ToLower(playlist.Name), query) || strings.Contains(strings.ToLower(playlist.Description), query) {
				playlists = append(playlists, playlist)
			}
		}
		sort.SliceStable(playlists, func(i, j int) bool { return strings.ToLower(playlists[i].Name) < strings.ToLower(playlists[j].Name) })
		return playlists
	}
}

func (m *Model) openQuickSearch() {
	m.extras.quickQuery.Set("")
	m.extras.quickResults.Set(nil)
	m.extras.quickOpen.Set(true)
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
		m.extras.quickResults.Set(nil)
		return
	}
	go func() {
		results, err := m.App.ServerManager.Server.SearchAll(query, 50)
		m.post(func() {
			if generation != m.extras.quickGeneration {
				return
			}
			if err != nil {
				m.actionDone(m.L("Search"), err)
				return
			}
			m.extras.quickResults.Set(results)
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
				visible := mygoUI.NewSignal(m.columnVisiblePeek(name))
				mygoUI.Checkbox(visible, m.L(name)).OnChange(func() { m.toggleColumn(name) })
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
			options := []string{""}
			for _, genre := range m.genres.Peek() {
				options = append(options, genre.Name)
			}
			mygoUI.SelectNamed(m.extras.filterGenre, options, func(value string) string {
				if value == "" {
					return m.L("All")
				}
				return value
			}).Label(m.L("Genre"))
			mygoUI.TextInput(m.extras.filterMinYear).Placeholder(m.L("Year (ascending)")).Label(m.L("Min year")).Style(s.Width(s.Fill))
			mygoUI.TextInput(m.extras.filterMaxYear).Placeholder(m.L("Year (descending)")).Label(m.L("Max year")).Style(s.Width(s.Fill))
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
			mygoUI.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
				mygoUI.Button(m.L("Reset")).OnClick(m.resetFilters)
				mygoUI.Button(m.L("Cancel")).OnClick(func() { m.extras.filterOpen.Set(false) })
				mygoUI.PrimaryButton(m.L("Apply")).OnClick(func() {
					m.extras.filterOpen.Set(false)
					m.loadRoute(m.route.Peek())
				})
			})
		})
	})
}

func (m *Model) quickSearchDialog() {
	mygoUI.Dialog(m.extras.quickOpen, func(panel mygoUI.Element) {
		panel.Label(m.L("Search Everywhere")).Style(s.Width(640), s.MaxWidth(640), s.Padding(20))
		mygoUI.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			quickInput := mygoUI.TextInput(m.extras.quickQuery).Placeholder(m.L("Search Everywhere")).
				OnChange(m.quickSearchChanged).OnSubmit(m.runQuickSearch).Label(m.L("Search Everywhere")).Style(s.Width(s.Fill))
			quickInput.Focus()
			mygoUI.List(m.extras.quickResults, func(result *mediaprovider.SearchResult) string {
				return fmt.Sprintf("%d:%s", result.Type, result.ID)
			}, func(result *mediaprovider.SearchResult, r mygoUI.ListRow) {
				r.Element().ContextMenu(func(menu *mygoUI.Menu) { m.searchResultMenu(menu, result) })
				mygoUI.Row().Style(rowStyle).Children(func() {
					mygoUI.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						mygoUI.Text(result.Name).Style(s.SingleLine(true), s.FontWeight(s.Bold))
						mygoUI.Text(m.L(result.Type.String())+" · "+result.ArtistName).Style(s.SingleLine(true), mutedStyle)
					})
					iconMenuButton(iconMore, m.L("Actions"), func(menu *mygoUI.Menu) { m.searchResultMenu(menu, result) })
				})
			}).RowHeight(52).OnActivate(func(result *mediaprovider.SearchResult) {
				m.extras.quickOpen.Set(false)
				m.openSearchResult(result)
			}).RowLabel(func(result *mediaprovider.SearchResult) string { return result.Name }).
				Label(m.L("Search")).Style(s.Width(s.Fill), s.Height(400))
			mygoUI.PrimaryButton(m.L("Close")).OnClick(func() { m.extras.quickOpen.Set(false) })
		})
	})
}
