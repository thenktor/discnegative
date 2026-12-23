package ui

import (
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
)

func TestSettingsTabRestoration(t *testing.T) {
	tests := []struct {
		value string
		want  int
	}{
		{value: "General", want: 0},
		{value: "Appearance", want: 1},
		{value: "Playback", want: 2},
		{value: "Experimental", want: 2},
		{value: "Advanced", want: 3},
		{value: "", want: 0},
		{value: "invalid", want: 0},
	}
	for _, test := range tests {
		if got := settingsTabIndex(test.value); got != test.want {
			t.Errorf("settingsTabIndex(%q) = %d, want %d", test.value, got, test.want)
		}
	}
}

func TestSettingsTabNameRoundTrip(t *testing.T) {
	if len(settingsTabNames) != 4 {
		t.Fatalf("settings tab count = %d, want 4", len(settingsTabNames))
	}
	for index, name := range settingsTabNames {
		if got := settingsTabName(index); got != name {
			t.Errorf("settingsTabName(%d) = %q, want %q", index, got, name)
		}
		if settingsTabIndex(name) != index {
			t.Errorf("tab %q does not round-trip", name)
		}
	}
	if got := settingsTabName(-1); got != "General" {
		t.Fatalf("invalid tab index fell back to %q", got)
	}
	if got := settingsTabName(4); got != "General" {
		t.Fatalf("out-of-range tab index fell back to %q", got)
	}
}

func newSettingsTabsTestModel() *Model {
	cfg := backend.DefaultConfig("test")
	app := &backend.App{Config: cfg}
	themes := newThemeManager(app)
	themes.rebuild()
	return &Model{
		App:                app,
		tr:                 newTranslator("en"),
		themes:             themes,
		settingsAppearance: mygoUI.NewSignal(cfg.Theme.Appearance),
		settingsStartup:    mygoUI.NewSignal(cfg.Application.StartupPage),
		settingsNotify:     mygoUI.NewSignal(cfg.Application.ShowTrackChangeNotification),
		settingsSaveQueue:  mygoUI.NewSignal(cfg.Application.SavePlayQueue),
		settingsTray:       mygoUI.NewSignal(cfg.Application.EnableSystemTray),
		queueShow:          mygoUI.NewSignal(cfg.Application.ShowSidebar),
		servers:            mygoUI.NewSignalFunc(cfg.Servers, nil),
		extras: &modelExtras{
			settingsTab:                   mygoUI.NewSignal(settingsTabIndex(cfg.Application.SettingsTab)),
			settingsThemeFile:             mygoUI.NewSignal(cfg.Theme.ThemeFile),
			settingsRoundedCorners:        mygoUI.NewSignal(cfg.Theme.UseRoundedImageCorners),
			settingsUIScale:               mygoUI.NewSignal(cfg.Application.UIScaleSize),
			settingsDisableDPI:            mygoUI.NewSignal(cfg.Application.DisableDPIDetection),
			settingsLanguage:              mygoUI.NewSignal(cfg.Application.Language),
			settingsFontNormal:            mygoUI.NewSignal(""),
			settingsFontBold:              mygoUI.NewSignal(""),
			settingsFontMono:              mygoUI.NewSignal(""),
			settingsCloseTray:             mygoUI.NewSignal(cfg.Application.CloseToSystemTray),
			settingsMultiInstance:         mygoUI.NewSignal(cfg.Application.AllowMultiInstance),
			settingsAutoUpdate:            mygoUI.NewSignal(cfg.Application.EnableAutoUpdateChecker),
			settingsLrcLib:                mygoUI.NewSignal(cfg.Application.EnableLrcLib),
			settingsLrcLibURL:             mygoUI.NewSignal(cfg.Application.CustomLrcLibUrl),
			settingsOSMedia:               mygoUI.NewSignal(cfg.Application.EnableOSMediaPlayerAPIs),
			settingsPasswordStorage:       mygoUI.NewSignal(cfg.Application.EnablePasswordStorage),
			settingsSaveQueueServer:       mygoUI.NewSignal(cfg.Application.SaveQueueToServer),
			settingsPreventScreensaver:    mygoUI.NewSignal(cfg.Application.PreventScreensaverOnNowPlayingPage),
			settingsMaxCache:              mygoUI.NewSignal("100"),
			settingsTimeout:               mygoUI.NewSignal("30"),
			settingsEnqueueBatch:          mygoUI.NewSignal("10"),
			settingsShowYears:             mygoUI.NewSignal(cfg.AlbumsPage.ShowYears),
			settingsShowFavoriteYears:     mygoUI.NewSignal(cfg.FavoritesPage.ShowAlbumYears),
			settingsNowPlayingBackground:  mygoUI.NewSignal(cfg.NowPlayingConfig.UseBackgroundImage),
			settingsNowPlayingInitialView: mygoUI.NewSignal(nowPlayingInitialViewSetting(cfg.NowPlayingConfig.InitialView)),
			settingsPlayInOrder:           mygoUI.NewSignal(cfg.AlbumsPage.PlayInOrder),
			settingsShuffleMode:           mygoUI.NewSignal(cfg.AlbumsPage.ShuffleMode),
			settingsDisableFavorites:      mygoUI.NewSignal(cfg.Application.DisableFavoriteButton),
			settingsDisableRatings:        mygoUI.NewSignal(cfg.Application.DisableRatings),
			cardSize:                      mygoUI.NewSignal(cfg.GridView.CardSize),
			cardSizeSlider:                mygoUI.NewSignal(float64(cfg.GridView.CardSize)),
			audioDevices:                  mygoUI.NewSignalFunc([]string(nil), nil),
			settingsAudioDevice:           mygoUI.NewSignal(cfg.LocalPlayback.AudioDeviceName),
			settingsExclusive:             mygoUI.NewSignal(cfg.LocalPlayback.AudioExclusive),
			settingsPauseFade:             mygoUI.NewSignal(cfg.LocalPlayback.PauseFade),
			settingsInMemoryCache:         mygoUI.NewSignal("64"),
			settingsForceRaw:              mygoUI.NewSignal(cfg.Transcoding.ForceRawFile),
			settingsTranscode:             mygoUI.NewSignal(cfg.Transcoding.RequestTranscode),
			settingsCodec:                 mygoUI.NewSignal(cfg.Transcoding.Codec),
			settingsMaxBitrate:            mygoUI.NewSignal("320"),
			settingsReplayGain:            mygoUI.NewSignal(cfg.ReplayGain.Mode),
			settingsPreamp:                mygoUI.NewSignal("0"),
			settingsFallbackGain:          mygoUI.NewSignal("0"),
			settingsPreventClip:           mygoUI.NewSignal(cfg.ReplayGain.PreventClipping),
			settingsScrobble:              mygoUI.NewSignal(cfg.Scrobbling.Enabled),
			settingsScrobbleTime:          mygoUI.NewSignal(scrobbleTimeSetting(cfg.Scrobbling.ThresholdTimeSeconds)),
			settingsScrobbleTimeEnabled:   mygoUI.NewSignal(cfg.Scrobbling.ThresholdTimeSeconds >= 0),
			settingsScrobblePercent:       mygoUI.NewSignal("50"),
			settingsSkipOneStar:           mygoUI.NewSignal(cfg.Playback.SkipOneStarWhenShuffling),
			settingsSkipKeyword:           mygoUI.NewSignal(cfg.Playback.SkipKeywordWhenShuffling),
			endless:                       mygoUI.NewSignal(cfg.Playback.EndlessPlay),
		},
	}
}

