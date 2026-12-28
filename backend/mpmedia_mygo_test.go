//go:build (darwin && !ios) || windows || linux

package backend

import (
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/thenktor/discnegative/backend/mediaprovider"
	"github.com/thenktor/discnegative/backend/player"
)

func mediaTestFileURL(path string) string {
	if runtime.GOOS == "windows" {
		return path
	}
	return (&url.URL{Scheme: "file", Path: path}).String()
}

type fakeNowPlayingController struct {
	mu        sync.Mutex
	infos     []mygo.NowPlayingInfo
	states    []mygo.PlaybackState
	positions []time.Duration
	clears    int
	command   func(mygo.MediaCommand, time.Duration)
	off       bool
}

func (f *fakeNowPlayingController) Set(info mygo.NowPlayingInfo) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.infos = append(f.infos, info)
}

func (f *fakeNowPlayingController) SetPlayback(state mygo.PlaybackState, position time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.states = append(f.states, state)
	f.positions = append(f.positions, position)
}

func (f *fakeNowPlayingController) Clear() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.clears++
}

func (f *fakeNowPlayingController) OnCommand(fn func(mygo.MediaCommand, time.Duration)) func() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.command = fn
	return func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.off = true
	}
}

func (f *fakeNowPlayingController) infoSnapshot() []mygo.NowPlayingInfo {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]mygo.NowPlayingInfo(nil), f.infos...)
}

func (f *fakeNowPlayingController) playbackSnapshot() ([]mygo.PlaybackState, []time.Duration, int, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]mygo.PlaybackState(nil), f.states...), append([]time.Duration(nil), f.positions...), f.clears, f.off
}

func (f *fakeNowPlayingController) emit(command mygo.MediaCommand, position time.Duration) {
	f.mu.Lock()
	fn := f.command
	f.mu.Unlock()
	if fn != nil {
		fn(command, position)
	}
}

type fakeMediaPlaybackManager struct {
	mu          sync.Mutex
	status      PlaybackStatus
	songChange  func(mediaprovider.MediaItem, *mediaprovider.Track)
	radioChange func(string, string, string)
	stopped     func()
	seek        func()
	paused      func()
	playing     func()
	calls       []string
}

func (f *fakeMediaPlaybackManager) PlaybackStatus() PlaybackStatus {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.status
}

func (f *fakeMediaPlaybackManager) setStatus(state player.State, position float64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.status.State = state
	f.status.TimePos = position
}

func (f *fakeMediaPlaybackManager) OnSongChange(fn func(mediaprovider.MediaItem, *mediaprovider.Track)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.songChange = fn
}

func (f *fakeMediaPlaybackManager) OnRadioMetadataChange(fn func(string, string, string)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.radioChange = fn
}

func (f *fakeMediaPlaybackManager) OnStopped(fn func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stopped = fn
}

func (f *fakeMediaPlaybackManager) OnSeek(fn func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.seek = fn
}

func (f *fakeMediaPlaybackManager) OnPaused(fn func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.paused = fn
}

func (f *fakeMediaPlaybackManager) OnPlaying(fn func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.playing = fn
}

func (f *fakeMediaPlaybackManager) record(call string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, call)
}

func (f *fakeMediaPlaybackManager) Pause()              { f.record("pause") }
func (f *fakeMediaPlaybackManager) Continue()           { f.record("continue") }
func (f *fakeMediaPlaybackManager) Stop()               { f.record("stop") }
func (f *fakeMediaPlaybackManager) PlayPause()          { f.record("toggle") }
func (f *fakeMediaPlaybackManager) SeekNext()           { f.record("next") }
func (f *fakeMediaPlaybackManager) SeekBackOrPrevious() { f.record("previous") }
func (f *fakeMediaPlaybackManager) SeekSeconds(seconds float64) {
	f.record("seek:" + time.Duration(seconds*float64(time.Second)).String())
}

func (f *fakeMediaPlaybackManager) emitSong(item mediaprovider.MediaItem) {
	f.mu.Lock()
	fn := f.songChange
	f.mu.Unlock()
	if fn != nil {
		fn(item, nil)
	}
}

func (f *fakeMediaPlaybackManager) emitRadio(name, title, artist string) {
	f.mu.Lock()
	fn := f.radioChange
	f.mu.Unlock()
	if fn != nil {
		fn(name, title, artist)
	}
}

func (f *fakeMediaPlaybackManager) emitStopped() {
	f.mu.Lock()
	fn := f.stopped
	f.mu.Unlock()
	if fn != nil {
		fn()
	}
}

