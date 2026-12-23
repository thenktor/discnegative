package ui

import (
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
	mpvplayer "github.com/thenktor/discnegative/backend/player/mpv"
)

func TestFormatNowPlayingMediaInfo(t *testing.T) {
	tests := []struct {
		name string
		info mpvplayer.MediaInfo
		want string
	}{
		{name: "mp3", info: mpvplayer.MediaInfo{Codec: "mp3", Samplerate: 44100, Bitrate: 191000}, want: "MP3 44.1 kHz, 191 kbps"},
		{name: "opus remains lowercase", info: mpvplayer.MediaInfo{Codec: "opus", Samplerate: 48000, Bitrate: 128000}, want: "opus 48 kHz, 128 kbps"},
		{name: "flac", info: mpvplayer.MediaInfo{Codec: "flac", Samplerate: 96000, Bitrate: 1000000}, want: "FLAC 96 kHz, 1000 kbps"},
		{name: "aac", info: mpvplayer.MediaInfo{Codec: "aac", Samplerate: 44100, Bitrate: 256000}, want: "AAC 44.1 kHz, 256 kbps"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := formatNowPlayingMediaInfo(test.info); got != test.want {
				t.Fatalf("formatNowPlayingMediaInfo() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestNowPlayingStatusUsesMediaInfoAndFallback(t *testing.T) {
	m := newNowPlayingStatusTestModel()
	m.mediaInfo.Set("MP3 44.1 kHz, 191 kbps")
	if got := m.nowPlayingStatusText(); got != "MP3 44.1 kHz, 191 kbps" {
		t.Fatalf("status = %q, want media info", got)
	}
	m.mediaInfo.Set("")
	if got := m.nowPlayingStatusText(); got != "Stopped" {
		t.Fatalf("fallback status = %q, want only playback state without duration", got)
	}
}

func TestPlayTimeUpdateRefreshesMediaInfo(t *testing.T) {
	m := newNowPlayingStatusTestModel()
	m.seek = mygoUI.NewSignal(0.0)
	m.lyrics = mygoUI.NewSignal[*mediaprovider.Lyrics](nil)
	calls := 0
	m.mediaInfoUpdater = func() { calls++ }

	m.handlePlayTimeUpdate(1, 100, false)
	m.handlePlayTimeUpdate(2, 100, true)
	if calls != 2 {
		t.Fatalf("media info refreshes = %d, want 2", calls)
	}
	if m.position.Peek() != 2 || m.duration.Peek() != 100 {
		t.Fatalf("playback position = %v/%v, want 2/100", m.position.Peek(), m.duration.Peek())
	}
}

func TestNowPlayingInitialTab(t *testing.T) {
	for _, test := range []struct {
		view string
		want int
	}{
		{view: "Play Queue", want: 0},
		{view: "Lyrics", want: 0},
		{view: "Related", want: 1},
		{view: "unknown", want: 0},
	} {
		if got := nowPlayingInitialTab(test.view); got != test.want {
			t.Errorf("nowPlayingInitialTab(%q) = %d, want %d", test.view, got, test.want)
		}
	}
}
