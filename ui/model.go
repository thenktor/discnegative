package ui

import (
	"context"
	"fmt"
	"image"
	"log"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
	"github.com/thenktor/discnegative/backend/mediaprovider"
	"github.com/thenktor/discnegative/backend/player"
	"github.com/thenktor/discnegative/res"
)

const (
	routeWelcome   = "welcome"
	routeAlbums    = "albums"
	routeArtists   = "artists"
	routeTracks    = "tracks"
	routePlaylists = "playlists"
	routeFavorites = "favorites"
	routeGenres    = "genres"
	routeRadios    = "radios"
	routeSearch    = "search"
	routeSettings  = "settings"
)

type queueItem struct {
	Item  mediaprovider.MediaItem
	Index int
}

type coverImage struct {
	signal *mygoUI.Signal[mygoUI.ImageSource]
	cancel func()
}

// Model contains the state shared by the native MyGo views. Signals are
// created once, outside the view, and are written on the window's main
// thread. Backend callbacks and network requests use Context.Post to get
// back to that thread.
type Model struct {
	App *backend.App

	// TrayVisibilityChanged is installed by main so the settings view can
	// show or hide the native tray icon without owning its lifecycle.
	TrayVisibilityChanged func(bool)

	ctx                    *mygoUI.Context
	started                bool
	closed                 atomic.Bool
	tr                     *translator
	extras                 *modelExtras
	themes                 *themeManager
	monoFamily             string
	uiScaleEffectInstalled bool
	scaleReader            func() float32
	registerFont           func([]byte, string) error
	readFontFile           func(string) ([]byte, error)

	route      *mygoUI.Signal[string]
	connected  *mygoUI.Signal[bool]
	connecting *mygoUI.Signal[bool]
	loading    *mygoUI.Signal[bool]
	status     *mygoUI.Signal[string]
	errorText  *mygoUI.Signal[string]
	loginOpen  *mygoUI.Signal[bool]
	aboutOpen  *mygoUI.Signal[bool]
	queueShow  *mygoUI.Signal[bool]
	rightTab   *mygoUI.Signal[string]

	albums    *mygoUI.Signal[[]*mediaprovider.Album]
	artists   *mygoUI.Signal[[]*mediaprovider.Artist]
	tracks    *mygoUI.Signal[[]*mediaprovider.Track]
	playlists *mygoUI.Signal[[]*mediaprovider.Playlist]
	genres    *mygoUI.Signal[[]*mediaprovider.Genre]
	radios    *mygoUI.Signal[[]*mediaprovider.RadioStation]
	results   *mygoUI.Signal[[]*mediaprovider.SearchResult]

	detailTitle    *mygoUI.Signal[string]
	detailSubtitle *mygoUI.Signal[string]
	detailCoverID  *mygoUI.Signal[string]
	detailKind     *mygoUI.Signal[string]
	detailTab      *mygoUI.Signal[int]

	selectedAlbum    *mygoUI.Signal[string]
	selectedArtist   *mygoUI.Signal[string]
	selectedTrack    *mygoUI.Signal[string]
	selectedPlaylist *mygoUI.Signal[string]
	selectedQueue    *mygoUI.Signal[int]

	query           *mygoUI.Signal[string]
	searchInput     mygoUI.Element
	pageSearchInput mygoUI.Element
	pageSearchRoute string

	nowPlaying           *mygoUI.Signal[mediaprovider.MediaItem]
	nowCoverID           *mygoUI.Signal[string]
	nowBackground        *nowPlayingBackgroundState
	mediaInfo            *mygoUI.Signal[string]
	mediaInfoUpdater     func()
	saveConfigFile       func()
	openSearchResultFunc func(*mediaprovider.SearchResult)
	navigateFunc         func(string)
	openExternalFunc     func(string)
	loadRouteFunc        func(string)
	queue                *mygoUI.Signal[[]queueItem]
	playing              *mygoUI.Signal[bool]
	position             *mygoUI.Signal[float64]
	duration             *mygoUI.Signal[float64]
	seek                 *mygoUI.Signal[float64]
	volume               *mygoUI.Signal[float64]
	shuffle              *mygoUI.Signal[bool]
	loopMode             *mygoUI.Signal[int]
	lyrics               *mygoUI.Signal[*mediaprovider.Lyrics]
	lyricsLoad           *mygoUI.Signal[bool]
	relatedLoad          *mygoUI.Signal[bool]

	queuePercent *mygoUI.Signal[float32]
	canBack      *mygoUI.Signal[bool]
	canForward   *mygoUI.Signal[bool]
	history      []string
	future       []string

	searchIcons     map[string]mygoUI.ImageSource
	loadGeneration  int
	coverGeneration uint64
	coverCancel     context.CancelFunc
	fullCoverLoader func(string, func(image.Image, error)) context.CancelFunc
	covers          map[string]*coverImage
	coverVersion    *mygoUI.Signal[int]

	// Login form state lives outside the dialog so a failed connection does
	// not discard what the user entered.
	loginNickname *mygoUI.Signal[string]
	loginURL      *mygoUI.Signal[string]
	loginAltURL   *mygoUI.Signal[string]
	loginUsername *mygoUI.Signal[string]
	loginPassword *mygoUI.Signal[string]
	loginLegacy   *mygoUI.Signal[bool]
	loginInsecure *mygoUI.Signal[bool]
	loginServerID *mygoUI.Signal[string]

	servers            *mygoUI.Signal[[]*backend.ServerConfig]
	settingsAppearance *mygoUI.Signal[string]
	settingsStartup    *mygoUI.Signal[string]
	settingsNotify     *mygoUI.Signal[bool]
	settingsSaveQueue  *mygoUI.Signal[bool]
	settingsTray       *mygoUI.Signal[bool]
}

