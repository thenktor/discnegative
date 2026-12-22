package ui

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
)

func (m *Model) settingRow(label string, control func()) {
	mygoUI.Row().Style(rowStyle).Children(func() {
		mygoUI.Text(label).Style(s.Grow(1))
		control()
	})
}

func (m *Model) boolSetting(signal *mygoUI.Signal[bool], label string, apply func(bool)) {
	mygoUI.Checkbox(signal, label).OnChange(func() {
		apply(signal.Peek())
		m.App.SaveConfigFile()
	})
}

func (m *Model) intSetting(signal *mygoUI.Signal[string], label string, minimum, maximum int, apply func(int)) {
	mygoUI.TextInput(signal).OnChange(func() {
		value, err := strconv.Atoi(signal.Peek())
		if err != nil {
			value = minimum
		}
		value = min(max(value, minimum), maximum)
		signal.Set(strconv.Itoa(value))
		apply(value)
		m.App.SaveConfigFile()
	}).Label(label).Style(s.Width(120))
}

func (m *Model) floatSetting(signal *mygoUI.Signal[string], label string, apply func(float64)) {
	mygoUI.TextInput(signal).OnChange(func() {
		value, err := strconv.ParseFloat(signal.Peek(), 64)
		if err != nil {
			value = 0
		}
		signal.Set(strconv.FormatFloat(value, 'g', -1, 64))
		apply(value)
		m.App.SaveConfigFile()
	}).Label(label).Style(s.Width(120))
}

func (m *Model) selectSetting(signal *mygoUI.Signal[string], options []string, label string, apply func(string)) {
	mygoUI.Select(signal, options).OnChange(func() {
		apply(signal.Peek())
		m.App.SaveConfigFile()
	}).Label(label)
}

func (m *Model) restartRequired() {
	m.actionDone(m.L("Restart required"), nil)
}

func (m *Model) loadAudioDevices() {
	if m.extras.audioDevicesLoaded {
		return
	}
	m.extras.audioDevicesLoaded = true
	go func() {
		devices, err := m.App.LocalPlayer.ListAudioDevices()
		m.post(func() {
			if err != nil {
				m.actionDone(m.L("Audio device"), err)
				return
			}
			names := []string{"auto"}
			for _, device := range devices {
				names = append(names, device.Name)
			}
			m.extras.audioDevices.Set(names)
		})
	}()
}

func (m *Model) applyReplayGain() {
	m.App.PlaybackManager.SetReplayGainOptions(m.App.Config.ReplayGain)
}