func (f *fakeMediaPlaybackManager) emitPaused() {
	f.mu.Lock()
	fn := f.paused
	f.mu.Unlock()
	if fn != nil {
		fn()
	}
}

func (f *fakeMediaPlaybackManager) callSnapshot() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.calls...)
}

func waitForMediaInfos(t *testing.T, nowPlaying *fakeNowPlayingController, count int) []mygo.NowPlayingInfo {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		infos := nowPlaying.infoSnapshot()
		if len(infos) >= count {
			return infos
		}
		time.Sleep(time.Millisecond)
	}
	infos := nowPlaying.infoSnapshot()
	t.Fatalf("timed out waiting for %d Now Playing updates; got %d", count, len(infos))
	return nil
}

func TestMPMediaHandlerMetadataPlaybackAndCommands(t *testing.T) {
	manager := &fakeMediaPlaybackManager{status: PlaybackStatus{State: player.Playing, TimePos: 12, Duration: 240}}
	nowPlaying := &fakeNowPlayingController{}
	coverPath := filepath.Join(t.TempDir(), "cover image.png")
	coverBytes := []byte{0x89, 0x50, 0x4e, 0x47, 1, 2, 3}
	if err := os.WriteFile(coverPath, coverBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	coverURL := mediaTestFileURL(coverPath)
	handler, err := newMPMediaHandler(manager, func(id string) (string, error) {
		if id != "cover" {
			t.Errorf("artwork ID = %q, want cover", id)
		}
		return coverURL, nil
	}, nowPlaying).init()
	if err != nil {
		t.Fatal(err)
	}

	manager.emitSong(&mediaprovider.Track{
		ID: "track", Title: "Title", ArtistNames: []string{"Artist One", "Artist Two"},
		Album: "Album", CoverArtID: "cover", Duration: 4 * time.Minute,
	})
	infos := waitForMediaInfos(t, nowPlaying, 1)
	info := infos[0]
	if info.Title != "Title" || info.Artist != "Artist One, Artist Two" || !slices.Equal(info.Artists, []string{"Artist One", "Artist Two"}) || info.Album != "Album" {
		t.Fatalf("unexpected metadata: %+v", info)
	}
	if info.Duration != 4*time.Minute || info.Position != 12*time.Second || info.State != mygo.PlaybackPlaying {
		t.Fatalf("unexpected playback info: %+v", info)
	}
	if !slices.Equal(info.Artwork, coverBytes) {
		t.Fatalf("artwork = %v, want %v", info.Artwork, coverBytes)
	}
	for _, command := range []mygo.MediaCommand{mygo.MediaPlay, mygo.MediaPause, mygo.MediaStop, mygo.MediaNext, mygo.MediaPrevious, mygo.MediaSeek} {
		if info.Commands&command == 0 {
			t.Errorf("command %v is not enabled: %v", command, info.Commands)
		}
	}

	nowPlaying.emit(mygo.MediaPause, 0)
	nowPlaying.emit(mygo.MediaPlay, 0)
	nowPlaying.emit(mygo.MediaStop, 0)
	nowPlaying.emit(mygo.MediaNext, 0)
	nowPlaying.emit(mygo.MediaPrevious, 0)
	nowPlaying.emit(mygo.MediaSeek, 30*time.Second)
	handler.OnCommandTogglePlayPause()
	wantCalls := []string{"pause", "continue", "stop", "next", "previous", "seek:30s", "toggle"}
	if got := manager.callSnapshot(); !slices.Equal(got, wantCalls) {
		t.Fatalf("command calls = %v, want %v", got, wantCalls)
	}

	manager.setStatus(player.Paused, 20)
	manager.emitPaused()
	manager.setStatus(player.Stopped, 0)
	manager.emitStopped()
	states, positions, _, _ := nowPlaying.playbackSnapshot()
	if len(states) != 2 || states[0] != mygo.PlaybackPaused || states[1] != mygo.PlaybackStopped || positions[0] != 20*time.Second || positions[1] != 0 {
		t.Fatalf("playback updates = %v/%v", states, positions)
	}

	handler.Close()
	_, _, clears, off := nowPlaying.playbackSnapshot()
	if !off || clears == 0 {
		t.Fatalf("Close did not unregister and clear: off=%v clears=%d", off, clears)
	}
}

func TestMPMediaHandlerRadioMetadataAndSeekRules(t *testing.T) {
	manager := &fakeMediaPlaybackManager{status: PlaybackStatus{State: player.Playing}}
	nowPlaying := &fakeNowPlayingController{}
	handler, err := newMPMediaHandler(manager, func(string) (string, error) { return "", nil }, nowPlaying).init()
	if err != nil {
		t.Fatal(err)
	}
	defer handler.Close()

	manager.emitSong(&mediaprovider.RadioStation{ID: "radio", StationName: "Station", Title: "Song", Artists: []string{"Artist"}, CoverArtID: "cover"})
	infos := waitForMediaInfos(t, nowPlaying, 1)
	if infos[0].Title != "Song" || infos[0].Album != "Station" || infos[0].Duration != 0 || infos[0].Commands&mygo.MediaSeek != 0 {
		t.Fatalf("unexpected radio info: %+v", infos[0])
	}

	manager.emitRadio("Station", "New Song", "New Artist")
	infos = waitForMediaInfos(t, nowPlaying, 2)
	if infos[1].Title != "New Song" || infos[1].Album != "Station" || !slices.Equal(infos[1].Artists, []string{"New Artist"}) {
		t.Fatalf("unexpected ICY metadata: %+v", infos[1])
	}
	manager.emitRadio("Station", "", "")
	infos = waitForMediaInfos(t, nowPlaying, 3)
	if infos[2].Title != "Station" {
		t.Fatalf("radio fallback title = %q, want Station", infos[2].Title)
	}

	manager.emitSong(nil)
	deadline := time.Now().Add(2 * time.Second)
	for {
		_, _, clears, _ := nowPlaying.playbackSnapshot()
		if clears > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("nil media item did not clear Now Playing")
		}
		time.Sleep(time.Millisecond)
	}
}