func NewModel(app *backend.App) *Model {
	rightTab := "queue"
	if app.Config.Application.SidebarTab == "Lyrics" {
		rightTab = "lyrics"
	}
	m := &Model{
		App:                app,
		tr:                 newTranslator(app.Config.Application.Language),
		route:              mygoUI.NewSignal(routeWelcome),
		connected:          mygoUI.NewSignal(false),
		connecting:         mygoUI.NewSignal(false),
		loading:            mygoUI.NewSignal(false),
		status:             mygoUI.NewSignal(""),
		errorText:          mygoUI.NewSignal(""),
		loginOpen:          mygoUI.NewSignal(false),
		aboutOpen:          mygoUI.NewSignal(false),
		queueShow:          mygoUI.NewSignal(app.Config.Application.ShowSidebar),
		rightTab:           mygoUI.NewSignal(rightTab),
		albums:             mygoUI.NewSignalFunc([]*mediaprovider.Album(nil), nil),
		artists:            mygoUI.NewSignalFunc([]*mediaprovider.Artist(nil), nil),
		tracks:             mygoUI.NewSignalFunc([]*mediaprovider.Track(nil), nil),
		playlists:          mygoUI.NewSignalFunc([]*mediaprovider.Playlist(nil), nil),
		genres:             mygoUI.NewSignalFunc([]*mediaprovider.Genre(nil), nil),
		radios:             mygoUI.NewSignalFunc([]*mediaprovider.RadioStation(nil), nil),
		results:            mygoUI.NewSignalFunc([]*mediaprovider.SearchResult(nil), nil),
		detailTitle:        mygoUI.NewSignal(""),
		detailSubtitle:     mygoUI.NewSignal(""),
		detailCoverID:      mygoUI.NewSignal(""),
		detailKind:         mygoUI.NewSignal(""),
		detailTab:          mygoUI.NewSignal(0),
		selectedAlbum:      mygoUI.NewSignal(""),
		selectedArtist:     mygoUI.NewSignal(""),
		selectedTrack:      mygoUI.NewSignal(""),
		selectedPlaylist:   mygoUI.NewSignal(""),
		selectedQueue:      mygoUI.NewSignal(-1),
		query:              mygoUI.NewSignal(""),
		nowPlaying:         mygoUI.NewSignalFunc[mediaprovider.MediaItem](nil, nil),
		nowCoverID:         mygoUI.NewSignal(""),
		nowBackground:      newNowPlayingBackgroundState(),
		mediaInfo:          mygoUI.NewSignal(""),
		queue:              mygoUI.NewSignalFunc([]queueItem(nil), nil),
		playing:            mygoUI.NewSignal(false),
		position:           mygoUI.NewSignal(0.0),
		duration:           mygoUI.NewSignal(0.0),
		seek:               mygoUI.NewSignal(0.0),
		volume:             mygoUI.NewSignal(float64(app.PlaybackManager.Volume())),
		shuffle:            mygoUI.NewSignal(app.PlaybackManager.IsShuffle()),
		loopMode:           mygoUI.NewSignal(int(app.PlaybackManager.GetLoopMode())),
		lyrics:             mygoUI.NewSignal[*mediaprovider.Lyrics](nil),
		lyricsLoad:         mygoUI.NewSignal(false),
		relatedLoad:        mygoUI.NewSignal(false),
		queuePercent:       mygoUI.NewSignal(float32(20)),
		canBack:            mygoUI.NewSignal(false),
		canForward:         mygoUI.NewSignal(false),
		searchIcons:        make(map[string]mygoUI.ImageSource),
		covers:             make(map[string]*coverImage),
		coverVersion:       mygoUI.NewSignal(0),
		loginNickname:      mygoUI.NewSignal(""),
		loginURL:           mygoUI.NewSignal(""),
		loginAltURL:        mygoUI.NewSignal(""),
		loginUsername:      mygoUI.NewSignal(""),
		loginPassword:      mygoUI.NewSignal(""),
		loginLegacy:        mygoUI.NewSignal(false),
		loginInsecure:      mygoUI.NewSignal(false),
		loginServerID:      mygoUI.NewSignal(""),
		servers:            mygoUI.NewSignalFunc(app.Config.Servers, nil),
		settingsAppearance: mygoUI.NewSignal(app.Config.Theme.Appearance),
		settingsStartup:    mygoUI.NewSignal(app.Config.Application.StartupPage),
		settingsNotify:     mygoUI.NewSignal(app.Config.Application.ShowTrackChangeNotification),
		settingsSaveQueue:  mygoUI.NewSignal(app.Config.Application.SavePlayQueue),
		settingsTray:       mygoUI.NewSignal(app.Config.Application.EnableSystemTray),
	}
	if width := app.Config.Application.SidebarWidthFraction; width > 0 && width < 1 {
		m.queuePercent.Set((1 - float32(width)) * 100)
	}
	m.initExtras()
	m.themes = newThemeManager(app)
	m.initFonts()
	return m
}