func (m *Model) playbackSettings() {
	m.settingsSection(m.L("Playback"), func() {
		m.settingRow(m.L("Audio device"), func() {
			mygoUI.SelectNamed(m.extras.settingsAudioDevice, func() []string {
				if len(m.extras.audioDevices.Get()) == 0 {
					return []string{"auto", m.extras.settingsAudioDevice.Peek()}
				}
				return m.extras.audioDevices.Get()
			}, func(value string) string {
				if value == "auto" {
					return m.L("Autoselect device")
				}
				return value
			}).OnChange(func() {
				value := m.extras.settingsAudioDevice.Peek()
				m.App.Config.LocalPlayback.AudioDeviceName = value
				m.App.SaveConfigFile()
				m.perform(m.L("Audio device"), func() error { return m.App.LocalPlayer.SetAudioDevice(value) })
			}).Label(m.L("Audio device")).Style(s.Width(240))
		})
		m.boolSetting(m.extras.settingsExclusive, m.L("Exclusive mode"), func(value bool) {
			m.App.Config.LocalPlayback.AudioExclusive = value
			m.App.LocalPlayer.SetAudioExclusive(value)
		})
		m.boolSetting(m.extras.settingsPauseFade, m.L("Fade out on pause"), func(value bool) {
			m.App.Config.LocalPlayback.PauseFade = value
			m.App.LocalPlayer.SetPauseFade(value)
		})
		m.settingRow(m.L("In-memory cache (MB)"), func() {
			m.intSetting(m.extras.settingsInMemoryCache, m.L("In-memory cache (MB)"), 10, 500, func(value int) {
				m.App.Config.LocalPlayback.InMemoryCacheSizeMB = value
				m.restartRequired()
			})
		})
		m.boolSetting(m.extras.settingsForceRaw, m.L("Disable server transcoding"), func(value bool) {
			m.App.Config.Transcoding.ForceRawFile = value
		})
		m.boolSetting(m.extras.settingsTranscode, m.L("Transcode to"), func(value bool) {
			m.App.Config.Transcoding.RequestTranscode = value
		})
		m.settingRow(m.L("Codec"), func() {
			m.selectSetting(m.extras.settingsCodec, []string{"opus", "mp3"}, m.L("Codec"), func(value string) {
				m.App.Config.Transcoding.Codec = value
			})
		})
		m.settingRow(m.L("Max bitrate"), func() {
			m.selectSetting(m.extras.settingsMaxBitrate, []string{"96", "128", "160", "192", "256", "320"}, m.L("Max bitrate"), func(value string) {
				m.App.Config.Transcoding.MaxBitRateKBPS, _ = strconv.Atoi(value)
			})
		})
		m.settingRow(m.L("ReplayGain"), func() {
			m.selectSetting(m.extras.settingsReplayGain, []string{backend.ReplayGainNone, backend.ReplayGainAlbum, backend.ReplayGainTrack, backend.ReplayGainAuto}, m.L("ReplayGain"), func(value string) {
				m.App.Config.ReplayGain.Mode = value
				m.applyReplayGain()
			})
		})
		m.settingRow(m.L("Preamp gain"), func() {
			m.floatSetting(m.extras.settingsPreamp, m.L("Preamp gain"), func(value float64) {
				m.App.Config.ReplayGain.PreampGainDB = value
				m.applyReplayGain()
			})
		})
		m.settingRow(m.L("Fallback gain"), func() {
			m.floatSetting(m.extras.settingsFallbackGain, m.L("Fallback gain"), func(value float64) {
				m.App.Config.ReplayGain.FallbackGainDB = value
				m.applyReplayGain()
			})
		})
		m.boolSetting(m.extras.settingsPreventClip, m.L("Prevent clipping"), func(value bool) {
			m.App.Config.ReplayGain.PreventClipping = value
			m.applyReplayGain()
		})
		m.boolSetting(m.extras.settingsScrobble, m.L("Send playback statistics to server"), func(value bool) {
			m.App.Config.Scrobbling.Enabled = value
		})
		m.settingRow(m.L("Scrobble threshold (seconds)"), func() {
			m.intSetting(m.extras.settingsScrobbleTime, m.L("Scrobble threshold (seconds)"), 0, 3600, func(value int) {
				m.App.Config.Scrobbling.ThresholdTimeSeconds = value
			})
		})
		m.settingRow(m.L("Scrobble threshold (%)"), func() {
			m.intSetting(m.extras.settingsScrobblePercent, m.L("Scrobble threshold (%)"), 1, 100, func(value int) {
				m.App.Config.Scrobbling.ThresholdPercent = value
			})
		})
		m.boolSetting(m.extras.settingsSkipOneStar, m.L("Skip one-star tracks"), func(value bool) {
			m.App.Config.Playback.SkipOneStarWhenShuffling = value
		})
		m.settingRow(m.L("Skip keyword when shuffling"), func() {
			mygoUI.TextInput(m.extras.settingsSkipKeyword).OnChange(func() {
				m.App.Config.Playback.SkipKeywordWhenShuffling = m.extras.settingsSkipKeyword.Peek()
				m.App.SaveConfigFile()
			}).Label(m.L("Skip keyword when shuffling")).Style(s.Width(220))
		})
		m.boolSetting(m.extras.endless, m.L("Endless play"), func(value bool) {
			m.App.PlaybackManager.SetEndlessPlay(value)
			m.App.Config.Playback.EndlessPlay = value
		})
	})
}

