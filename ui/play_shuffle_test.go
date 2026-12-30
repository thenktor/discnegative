package ui

import (
	"context"
	"slices"
	"sync"
	"testing"
	"time"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
	"github.com/thenktor/discnegative/backend/mediaprovider"
	"github.com/thenktor/discnegative/backend/player"
)

type shuffleTestProvider struct {
	mediaprovider.MediaProvider
}

func (p *shuffleTestProvider) GetStreamURL(id string, _ *mediaprovider.TranscodeSettings, _ bool) (string, error) {
	return "test://" + id, nil
}

type shuffleTestPlayer struct {
	player.BasePlayerCallbackImpl
	mu     sync.Mutex
	status player.Status
}

func (p *shuffleTestPlayer) Continue() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.status.State = player.Playing
	return nil
}

func (p *shuffleTestPlayer) Pause() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.status.State = player.Paused
	return nil
}

func (p *shuffleTestPlayer) Stop(bool) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.status.State = player.Stopped
	return nil
}

func (p *shuffleTestPlayer) SeekSeconds(float64) error { return nil }
func (p *shuffleTestPlayer) IsSeeking() bool           { return false }
func (p *shuffleTestPlayer) SetVolume(int) error       { return nil }
func (p *shuffleTestPlayer) GetVolume() int            { return 100 }
func (p *shuffleTestPlayer) Destroy()                  {}

func (p *shuffleTestPlayer) GetStatus() player.Status {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.status
}

func (p *shuffleTestPlayer) PlayFile(string, mediaprovider.MediaItemMetadata, float64) error {
	return nil
}

func (p *shuffleTestPlayer) SetNextFile(string, mediaprovider.MediaItemMetadata) error {
	return nil
}

func newShuffleTestModel(t *testing.T, providers ...mediaprovider.MediaProvider) (*Model, *backend.PlaybackManager, chan struct{}) {
	t.Helper()
	cfg := backend.DefaultConfig("test")
	cfg.ReplayGain.Mode = backend.ReplayGainNone
	cfg.Playback.Shuffle = false
	var provider mediaprovider.MediaProvider = &shuffleTestProvider{}
	if len(providers) > 0 {
		provider = providers[0]
	}
	serverManager := &backend.ServerManager{Server: provider}
	testPlayer := &shuffleTestPlayer{status: player.Status{State: player.Playing}}
	ctx, cancel := context.WithCancel(context.Background())
	manager := backend.NewPlaybackManager(ctx, serverManager, nil, testPlayer, &cfg.Playback, &cfg.Scrobbling, &cfg.Transcoding, &cfg.Application)
	t.Cleanup(func() {
		manager.Shutdown()
		cancel()
	})
	changed := make(chan struct{}, 32)
	manager.OnQueueChange(func() {
		select {
		case changed <- struct{}{}:
		default:
		}
	})
	model := &Model{
		App:   &backend.App{Config: cfg, PlaybackManager: manager, ServerManager: serverManager},
		route: mygoUI.NewSignal(routeTracks),
	}
	return model, manager, changed
}

func waitForQueueChange(t *testing.T, changed chan struct{}) {
	t.Helper()
	select {
	case <-changed:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for the play queue command")
	}
}

func drainQueueChanges(changed chan struct{}) {
	for {
		select {
		case <-changed:
		default:
			return
		}
	}
}

func activeQueueIDs(manager *backend.PlaybackManager) []string {
	queue := manager.GetActivePlayQueue()
	ids := make([]string, len(queue))
	for i, item := range queue {
		ids[i] = item.Metadata().ID
	}
	return ids
}

func TestPlayTracksWithShuffleChangesActiveQueue(t *testing.T) {
	model, manager, changed := newShuffleTestModel(t)
	tracks := []*mediaprovider.Track{
		{ID: "a", Title: "A"}, {ID: "b", Title: "B"}, {ID: "c", Title: "C"}, {ID: "d", Title: "D"},
		{ID: "e", Title: "E"}, {ID: "f", Title: "F"}, {ID: "g", Title: "G"}, {ID: "h", Title: "H"},
	}
	original := []string{"a", "b", "c", "d", "e", "f", "g", "h"}

	model.playTracksWithShuffle(tracks, "a", false)
	waitForQueueChange(t, changed)
	if got := activeQueueIDs(manager); !slices.Equal(got, original) {
		t.Fatalf("play changed the original order: %v", got)
	}
	if manager.IsShuffle() {
		t.Fatal("play enabled the global shuffle state")
	}

	for range 8 {
		drainQueueChanges(changed)
		model.playTracksWithShuffle(tracks, "a", true)
		waitForQueueChange(t, changed)
		got := activeQueueIDs(manager)
		if !slices.Equal(got, original) {
			if manager.IsShuffle() {
				t.Fatal("shuffle changed the global shuffle state")
			}
			return
		}
	}
	t.Fatal("shuffle left the active queue in its original order")
}