func (m *Model) L(text string) string { return m.tr.L(text) }

// Navigate and ShowAbout are used by the native application menus.
func (m *Model) Navigate(route string) { m.navigate(route) }
func (m *Model) ShowAbout()            { m.aboutOpen.Set(true) }

// SaveWindow persists both MyGo's window bounds and DiscNegative's existing
// configuration values. It is called from main-thread window callbacks.
func (m *Model) SaveWindow(width, height int) { m.saveWindow(width, height) }

func (m *Model) post(fn func()) {
	if m.closed.Load() || m.ctx == nil {
		return
	}
	m.ctx.Post(fn)
}

func (m *Model) Close() {
	m.closed.Store(true)
	m.cancelStream()
	if m.extras.pageSearchTimer != nil {
		m.extras.pageSearchTimer.Stop()
	}
	if m.extras.quickTimer != nil {
		m.extras.quickTimer.Stop()
	}
	if m.extras.blankingRelease != nil {
		m.extras.blankingRelease()
		m.extras.blankingRelease = nil
	}
	if m.nowBackground != nil {
		m.nowBackground.close()
	}
	m.coverGeneration++
	if m.coverCancel != nil {
		m.coverCancel()
		m.coverCancel = nil
	}
	for _, cover := range m.covers {
		if cover.cancel != nil {
			cover.cancel()
		}
	}
}