func TestMPMediaHandlerRejectsStaleArtwork(t *testing.T) {
	manager := &fakeMediaPlaybackManager{status: PlaybackStatus{State: player.Playing}}
	nowPlaying := &fakeNowPlayingController{}
	dir := t.TempDir()
	oldPath := filepath.Join(dir, "old.png")
	newPath := filepath.Join(dir, "new.png")
	if err := os.WriteFile(oldPath, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(newPath, []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	started := make(chan struct{})
	release := make(chan struct{})
	handler, err := newMPMediaHandler(manager, func(id string) (string, error) {
		if id == "old" {
			close(started)
			<-release
			return mediaTestFileURL(oldPath), nil
		}
		if id == "new" {
			return mediaTestFileURL(newPath), nil
		}
		return "", errors.New("unknown cover")
	}, nowPlaying).init()
	if err != nil {
		t.Fatal(err)
	}
	defer handler.Close()

	manager.emitSong(&mediaprovider.Track{ID: "old", Title: "Old", CoverArtID: "old", Duration: time.Minute})
	<-started
	manager.emitSong(&mediaprovider.Track{ID: "new", Title: "New", CoverArtID: "new", Duration: time.Minute})
	infos := waitForMediaInfos(t, nowPlaying, 1)
	if infos[0].Title != "New" || !slices.Equal(infos[0].Artwork, []byte("new")) {
		t.Fatalf("new metadata did not win: %+v", infos[0])
	}
	close(release)
	time.Sleep(20 * time.Millisecond)
	if infos := nowPlaying.infoSnapshot(); len(infos) != 1 || infos[0].Title != "New" {
		t.Fatalf("stale artwork overwrote new metadata: %+v", infos)
	}
}

func TestMPMediaHandlerCloseIgnoresLateCallbacks(t *testing.T) {
	manager := &fakeMediaPlaybackManager{status: PlaybackStatus{State: player.Playing}}
	nowPlaying := &fakeNowPlayingController{}
	handler, err := newMPMediaHandler(manager, func(string) (string, error) { return "", nil }, nowPlaying).init()
	if err != nil {
		t.Fatal(err)
	}
	handler.Close()
	handler.Close()

	manager.emitSong(&mediaprovider.Track{ID: "late", Title: "Late", Duration: time.Minute})
	manager.emitPaused()
	nowPlaying.emit(mygo.MediaNext, 0)
	time.Sleep(20 * time.Millisecond)

	if infos := nowPlaying.infoSnapshot(); len(infos) != 0 {
		t.Fatalf("metadata arrived after Close: %+v", infos)
	}
	states, _, clears, off := nowPlaying.playbackSnapshot()
	if len(states) != 0 || clears != 1 || !off {
		t.Fatalf("unexpected Close state: states=%v clears=%d off=%v", states, clears, off)
	}
	if calls := manager.callSnapshot(); len(calls) != 0 {
		t.Fatalf("commands arrived after Close: %v", calls)
	}
}