func (m *Model) advancedSettings() {
	m.settingsSection(m.L("Advanced"), func() {
		m.boolSetting(m.extras.settingsCloseTray, m.L("Close to system tray"), func(value bool) {
			m.App.Config.Application.CloseToSystemTray = value
		})
		m.boolSetting(m.extras.settingsMultiInstance, m.L("Allow multiple app instances"), func(value bool) {
			m.App.Config.Application.AllowMultiInstance = value
		})
		m.boolSetting(m.extras.settingsAutoUpdate, m.L("Automatically check for updates"), func(value bool) {
			m.App.Config.Application.EnableAutoUpdateChecker = value
			m.restartRequired()
		})
		mygoUI.Button(m.L("Check for Updates")).OnClick(m.checkForUpdates)
		m.boolSetting(m.extras.settingsLrcLib, m.L("Enable LrcLib lyrics fetcher"), func(value bool) {
			m.App.Config.Application.EnableLrcLib = value
			m.restartRequired()
		})
		m.settingRow(m.L("Custom LrcLib URL"), func() {
			mygoUI.TextInput(m.extras.settingsLrcLibURL).OnChange(func() {
				m.App.Config.Application.CustomLrcLibUrl = m.extras.settingsLrcLibURL.Peek()
				m.App.SaveConfigFile()
				m.restartRequired()
			}).Label(m.L("Custom LrcLib URL")).Style(s.Width(240))
		})
		m.boolSetting(m.extras.settingsOSMedia, m.L("Enable OS media player integration"), func(value bool) {
			m.App.Config.Application.EnableOSMediaPlayerAPIs = value
			m.restartRequired()
		})
		m.boolSetting(m.extras.settingsPasswordStorage, m.L("Enable password storage"), func(value bool) {
			m.App.Config.Application.EnablePasswordStorage = value
			m.restartRequired()
		})
		m.boolSetting(m.extras.settingsSaveQueueServer, m.L("Save play queue to server"), func(value bool) {
			m.App.Config.Application.SaveQueueToServer = value
		})
		m.boolSetting(m.extras.settingsPreventScreensaver, m.L("Prevent screensaver on Now Playing page"), func(value bool) {
			m.App.Config.Application.PreventScreensaverOnNowPlayingPage = value
		})
		m.settingRow(m.L("Maximum image cache size (MB)"), func() {
			m.intSetting(m.extras.settingsMaxCache, m.L("Maximum image cache size (MB)"), 1, 500, func(value int) {
				m.App.Config.Application.MaxImageCacheSizeMB = value
				m.App.ImageManager.SetMaxOnDiskCacheSizeBytes(int64(value) * 1_048_576)
			})
		})
		m.settingRow(m.L("Request timeout (seconds)"), func() {
			m.intSetting(m.extras.settingsTimeout, m.L("Request timeout (seconds)"), 1, 300, func(value int) {
				m.App.Config.Application.RequestTimeoutSeconds = value
			})
		})
		m.settingRow(m.L("Enqueue batch size"), func() {
			m.intSetting(m.extras.settingsEnqueueBatch, m.L("Enqueue batch size"), backend.MinEnqueueBatchSize, backend.MaxEnqueueBatchSize, func(value int) {
				m.App.Config.Application.EnqueueBatchSize = value
			})
		})
		m.boolSetting(m.extras.settingsShowYears, m.L("Show year in album grid and now playing"), func(value bool) {
			m.App.Config.AlbumsPage.ShowYears = value
		})
		m.boolSetting(m.extras.settingsShowFavoriteYears, m.L("Show year in favorite albums"), func(value bool) {
			m.App.Config.FavoritesPage.ShowAlbumYears = value
		})
		m.boolSetting(m.extras.settingsNowPlayingBackground, m.L("Use blurred album cover for Now Playing page background"), func(value bool) {
			m.App.Config.NowPlayingConfig.UseBackgroundImage = value
			m.updateNowPlayingBackground(true)
		})
		m.settingRow(m.L("Now Playing initial view"), func() {
			m.selectSetting(m.extras.settingsNowPlayingInitialView, []string{"Lyrics", "Related"}, m.L("Now Playing initial view"), func(value string) {
				m.App.Config.NowPlayingConfig.InitialView = value
			})
		})
		m.boolSetting(m.extras.settingsPlayInOrder, m.L("Play albums in order"), func(value bool) {
			m.App.Config.AlbumsPage.PlayInOrder = value
		})
		m.settingRow(m.L("Shuffle mode"), func() {
			m.selectSetting(m.extras.settingsShuffleMode, []string{"Tracks", "Albums"}, m.L("Shuffle mode"), func(value string) {
				m.App.Config.AlbumsPage.ShuffleMode = value
			})
		})
		m.boolSetting(m.extras.settingsDisableFavorites, m.L("Disable favorite (heart) button for tracks"), func(value bool) {
			m.App.Config.Application.DisableFavoriteButton = value
		})
		m.boolSetting(m.extras.settingsDisableRatings, m.L("Disable 5-star ratings for tracks"), func(value bool) {
			m.App.Config.Application.DisableRatings = value
		})
	})
}