// start installs backend callbacks and restores the current playback state.
// It runs once at the beginning of the native view.
func (m *Model) start(ctx *mygoUI.Context) {
	if m.started {
		return
	}
	m.started = true
	m.ctx = ctx
	pm := m.App.PlaybackManager
	if m.App.UpdateChecker.LatestReleaseURL().String() == "" {
		m.App.UpdateChecker = backend.NewUpdateChecker(m.App.VersionTag(), res.LatestReleaseURL, &m.App.Config.Application.LastCheckedVersion)
	}

	pm.OnSongChange(func(item mediaprovider.MediaItem, _ *mediaprovider.Track) {
		m.post(func() {
			m.setNowPlaying(item)
			m.refreshQueue()
			m.refreshPlayback()
			if m.rightTab.Peek() == "lyrics" || m.route.Peek() == routeNowPlaying {
				m.fetchLyrics()
			}
			if m.route.Peek() == routeNowPlaying {
				m.updateRelated()
			}
			m.scrollToCurrentQueue()
			m.showTrackNotification(item)
		})
	})
	pm.OnRadioMetadataChange(func(_, _, _ string) {
		m.post(func() { m.setNowPlaying(pm.NowPlaying()) })
	})
	pm.OnQueueChange(func() { m.post(m.refreshQueue) })
	pm.OnPlayTimeUpdate(func(cur, total float64, seeked bool) {
		m.post(func() { m.handlePlayTimeUpdate(cur, total, seeked) })
	})
	pm.OnPlaying(func() {
		m.post(func() {
			m.playing.Set(true)
			m.extras.playbackState.Set(int(player.Playing))
			m.refreshMediaInfo()
		})
	})
	pm.OnPaused(func() {
		m.post(func() {
			m.playing.Set(false)
			m.extras.playbackState.Set(int(player.Paused))
			m.refreshMediaInfo()
		})
	})
	pm.OnStopped(func() {
		m.post(func() {
			m.playing.Set(false)
			m.extras.playbackState.Set(int(player.Stopped))
			m.position.Set(0)
			m.seek.Set(0)
			m.refreshMediaInfo()
		})
	})
	pm.OnVolumeChange(func(v int) { m.post(func() { m.volume.Set(float64(v)) }) })
	pm.OnShuffleChange(func(v bool) { m.post(func() { m.shuffle.Set(v) }) })
	pm.OnLoopModeChange(func(v backend.LoopMode) { m.post(func() { m.loopMode.Set(int(v)) }) })

	m.App.UpdateChecker.OnUpdatedVersionFound = func() {
		tag := m.App.UpdateChecker.VersionTagFound()
		m.post(func() { m.handleUpdatedVersionFound(tag) })
	}

	m.App.ServerManager.OnServerConnected(func(conf *backend.ServerConfig) {
		m.post(func() {
			m.connecting.Set(false)
			m.connected.Set(true)
			m.loginOpen.Set(false)
			m.errorText.Set("")
			m.status.Set(fmt.Sprintf("%s · %s", conf.Nickname, m.App.ServerManager.LoggedInUser))
			if m.App.Config.Application.SavePlayQueue {
				go func() {
					if err := m.App.LoadSavedPlayQueue(); err != nil {
						log.Printf("failed to restore play queue: %v", err)
					}
				}()
			}
			m.finishServerConnection(conf)
		})
	})
	m.App.ServerManager.OnLogout(func() {
		m.post(func() {
			m.connected.Set(false)
			m.status.Set("")
			m.route.Set(routeWelcome)
			m.clearLibrary()
			m.extras.pages = make(map[string]*pageState)
			m.history = nil
			m.future = nil
			m.unselectAll()
			m.loginOpen.Set(true)
		})
	})

	// The view itself must not write signals. Restoration and the initial
	// connection therefore run as the first posted main-thread handler.
	ctx.Post(func() {
		m.setNowPlaying(pm.NowPlaying())
		m.refreshQueue()
		m.refreshPlayback()
		if conf := m.App.ServerManager.GetDefaultServer(); conf != nil {
			password, err := m.App.ServerManager.GetServerPassword(conf.ID)
			if err != nil && m.App.Config.Application.EnablePasswordStorage {
				log.Printf("could not read server password: %v", err)
			}
			m.connect(conf, password)
		} else {
			m.route.Set(routeWelcome)
		}
	})
}

func (m *Model) startupRoute() string {
	switch m.App.Config.Application.StartupPage {
	case "Artists":
		return routeArtists
	case "Favorites":
		return routeFavorites
	case "Playlists":
		return routePlaylists
	case "All Tracks":
		return routeTracks
	default:
		return routeAlbums
	}
}

