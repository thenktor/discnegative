package ui

import (
	"testing"

	"github.com/thenktor/discnegative/backend"
	"github.com/thenktor/discnegative/backend/player"
)

type recordingReplayGainSetter struct {
	modes []player.ReplayGainMode
}

func (r *recordingReplayGainSetter) SetReplayGainMode(mode player.ReplayGainMode) {
	r.modes = append(r.modes, mode)
}

func TestReplayGainModeMapping(t *testing.T) {
	for _, test := range []struct {
		route string
		want  player.ReplayGainMode
	}{
		{route: "album:123", want: player.ReplayGainAlbum},
		{route: "albums", want: player.ReplayGainTrack},
		{route: "artist:123", want: player.ReplayGainTrack},
		{route: "playlist:123", want: player.ReplayGainTrack},
	} {
		if got := replayGainModeForRoute(test.route); got != test.want {
			t.Errorf("replayGainModeForRoute(%q) = %v, want %v", test.route, got, test.want)
		}
	}
	for _, test := range []struct {
		kind    string
		shuffle bool
		want    player.ReplayGainMode
	}{
		{kind: "album", shuffle: false, want: player.ReplayGainAlbum},
		{kind: "album", shuffle: true, want: player.ReplayGainAlbum},
		{kind: "artist", shuffle: false, want: player.ReplayGainAlbum},
		{kind: "artist", shuffle: true, want: player.ReplayGainTrack},
		{kind: "playlist", shuffle: false, want: player.ReplayGainTrack},
	} {
		if got := replayGainModeForMedia(test.kind, test.shuffle); got != test.want {
			t.Errorf("replayGainModeForMedia(%q, %v) = %v, want %v", test.kind, test.shuffle, got, test.want)
		}
	}
}

func TestApplyReplayGainModeOnlyInAutoMode(t *testing.T) {
	setter := &recordingReplayGainSetter{}
	config := backend.ReplayGainConfig{Mode: backend.ReplayGainAuto}
	applyReplayGainMode(config, setter, player.ReplayGainAlbum)
	if len(setter.modes) != 1 || setter.modes[0] != player.ReplayGainAlbum {
		t.Fatalf("Auto mode calls = %v, want one album call", setter.modes)
	}

	config.Mode = backend.ReplayGainTrack
	applyReplayGainMode(config, setter, player.ReplayGainAlbum)
	config.Mode = backend.ReplayGainNone
	applyReplayGainMode(config, setter, player.ReplayGainAlbum)
	if len(setter.modes) != 1 {
		t.Fatalf("explicit modes triggered additional calls: %v", setter.modes)
	}
}
