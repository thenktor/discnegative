package ui

import (
	"strconv"
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
)

func newPlaybackSettingsTestModel() *Model {
	m := newPageStateTestModel()
	cfg := m.App.Config
	m.extras.settingsScrobble = mygoUI.NewSignal(cfg.Scrobbling.Enabled)
	m.extras.settingsScrobbleTime = mygoUI.NewSignal(scrobbleTimeSetting(cfg.Scrobbling.ThresholdTimeSeconds))
	m.extras.settingsScrobbleTimeEnabled = mygoUI.NewSignal(cfg.Scrobbling.ThresholdTimeSeconds >= 0)
	m.extras.settingsScrobblePercent = mygoUI.NewSignal(strconv.Itoa(cfg.Scrobbling.ThresholdPercent))
	m.extras.settingsForceRaw = mygoUI.NewSignal(cfg.Transcoding.ForceRawFile)
	m.extras.settingsTranscode = mygoUI.NewSignal(cfg.Transcoding.RequestTranscode)
	m.extras.settingsCodec = mygoUI.NewSignal(cfg.Transcoding.Codec)
	m.extras.settingsMaxBitrate = mygoUI.NewSignal(strconv.Itoa(cfg.Transcoding.MaxBitRateKBPS))
	return m
}

func TestScrobbleTimeSettingUsesMinutes(t *testing.T) {
	for seconds, want := range map[int]string{-1: "", 0: "0", 90: "2", 240: "4", 5940: "99"} {
		if got := scrobbleTimeSetting(seconds); got != want {
			t.Errorf("scrobbleTimeSetting(%d) = %q, want %q", seconds, got, want)
		}
	}
}

func TestScrobbleTimeEnabledPreservesMinutes(t *testing.T) {
	m := newPlaybackSettingsTestModel()
	m.extras.settingsScrobbleTime.Set("4")
	m.applyScrobbleTimeEnabled(false)
	if m.App.Config.Scrobbling.ThresholdTimeSeconds != -1 || m.extras.settingsScrobbleTime.Peek() != "4" {
		t.Fatal("disabling the time threshold did not preserve the minutes or set -1")
	}
	m.applyScrobbleTimeEnabled(true)
	if m.App.Config.Scrobbling.ThresholdTimeSeconds != 240 {
		t.Fatalf("re-enabled threshold = %d, want 240", m.App.Config.Scrobbling.ThresholdTimeSeconds)
	}

	m.extras.settingsScrobbleTime.Set("")
	m.applyScrobbleTimeEnabled(false)
	m.applyScrobbleTimeEnabled(true)
	if m.extras.settingsScrobbleTime.Peek() != "4" || m.App.Config.Scrobbling.ThresholdTimeSeconds != 240 {
		t.Fatal("empty re-enabled threshold did not use the four-minute default")
	}
	m.applyScrobbleMinutes(5)
	if m.App.Config.Scrobbling.ThresholdTimeSeconds != 300 {
		t.Fatal("five minutes were not converted to seconds")
	}
	m.applyScrobbleMinutes(100)
	if m.App.Config.Scrobbling.ThresholdTimeSeconds != 99*60 {
		t.Fatal("minutes were not clamped to 99")
	}
	m.applyScrobbleMinutes(-1)
	if m.App.Config.Scrobbling.ThresholdTimeSeconds != 0 {
		t.Fatal("negative minutes were not clamped to zero")
	}
	m.applyScrobblePercent(100)
	if m.App.Config.Scrobbling.ThresholdPercent != 99 {
		t.Fatal("percent was not clamped to 99")
	}
	m.applyScrobblePercent(-1)
	if m.App.Config.Scrobbling.ThresholdPercent != 0 {
		t.Fatal("negative percent was not clamped to zero")
	}
}

func TestScrobbleCapabilityDisabled(t *testing.T) {
	m := newPlaybackSettingsTestModel()
	provider := &routeMockProvider{clientDecides: false}
	m.App.ServerManager = &backend.ServerManager{Server: provider}
	m.extras.settingsScrobble.Set(false)
	if !m.scrobbleInputsDisabled() {
		t.Fatal("inputs are enabled while scrobbling is disabled")
	}
	m.extras.settingsScrobble.Set(true)
	if !m.scrobbleInputsDisabled() {
		t.Fatal("inputs are enabled when the server decides scrobbling")
	}
	provider.clientDecides = true
	if m.scrobbleInputsDisabled() {
		t.Fatal("inputs remain disabled when the client decides scrobbling")
	}
	m.extras.settingsScrobbleTimeEnabled.Set(false)
	if !m.scrobbleDurationDisabled() {
		t.Fatal("duration input is enabled while the time threshold is disabled")
	}
	m.extras.settingsScrobbleTimeEnabled.Set(true)
	if m.scrobbleDurationDisabled() {
		t.Fatal("duration input remains disabled after enabling the threshold")
	}
}

func TestTranscodingMutualExclusion(t *testing.T) {
	m := newPlaybackSettingsTestModel()
	m.extras.settingsForceRaw.Set(true)
	m.extras.settingsTranscode.Set(true)
	m.App.Config.Transcoding.ForceRawFile = true
	m.App.Config.Transcoding.RequestTranscode = true

	m.applyForceRaw(true)
	if !m.App.Config.Transcoding.ForceRawFile || m.App.Config.Transcoding.RequestTranscode || m.extras.settingsTranscode.Peek() {
		t.Fatal("force raw did not disable transcoding")
	}
	m.applyTranscode(true)
	if !m.App.Config.Transcoding.RequestTranscode || m.App.Config.Transcoding.ForceRawFile || m.extras.settingsForceRaw.Peek() {
		t.Fatal("transcoding did not disable force raw")
	}
	if m.transcodingInputsDisabled() {
		t.Fatal("codec inputs are disabled while transcoding is active")
	}
	m.applyTranscode(false)
	if !m.transcodingInputsDisabled() {
		t.Fatal("codec inputs are enabled while transcoding is inactive")
	}
}

func TestPlaybackSettingsSectionsRender(t *testing.T) {
	m := newPlaybackSettingsTestModel()
	scrobble := mygoUI.NewTester(m.scrobblingSettings, 650, 300)
	for _, label := range []string{"Send playback statistics to server", "Scrobble threshold (%)", "or when", "Scrobble threshold (minutes)"} {
		if !scrobble.HasText(label) {
			t.Errorf("scrobbling control %q is missing", label)
		}
	}
	if scrobble.HasText("Scrobble threshold (seconds)") {
		t.Fatal("old seconds-based scrobbling control is still rendered")
	}

	transcode := mygoUI.NewTester(m.transcodingSettings, 650, 300)
	for _, label := range []string{"Disable server transcoding", "Transcode to", "Codec", "Max bitrate"} {
		if !transcode.HasText(label) {
			t.Errorf("transcoding control %q is missing", label)
		}
	}
}