func (m *Model) refreshMediaInfo() {
	if m.mediaInfoUpdater != nil {
		m.mediaInfoUpdater()
		return
	}
	m.updateMediaInfo()
}

func (m *Model) handlePlayTimeUpdate(cur, total float64, seeked bool) {
	m.position.Set(cur)
	m.duration.Set(total)
	m.updateSeek(cur, total)
	m.updateCurrentLyric(cur)
	m.refreshMediaInfo()
}

func (m *Model) setNowPlaying(item mediaprovider.MediaItem) {
	previousID := ""
	if previous := m.nowPlaying.Peek(); previous != nil {
		previousID = previous.Metadata().ID
	}
	m.nowPlaying.Set(item)
	m.lyrics.Set(nil)
	m.extras.lyricsGeneration++
	m.lyricsLoad.Set(false)
	m.extras.currentLyric.Set(-1)
	if item == nil || item.Metadata().ID != previousID {
		m.extras.relatedGeneration++
		m.relatedLoad.Set(false)
		m.extras.related.Set(nil)
	}
	if item == nil {
		m.nowCoverID.Set("")
		m.updateNowPlayingBackground(false)
		m.refreshMediaInfo()
		return
	}
	m.nowCoverID.Set(item.Metadata().CoverArtID)
	m.updateNowPlayingBackground(false)
	m.refreshMediaInfo()
}

func (m *Model) refreshPlayback() {
	status := m.App.PlaybackManager.PlaybackStatus()
	m.playing.Set(status.State == player.Playing)
	m.extras.playbackState.Set(int(status.State))
	m.position.Set(status.TimePos)
	m.duration.Set(status.Duration)
	m.updateSeek(status.TimePos, status.Duration)
	m.volume.Set(float64(m.App.PlaybackManager.Volume()))
	m.shuffle.Set(m.App.PlaybackManager.IsShuffle())
	m.loopMode.Set(int(m.App.PlaybackManager.GetLoopMode()))
}

func (m *Model) updateSeek(position, duration float64) {
	if duration > 0 {
		m.seek.Set(100 * position / duration)
	} else {
		m.seek.Set(0)
	}
}

func (m *Model) refreshQueue() {
	items := m.App.PlaybackManager.GetActivePlayQueue()
	rows := make([]queueItem, len(items))
	for i, item := range items {
		rows[i] = queueItem{Item: item, Index: i}
	}
	m.queue.Set(rows)
}

func (m *Model) clearLibrary() {
	m.albums.Set(nil)
	m.artists.Set(nil)
	m.tracks.Set(nil)
	m.playlists.Set(nil)
	m.genres.Set(nil)
	m.radios.Set(nil)
	m.results.Set(nil)
	m.detailTitle.Set("")
	m.detailSubtitle.Set("")
	m.detailCoverID.Set("")
	m.extras.detailAlbum.Set(nil)
	m.extras.detailArtist.Set(nil)
	m.extras.detailPlaylist.Set(nil)
	m.extras.detailFavorite.Set(false)
	m.extras.topTracks.Set(nil)
	m.extras.libraries.Set(nil)
	m.extras.related.Set(nil)
	m.lyrics.Set(nil)
}

func (m *Model) navigate(route string) {
	if route == "" {
		return
	}
	current := m.route.Peek()
	if current == route {
		m.loadRoute(route)
		m.routeShown(route)
		return
	}
	if current != "" {
		m.savePageState(current)
		m.clearRouteContent()
	}
	if current != "" && current != routeWelcome {
		m.history = append(m.history, current)
	}
	m.future = nil
	m.detailTab.Set(0)
	m.route.Set(route)
	m.updateHistoryButtons()
	if !m.restorePageState(route) {
		m.loadRoute(route)
	}
	m.routeShown(route)
}

func (m *Model) back() {
	if len(m.history) == 0 {
		return
	}
	m.savePageState(m.route.Peek())
	m.clearRouteContent()
	last := len(m.history) - 1
	route := m.history[last]
	m.history = m.history[:last]
	m.future = append(m.future, m.route.Peek())
	m.detailTab.Set(0)
	m.route.Set(route)
	m.updateHistoryButtons()
	if !m.restorePageState(route) {
		m.loadRoute(route)
	}
	m.routeShown(route)
}

