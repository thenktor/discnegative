package ui

import (
	"strconv"
	"time"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

const routeNowPlaying = "nowplaying"

type streamControl struct {
	done chan struct{}
	more chan struct{}
}

type pageState struct {
	scroll *mygoUI.ScrollState
	loaded bool

	albums    []*mediaprovider.Album
	artists   []*mediaprovider.Artist
	tracks    []*mediaprovider.Track
	playlists []*mediaprovider.Playlist
	genres    []*mediaprovider.Genre
	radios    []*mediaprovider.RadioStation
	results   []*mediaprovider.SearchResult

	detailTitle          string
	detailSubtitle       string
	detailCoverID        string
	detailKind           string
	detailAlbum          *mediaprovider.Album
	detailArtist         *mediaprovider.Artist
	detailPlaylist       *mediaprovider.Playlist
	detailArtistInfo     *mediaprovider.ArtistInfo
	detailArtistImage    mygoUI.ImageSource
	detailFavorite       bool
	topTracks            []*mediaprovider.Track
	related              []mediaprovider.MediaItem
	currentLyric         int
	tab                  int
	query                string
	albumSort            string
	artistSort           string
	discographySort      string
	trackSort            string
	genreSort            string
	playlistSort         string
	filterGenres         []string
	filterMinYear        string
	filterMaxYear        string
	filterFav            string
	viewMode             string
	cardSize             float32
	showYears            bool
	showFavoriteYears    bool
	compact              bool
	columns              []string
	partial              bool
	collapsedAlbumGroups map[string]bool
	searchBase           *pageState
}

type infoLink struct {
	Label string
	URL   string
}

// modelExtras contains state added during the feature-parity migration. It
// is initialized outside the view, like the original model signals.
type modelExtras struct {
	pages        map[string]*pageState
	activeStream *streamControl
	hasMore      *mygoUI.Signal[bool]

	libraries         *mygoUI.Signal[[]mediaprovider.Library]
	selectedLibrary   *mygoUI.Signal[string]
	detailAlbum       *mygoUI.Signal[*mediaprovider.Album]
	detailArtist      *mygoUI.Signal[*mediaprovider.Artist]
	detailPlaylist    *mygoUI.Signal[*mediaprovider.Playlist]
	detailArtistInfo  *mygoUI.Signal[*mediaprovider.ArtistInfo]
	detailArtistImage *mygoUI.Signal[mygoUI.ImageSource]
	detailFavorite    *mygoUI.Signal[bool]

	trackSelection       *mygoUI.Set[string]
	albumSelection       *mygoUI.Set[string]
	collapsedAlbumGroups *mygoUI.Set[string]
	artistSelection      *mygoUI.Set[string]
	playlistSelection    *mygoUI.Set[string]
	queueSelection       *mygoUI.Set[int]
	relatedSelection     *mygoUI.Set[int]
	trackListElement     *mygoUI.ListElement[*mediaprovider.Track, string]
	queueListElement     *mygoUI.ListElement[queueItem, int]
	lyricsListElement    *mygoUI.ListElement[lyricLineItem, int]
	queueScroll          *mygoUI.ScrollState
	relatedScroll        *mygoUI.ScrollState
	lyricsScroll         *mygoUI.ScrollState

	related           *mygoUI.Signal[[]mediaprovider.MediaItem]
	playbackState     *mygoUI.Signal[int]
	currentLyric      *mygoUI.Signal[int]
	lyricsGeneration  int
	relatedGeneration int
	lastVolume        *mygoUI.Signal[float64]
	endless           *mygoUI.Signal[bool]
	blankingRelease   func()

	infoOpen     *mygoUI.Signal[bool]
	infoTrack    *mygoUI.Signal[*mediaprovider.Track]
	infoLinks    *mygoUI.Signal[[]infoLink]
	infoTitle    *mygoUI.Signal[string]
	infoBody     *mygoUI.Signal[string]
	infoCoverID  *mygoUI.Signal[string]
	infoImage    *mygoUI.Signal[mygoUI.ImageSource]
	infoURL      *mygoUI.Signal[string]
	infoCopyText *mygoUI.Signal[string]
	infoKind     *mygoUI.Signal[string]

	playlistEditOpen    *mygoUI.Signal[bool]
	playlistEditID      *mygoUI.Signal[string]
	playlistEditOwner   *mygoUI.Signal[string]
	playlistName        *mygoUI.Signal[string]
	playlistDescription *mygoUI.Signal[string]
	playlistPublic      *mygoUI.Signal[bool]
	playlistDeleteOpen  *mygoUI.Signal[bool]

	playlistPickerOpen     *mygoUI.Signal[bool]
	playlistPickerQuery    *mygoUI.Signal[string]
	playlistPickerSelected *mygoUI.Signal[string]
	playlistPickerSkip     *mygoUI.Signal[bool]
	playlistTrackIDs       []string

	shareOpen *mygoUI.Signal[bool]
	shareURL  *mygoUI.Signal[string]

	updateOpen     *mygoUI.Signal[bool]
	updateVersion  *mygoUI.Signal[string]
	updateChecking *mygoUI.Signal[bool]
	whatsNewOpen   *mygoUI.Signal[bool]
	aboutTab       *mygoUI.Signal[int]
	settingsTab    *mygoUI.Signal[int]
	coverOpen      *mygoUI.Signal[bool]

	quickOpen       *mygoUI.Signal[bool]
	quickQuery      *mygoUI.Signal[string]
	quickResults    *mygoUI.Signal[[]*mediaprovider.SearchResult]
	quickSelected   *mygoUI.Signal[string]
	quickGeneration int
	pageQuery       *mygoUI.Signal[string]
	pageSearchTimer *time.Timer
	quickTimer      *time.Timer
	filterOpen      *mygoUI.Signal[bool]
	filterLoading   *mygoUI.Signal[bool]
	genresLoading   *mygoUI.Signal[bool]
	columnsOpen     *mygoUI.Signal[bool]
	topTracks       *mygoUI.Signal[[]*mediaprovider.Track]

	viewMode         *mygoUI.Signal[string]
	cardSize         *mygoUI.Signal[float32]
	cardSizeSlider   *mygoUI.Signal[float64]
	compactHeader    *mygoUI.Signal[bool]
	columns          *mygoUI.Signal[[]string]
	albumSort        *mygoUI.Signal[string]
	artistSort       *mygoUI.Signal[string]
	discographySort  *mygoUI.Signal[string]
	trackSort        *mygoUI.Signal[string]
	genreSort        *mygoUI.Signal[string]
	playlistSort     *mygoUI.Signal[string]
	filterGenres     *mygoUI.Signal[[]string]
	filterGenreQuery *mygoUI.Signal[string]
	filterMinYear    *mygoUI.Signal[string]
	filterMaxYear    *mygoUI.Signal[string]
	filterFavorites  *mygoUI.Signal[string]

	audioDevices       *mygoUI.Signal[[]string]
	audioDevicesLoaded bool

	settingsThemeFile             *mygoUI.Signal[string]
	settingsRoundedCorners        *mygoUI.Signal[bool]
	settingsUIScale               *mygoUI.Signal[string]
	settingsDisableDPI            *mygoUI.Signal[bool]
	settingsLanguage              *mygoUI.Signal[string]
	settingsFontNormal            *mygoUI.Signal[string]
	settingsFontBold              *mygoUI.Signal[string]
	settingsFontMono              *mygoUI.Signal[string]
	settingsCloseTray             *mygoUI.Signal[bool]
	settingsMultiInstance         *mygoUI.Signal[bool]
	settingsAutoUpdate            *mygoUI.Signal[bool]
	settingsLrcLib                *mygoUI.Signal[bool]
	settingsLrcLibURL             *mygoUI.Signal[string]
	settingsOSMedia               *mygoUI.Signal[bool]
	settingsPasswordStorage       *mygoUI.Signal[bool]
	settingsSaveQueueServer       *mygoUI.Signal[bool]
	settingsPreventScreensaver    *mygoUI.Signal[bool]
	settingsMaxCache              *mygoUI.Signal[string]
	settingsTimeout               *mygoUI.Signal[string]
	settingsEnqueueBatch          *mygoUI.Signal[string]
	settingsShowYears             *mygoUI.Signal[bool]
	settingsShowFavoriteYears     *mygoUI.Signal[bool]
	settingsNowPlayingBackground  *mygoUI.Signal[bool]
	settingsNowPlayingInitialView *mygoUI.Signal[string]
	settingsPlayInOrder           *mygoUI.Signal[bool]
	settingsShuffleMode           *mygoUI.Signal[string]
	settingsDisableFavorites      *mygoUI.Signal[bool]
	settingsDisableRatings        *mygoUI.Signal[bool]

	settingsAudioDevice         *mygoUI.Signal[string]
	settingsExclusive           *mygoUI.Signal[bool]
	settingsPauseFade           *mygoUI.Signal[bool]
	settingsInMemoryCache       *mygoUI.Signal[string]
	settingsForceRaw            *mygoUI.Signal[bool]
	settingsTranscode           *mygoUI.Signal[bool]
	settingsCodec               *mygoUI.Signal[string]
	settingsMaxBitrate          *mygoUI.Signal[string]
	settingsReplayGain          *mygoUI.Signal[string]
	settingsPreamp              *mygoUI.Signal[string]
	settingsFallbackGain        *mygoUI.Signal[string]
	settingsPreventClip         *mygoUI.Signal[bool]
	settingsScrobble            *mygoUI.Signal[bool]
	settingsScrobbleTime        *mygoUI.Signal[string]
	settingsScrobbleTimeEnabled *mygoUI.Signal[bool]
	settingsScrobblePercent     *mygoUI.Signal[string]
	settingsSkipOneStar         *mygoUI.Signal[bool]
	settingsSkipKeyword         *mygoUI.Signal[string]
}

func (m *Model) initExtras() {
	app := m.App
	cfg := app.Config
	columns := append([]string(nil), cfg.TracksPage.TracklistColumns...)
	if len(columns) == 0 {
		columns = []string{"Artist", "Album", "Time", "Favorite", "Rating", "Plays"}
	}
	cardSize := cfg.GridView.CardSize
	if cardSize <= 0 {
		cardSize = 200
	}
	discographySort := cfg.ArtistPage.DiscographySort
	if discographySort == "" {
		discographySort = "Year (descending)"
	}
	selectedLibrary := ""
	if conf := app.ServerManager.GetDefaultServer(); conf != nil {
		selectedLibrary = conf.SelectedLibrary
	}
	lastVolume := float64(app.PlaybackManager.Volume())
	if lastVolume <= 0 {
		lastVolume = 100
	}
	m.extras = &modelExtras{
		pages:                         make(map[string]*pageState),
		hasMore:                       mygoUI.NewSignal(false),
		libraries:                     mygoUI.NewSignalFunc([]mediaprovider.Library(nil), nil),
		selectedLibrary:               mygoUI.NewSignal(selectedLibrary),
		detailAlbum:                   mygoUI.NewSignal[*mediaprovider.Album](nil),
		detailArtist:                  mygoUI.NewSignal[*mediaprovider.Artist](nil),
		detailPlaylist:                mygoUI.NewSignal[*mediaprovider.Playlist](nil),
		detailArtistInfo:              mygoUI.NewSignal[*mediaprovider.ArtistInfo](nil),
		detailArtistImage:             mygoUI.NewSignal[mygoUI.ImageSource](nil),
		detailFavorite:                mygoUI.NewSignal(false),
		trackSelection:                mygoUI.NewSet[string](),
		albumSelection:                mygoUI.NewSet[string](),
		collapsedAlbumGroups:          mygoUI.NewSet[string](),
		artistSelection:               mygoUI.NewSet[string](),
		playlistSelection:             mygoUI.NewSet[string](),
		queueSelection:                mygoUI.NewSet[int](),
		relatedSelection:              mygoUI.NewSet[int](),
		queueScroll:                   mygoUI.NewScrollState(),
		relatedScroll:                 mygoUI.NewScrollState(),
		lyricsScroll:                  mygoUI.NewScrollState(),
		related:                       mygoUI.NewSignalFunc([]mediaprovider.MediaItem(nil), nil),
		playbackState:                 mygoUI.NewSignal(int(app.PlaybackManager.PlaybackStatus().State)),
		currentLyric:                  mygoUI.NewSignal(-1),
		lastVolume:                    mygoUI.NewSignal(lastVolume),
		endless:                       mygoUI.NewSignal(app.PlaybackManager.IsEndlessPlay()),
		infoOpen:                      mygoUI.NewSignal(false),
		infoTrack:                     mygoUI.NewSignal[*mediaprovider.Track](nil),
		infoLinks:                     mygoUI.NewSignalFunc([]infoLink(nil), nil),
		infoTitle:                     mygoUI.NewSignal(""),
		infoBody:                      mygoUI.NewSignal(""),
		infoCoverID:                   mygoUI.NewSignal(""),
		infoImage:                     mygoUI.NewSignal[mygoUI.ImageSource](nil),
		infoURL:                       mygoUI.NewSignal(""),
		infoCopyText:                  mygoUI.NewSignal(""),
		infoKind:                      mygoUI.NewSignal(""),
		playlistEditOpen:              mygoUI.NewSignal(false),
		playlistEditID:                mygoUI.NewSignal(""),
		playlistEditOwner:             mygoUI.NewSignal(""),
		playlistName:                  mygoUI.NewSignal(""),
		playlistDescription:           mygoUI.NewSignal(""),
		playlistPublic:                mygoUI.NewSignal(false),
		playlistDeleteOpen:            mygoUI.NewSignal(false),
		playlistPickerOpen:            mygoUI.NewSignal(false),
		playlistPickerQuery:           mygoUI.NewSignal(""),
		playlistPickerSelected:        mygoUI.NewSignal(cfg.Application.DefaultPlaylistID),
		playlistPickerSkip:            mygoUI.NewSignal(cfg.Application.AddToPlaylistSkipDuplicates),
		shareOpen:                     mygoUI.NewSignal(false),
		shareURL:                      mygoUI.NewSignal(""),
		updateOpen:                    mygoUI.NewSignal(false),
		updateVersion:                 mygoUI.NewSignal(""),
		updateChecking:                mygoUI.NewSignal(false),
		whatsNewOpen:                  mygoUI.NewSignal(false),
		aboutTab:                      mygoUI.NewSignal(0),
		settingsTab:                   mygoUI.NewSignal(settingsTabIndex(cfg.Application.SettingsTab)),
		coverOpen:                     mygoUI.NewSignal(false),
		quickOpen:                     mygoUI.NewSignal(false),
		quickQuery:                    mygoUI.NewSignal(""),
		quickResults:                  mygoUI.NewSignalFunc([]*mediaprovider.SearchResult(nil), nil),
		quickSelected:                 mygoUI.NewSignal(""),
		pageQuery:                     mygoUI.NewSignal(""),
		filterOpen:                    mygoUI.NewSignal(false),
		filterLoading:                 mygoUI.NewSignal(false),
		genresLoading:                 mygoUI.NewSignal(false),
		columnsOpen:                   mygoUI.NewSignal(false),
		topTracks:                     mygoUI.NewSignalFunc([]*mediaprovider.Track(nil), nil),
		viewMode:                      mygoUI.NewSignal("grid"),
		cardSize:                      mygoUI.NewSignal(cardSize),
		cardSizeSlider:                mygoUI.NewSignal(float64(cardSize)),
		compactHeader:                 mygoUI.NewSignal(false),
		columns:                       mygoUI.NewSignalFunc(columns, nil),
		albumSort:                     mygoUI.NewSignal(cfg.AlbumsPage.SortOrder),
		artistSort:                    mygoUI.NewSignal(cfg.ArtistsPage.SortOrder),
		discographySort:               mygoUI.NewSignal(discographySort),
		trackSort:                     mygoUI.NewSignal(""),
		genreSort:                     mygoUI.NewSignal(""),
		playlistSort:                  mygoUI.NewSignal(""),
		filterGenres:                  mygoUI.NewSignalFunc([]string(nil), nil),
		filterGenreQuery:              mygoUI.NewSignal(""),
		filterMinYear:                 mygoUI.NewSignal(""),
		filterMaxYear:                 mygoUI.NewSignal(""),
		filterFavorites:               mygoUI.NewSignal("all"),
		audioDevices:                  mygoUI.NewSignalFunc([]string(nil), nil),
		settingsThemeFile:             mygoUI.NewSignal(cfg.Theme.ThemeFile),
		settingsRoundedCorners:        mygoUI.NewSignal(cfg.Theme.UseRoundedImageCorners),
		settingsUIScale:               mygoUI.NewSignal(cfg.Application.UIScaleSize),
		settingsDisableDPI:            mygoUI.NewSignal(cfg.Application.DisableDPIDetection),
		settingsLanguage:              mygoUI.NewSignal(cfg.Application.Language),
		settingsFontNormal:            mygoUI.NewSignal(cfg.Application.FontNormalTTF),
		settingsFontBold:              mygoUI.NewSignal(cfg.Application.FontBoldTTF),
		settingsFontMono:              mygoUI.NewSignal(cfg.Application.FontMonoTTF),
		settingsCloseTray:             mygoUI.NewSignal(cfg.Application.CloseToSystemTray),
		settingsMultiInstance:         mygoUI.NewSignal(cfg.Application.AllowMultiInstance),
		settingsAutoUpdate:            mygoUI.NewSignal(cfg.Application.EnableAutoUpdateChecker),
		settingsLrcLib:                mygoUI.NewSignal(cfg.Application.EnableLrcLib),
		settingsLrcLibURL:             mygoUI.NewSignal(cfg.Application.CustomLrcLibUrl),
		settingsOSMedia:               mygoUI.NewSignal(cfg.Application.EnableOSMediaPlayerAPIs),
		settingsPasswordStorage:       mygoUI.NewSignal(cfg.Application.EnablePasswordStorage),
		settingsSaveQueueServer:       mygoUI.NewSignal(cfg.Application.SaveQueueToServer),
		settingsPreventScreensaver:    mygoUI.NewSignal(cfg.Application.PreventScreensaverOnNowPlayingPage),
		settingsMaxCache:              mygoUI.NewSignal(strconv.Itoa(cfg.Application.MaxImageCacheSizeMB)),
		settingsTimeout:               mygoUI.NewSignal(strconv.Itoa(cfg.Application.RequestTimeoutSeconds)),
		settingsEnqueueBatch:          mygoUI.NewSignal(strconv.Itoa(cfg.Application.EnqueueBatchSize)),
		settingsShowYears:             mygoUI.NewSignal(cfg.AlbumsPage.ShowYears),
		settingsShowFavoriteYears:     mygoUI.NewSignal(cfg.FavoritesPage.ShowAlbumYears),
		settingsNowPlayingBackground:  mygoUI.NewSignal(cfg.NowPlayingConfig.UseBackgroundImage),
		settingsNowPlayingInitialView: mygoUI.NewSignal(nowPlayingInitialViewSetting(cfg.NowPlayingConfig.InitialView)),
		settingsPlayInOrder:           mygoUI.NewSignal(cfg.AlbumsPage.PlayInOrder),
		settingsShuffleMode:           mygoUI.NewSignal(cfg.AlbumsPage.ShuffleMode),
		settingsDisableFavorites:      mygoUI.NewSignal(cfg.Application.DisableFavoriteButton),
		settingsDisableRatings:        mygoUI.NewSignal(cfg.Application.DisableRatings),
		settingsAudioDevice:           mygoUI.NewSignal(cfg.LocalPlayback.AudioDeviceName),
		settingsExclusive:             mygoUI.NewSignal(cfg.LocalPlayback.AudioExclusive),
		settingsPauseFade:             mygoUI.NewSignal(cfg.LocalPlayback.PauseFade),
		settingsInMemoryCache:         mygoUI.NewSignal(strconv.Itoa(cfg.LocalPlayback.InMemoryCacheSizeMB)),
		settingsForceRaw:              mygoUI.NewSignal(cfg.Transcoding.ForceRawFile),
		settingsTranscode:             mygoUI.NewSignal(cfg.Transcoding.RequestTranscode),
		settingsCodec:                 mygoUI.NewSignal(cfg.Transcoding.Codec),
		settingsMaxBitrate:            mygoUI.NewSignal(strconv.Itoa(cfg.Transcoding.MaxBitRateKBPS)),
		settingsReplayGain:            mygoUI.NewSignal(cfg.ReplayGain.Mode),
		settingsPreamp:                mygoUI.NewSignal(strconv.FormatFloat(cfg.ReplayGain.PreampGainDB, 'g', -1, 64)),
		settingsFallbackGain:          mygoUI.NewSignal(strconv.FormatFloat(cfg.ReplayGain.FallbackGainDB, 'g', -1, 64)),
		settingsPreventClip:           mygoUI.NewSignal(cfg.ReplayGain.PreventClipping),
		settingsScrobble:              mygoUI.NewSignal(cfg.Scrobbling.Enabled),
		settingsScrobbleTime:          mygoUI.NewSignal(scrobbleTimeSetting(cfg.Scrobbling.ThresholdTimeSeconds)),
		settingsScrobbleTimeEnabled:   mygoUI.NewSignal(cfg.Scrobbling.ThresholdTimeSeconds >= 0),
		settingsScrobblePercent:       mygoUI.NewSignal(strconv.Itoa(cfg.Scrobbling.ThresholdPercent)),
		settingsSkipOneStar:           mygoUI.NewSignal(cfg.Playback.SkipOneStarWhenShuffling),
		settingsSkipKeyword:           mygoUI.NewSignal(cfg.Playback.SkipKeywordWhenShuffling),
	}
}

func (m *Model) pageState(route string) *pageState {
	if state := m.extras.pages[route]; state != nil {
		return state
	}
	state := &pageState{scroll: mygoUI.NewScrollState(), viewMode: "grid", cardSize: m.extras.cardSize.Peek(), columns: append([]string(nil), m.extras.columns.Peek()...)}
	m.extras.pages[route] = state
	return state
}