func TestSettingsTabBarHasFourFyneTabs(t *testing.T) {
	m := newSettingsTabsTestModel()
	tt := mygoUI.NewTester(m.settingsTabBar, 700, 60)
	for _, label := range []string{"General", "Appearance", "Playback", "Advanced"} {
		if !tt.HasText(label) {
			t.Errorf("settings tab %q is not visible", label)
		}
	}
}

func TestSettingsViewSwitchesBetweenFourPanels(t *testing.T) {
	m := newSettingsTabsTestModel()
	tt := mygoUI.NewTester(m.settingsView, 900, 700)
	tests := []struct {
		index int
		want  string
	}{
		{index: 0, want: "Startup page"},
		{index: 1, want: "Normal font"},
		{index: 2, want: "Audio device"},
		{index: 3, want: "Allow multiple app instances"},
	}
	for _, test := range tests {
		m.extras.settingsTab.Set(test.index)
		tt.Frame()
		if !tt.HasText(test.want) {
			t.Errorf("settings panel %d does not contain %q", test.index, test.want)
		}
	}
}

func TestSettingsViewCentersContentAndEnforcesMinimumWidth(t *testing.T) {
	for _, test := range []struct {
		width     float32
		wantWidth float32
		wantX     float32
	}{
		{width: 500, wantWidth: 600, wantX: -50},
		{width: 640, wantWidth: 640, wantX: 0},
		{width: 900, wantWidth: 760, wantX: 70},
		{width: 1200, wantWidth: 760, wantX: 220},
	} {
		m := newSettingsTabsTestModel()
		tt := mygoUI.NewTester(m.settingsView, test.width, 700)
		content, ok := tt.Find("settings-content")
		if !ok {
			t.Fatalf("settings content is missing at width %v", test.width)
		}
		if diff := content.W - test.wantWidth; diff < -1 || diff > 1 {
			t.Errorf("settings width at %v = %v, want %v", test.width, content.W, test.wantWidth)
		}
		if diff := content.X - test.wantX; diff < -1 || diff > 1 {
			t.Errorf("settings x at %v = %v, want %v (content %+v)", test.width, content.X, test.wantX, content)
		}
	}
}

func TestNowPlayingInitialViewSetting(t *testing.T) {
	for input, want := range map[string]string{
		"Play Queue": "Lyrics",
		"Lyrics":     "Lyrics",
		"Related":    "Related",
	} {
		if got := nowPlayingInitialViewSetting(input); got != want {
			t.Errorf("nowPlayingInitialViewSetting(%q) = %q, want %q", input, got, want)
		}
	}
}