func (m *Model) forward() {
	if len(m.future) == 0 {
		return
	}
	m.savePageState(m.route.Peek())
	m.clearRouteContent()
	last := len(m.future) - 1
	route := m.future[last]
	m.future = m.future[:last]
	m.history = append(m.history, m.route.Peek())
	m.detailTab.Set(0)
	m.route.Set(route)
	m.updateHistoryButtons()
	if !m.restorePageState(route) {
		m.loadRoute(route)
	}
	m.routeShown(route)
}

func (m *Model) updateHistoryButtons() {
	m.canBack.Set(len(m.history) > 0)
	m.canForward.Set(len(m.future) > 0)
}

func (m *Model) refresh() {
	route := m.route.Peek()
	m.reloadRoute(route)
	if route == routeNowPlaying {
		m.routeShown(route)
	}
	m.refreshPlayback()
	m.refreshQueue()
}

func (m *Model) connect(conf *backend.ServerConfig, password string) {
	if conf == nil {
		m.loginOpen.Set(true)
		return
	}
	m.connecting.Set(true)
	m.errorText.Set("")
	m.status.Set(m.L("Connecting to") + " " + conf.Nickname)
	go func() {
		err := m.App.ServerManager.ConnectToServer(conf, password)
		if err != nil {
			m.post(func() {
				m.connecting.Set(false)
				m.errorText.Set(err.Error())
				m.status.Set("")
				m.showServerDialog(conf, password)
			})
		}
	}()
}

func (m *Model) submitLogin() {
	nickname := strings.TrimSpace(m.loginNickname.Peek())
	hostname := strings.TrimSpace(m.loginURL.Peek())
	username := strings.TrimSpace(m.loginUsername.Peek())
	if hostname == "" || username == "" {
		m.errorText.Set(m.L("URL") + " and " + m.L("Username") + " are required")
		return
	}
	connection := backend.ServerConnection{
		ServerType:    backend.ServerTypeSubsonic,
		Hostname:      hostname,
		AltHostname:   strings.TrimSpace(m.loginAltURL.Peek()),
		Username:      username,
		LegacyAuth:    m.loginLegacy.Peek(),
		SkipSSLVerify: m.loginInsecure.Peek(),
	}
	password := m.loginPassword.Peek()
	if id := m.loginServerID.Peek(); id != "" {
		for _, conf := range m.App.Config.Servers {
			if conf.ID.String() == id {
				conf.Nickname = nickname
				conf.ServerConnection = connection
				if m.App.Config.Application.EnablePasswordStorage {
					if err := m.App.ServerManager.SetServerPassword(conf, password); err != nil {
						log.Printf("could not save server password: %v", err)
					}
				}
				m.App.SaveConfigFile()
				m.servers.Set(m.App.Config.Servers)
				m.connect(conf, password)
				return
			}
		}
	}
	if nickname == "" {
		nickname = hostname
	}
	conf := m.App.ServerManager.AddServer(nickname, connection)
	if m.App.Config.Application.EnablePasswordStorage {
		if err := m.App.ServerManager.SetServerPassword(conf, password); err != nil {
			log.Printf("could not save server password: %v", err)
		}
	}
	m.App.SaveConfigFile()
	m.servers.Set(m.App.Config.Servers)
	m.connect(conf, password)
}

func (m *Model) showServerDialog(conf *backend.ServerConfig, password string) {
	m.loginServerID.Set(conf.ID.String())
	m.loginNickname.Set(conf.Nickname)
	m.loginURL.Set(conf.Hostname)
	m.loginAltURL.Set(conf.AltHostname)
	m.loginUsername.Set(conf.Username)
	m.loginLegacy.Set(conf.LegacyAuth)
	m.loginInsecure.Set(conf.SkipSSLVerify)
	m.loginPassword.Set(password)
	m.loginOpen.Set(true)
}

func (m *Model) editServer(conf *backend.ServerConfig) {
	password, _ := m.App.ServerManager.GetServerPassword(conf.ID)
	m.showServerDialog(conf, password)
}

func (m *Model) newServer() {
	m.loginServerID.Set("")
	m.loginNickname.Set("")
	m.loginURL.Set("")
	m.loginAltURL.Set("")
	m.loginUsername.Set("")
	m.loginPassword.Set("")
	m.loginLegacy.Set(false)
	m.loginInsecure.Set(false)
	m.loginOpen.Set(true)
}

type replayGainSetter interface {
	SetReplayGainMode(player.ReplayGainMode)
}

func applyReplayGainMode(config backend.ReplayGainConfig, setter replayGainSetter, mode player.ReplayGainMode) {
	if config.Mode == backend.ReplayGainAuto && setter != nil {
		setter.SetReplayGainMode(mode)
	}
}

func replayGainModeForRoute(route string) player.ReplayGainMode {
	kind, _, _ := strings.Cut(route, ":")
	if kind == "album" {
		return player.ReplayGainAlbum
	}
	return player.ReplayGainTrack
}

func replayGainModeForMedia(kind string, shuffle bool) player.ReplayGainMode {
	switch kind {
	case "album":
		return player.ReplayGainAlbum
	case "artist":
		if !shuffle {
			return player.ReplayGainAlbum
		}
	}
	return player.ReplayGainTrack
}

func (m *Model) setReplayGainMode(mode player.ReplayGainMode) {
	if m.App == nil || m.App.Config == nil || m.App.PlaybackManager == nil {
		return
	}
	applyReplayGainMode(m.App.Config.ReplayGain, m.App.PlaybackManager, mode)
}

func (m *Model) setReplayGainModeForRoute() {
	route := ""
	if m.route != nil {
		route = m.route.Peek()
	}
	m.setReplayGainMode(replayGainModeForRoute(route))
}

func (m *Model) setReplayGainModeForMedia(kind string, shuffle bool) {
	m.setReplayGainMode(replayGainModeForMedia(kind, shuffle))
}

func (m *Model) playTracks(tracks []*mediaprovider.Track, trackID string) {
	index := 0
	for i, track := range tracks {
		if track.ID == trackID {
			index = i
			break
		}
	}
	m.App.PlaybackManager.LoadTracksAndPlayAtIdx(tracks, m.shuffle.Peek(), index)
	m.setReplayGainModeForRoute()
}

func (m *Model) playAlbum(id string) {
	go func() {
		if err := m.App.PlaybackManager.PlayAlbum(id, 0, false); err != nil {
			m.post(func() { m.errorText.Set(err.Error()) })
		}
	}()
}

func (m *Model) playPlaylist(id string) {
	shuffle := m.shuffle.Peek()
	go func() {
		if err := m.App.PlaybackManager.PlayPlaylist(id, 0, shuffle); err != nil {
			m.post(func() { m.errorText.Set(err.Error()) })
		}
	}()
}

func (m *Model) enqueueTracks(tracks []*mediaprovider.Track, mode backend.InsertQueueMode) {
	m.App.PlaybackManager.LoadTracks(tracks, mode, false)
}

func (m *Model) showTrackNotification(item mediaprovider.MediaItem) {
	if item == nil || !m.App.Config.Application.ShowTrackChangeNotification {
		return
	}
	item = item.Copy()
	meta := item.Metadata()
	go func() {
		var image []byte
		if meta.CoverArtID != "" {
			if path, err := m.App.ImageManager.GetCoverArtPath(meta.CoverArtID); err == nil {
				image, _ = os.ReadFile(path)
			}
		}
		n := mygo.NewNotification(mygo.NotificationOptions{
			ID:    "now-playing",
			Title: meta.Name,
			Body:  strings.Join(meta.Artists, ", "),
			Image: image,
		})
		if err := n.Show(); err != nil {
			log.Printf("notification: %v", err)
		}
	}()
}

func (m *Model) fetchLyrics() {
	m.extras.lyricsGeneration++
	generation := m.extras.lyricsGeneration
	track, ok := m.nowPlaying.Peek().(*mediaprovider.Track)
	if !ok || track == nil {
		m.lyrics.Set(nil)
		m.lyricsLoad.Set(false)
		m.extras.currentLyric.Set(-1)
		return
	}
	m.lyricsLoad.Set(true)
	m.lyrics.Set(nil)
	m.extras.currentLyric.Set(-1)
	m.App.LyricsManager.FetchLyricsAsync(track, func(id string, lyrics *mediaprovider.Lyrics) {
		m.post(func() {
			if generation != m.extras.lyricsGeneration {
				return
			}
			current, _ := m.nowPlaying.Peek().(*mediaprovider.Track)
			if current != nil && current.ID == id {
				m.lyrics.Set(lyrics)
				m.lyricsLoad.Set(false)
				if lyrics == nil {
					m.extras.currentLyric.Set(-1)
				}
				m.updateCurrentLyric(m.position.Peek())
			}
		})
	})
}

// cover returns a binding for an encoded cover ID. Cache signals are
// created in a posted handler, never while a row or other view is made, so
// virtualized rows can come and go without disposing the shared cache.
func (m *Model) cover(id func() string) func() mygoUI.ImageSource {
	return func() mygoUI.ImageSource {
		m.coverVersion.Get()
		coverID := id()
		if coverID == "" {
			return nil
		}
		cover, ok := m.covers[coverID]
		if !ok {
			cover = &coverImage{}
			m.covers[coverID] = cover
			m.post(func() { m.initializeCover(coverID, cover) })
		}
		if cover.signal == nil {
			return nil
		}
		return cover.signal.Get()
	}
}

func (m *Model) initializeCover(id string, cover *coverImage) {
	if cover.signal != nil {
		return
	}
	cover.signal = mygoUI.NewSignal[mygoUI.ImageSource](nil)
	m.coverVersion.Update(func(v int) int { return v + 1 })
	cover.cancel = m.App.ImageManager.GetCoverThumbnailAsync(id, func(img image.Image, err error) {
		if err != nil {
			m.post(func() { m.fallbackPlaylistCover(id) })
			log.Printf("cover %s: %v", id, err)
			return
		}
		m.post(func() { cover.signal.Set(mygoUI.NewBitmap(img)) })
	})
}

func (m *Model) fallbackPlaylistCover(id string) {
	kind, _, _ := strings.Cut(m.route.Peek(), ":")
	if kind != "playlist" {
		return
	}
	playlist := m.extras.detailPlaylist.Peek()
	if playlist == nil || playlist.CoverArtID == "" || playlist.CoverArtID != id || id == playlist.ID {
		return
	}
	if m.detailCoverID.Peek() != id {
		return
	}
	m.detailCoverID.Set(playlist.ID)
}

func (m *Model) dynamicCover(id *mygoUI.Signal[string]) func() mygoUI.ImageSource {
	return m.cover(func() string { return id.Get() })
}

func (m *Model) windowTitle() string {
	if item := m.nowPlaying.Get(); item != nil {
		meta := item.Metadata()
		artist := strings.Join(meta.Artists, ", ")
		if artist != "" {
			return fmt.Sprintf("%s – %s · %s", meta.Name, artist, res.DisplayName)
		}
		return fmt.Sprintf("%s · %s", meta.Name, res.DisplayName)
	}
	return res.DisplayName
}

func (m *Model) saveWindow(width, height int) {
	if width > 0 {
		m.App.Config.Application.WindowWidth = width
	}
	if height > 0 {
		m.App.Config.Application.WindowHeight = height
	}
	m.App.Config.Application.ShowSidebar = m.queueShow.Peek()
	if m.rightTab.Peek() == "lyrics" {
		m.App.Config.Application.SidebarTab = "Lyrics"
	} else {
		m.App.Config.Application.SidebarTab = "Play Queue"
	}
	if width > 0 {
		fraction := 1 - float64(m.queuePercent.Peek())/100
		m.App.Config.Application.SidebarWidthFraction = min(1.0, max(0.0, fraction))
	}
	m.App.SaveConfigFile()
}

func formatDuration(seconds float64) string {
	if seconds < 0 {
		seconds = 0
	}
	value := int(seconds + 0.5)
	minutes := value / 60
	seconds = float64(value % 60)
	return fmt.Sprintf("%d:%02d", minutes, int(seconds))
}

func formatTrackDuration(duration time.Duration) string {
	return formatDuration(duration.Seconds())
}
