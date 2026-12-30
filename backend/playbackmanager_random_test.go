package backend

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/thenktor/discnegative/backend/mediaprovider"
	"github.com/thenktor/discnegative/backend/player"
)

type randomAlbumsProvider struct {
	mediaprovider.MediaProvider
	albums       []*mediaprovider.Album
	iterateCalls atomic.Int32
	getCalls     atomic.Int32
	sortOrder    atomic.Value
}

func newRandomAlbumsProvider(count int) *randomAlbumsProvider {
	provider := &randomAlbumsProvider{}
	for i := 0; i < count; i++ {
		id := fmt.Sprintf("%02d", i)
		provider.albums = append(provider.albums, &mediaprovider.Album{ID: id, Name: id})
	}
	return provider
}

func (p *randomAlbumsProvider) IterateAlbums(sortOrder string, _ mediaprovider.AlbumFilter) mediaprovider.AlbumIterator {
	p.iterateCalls.Add(1)
	p.sortOrder.Store(sortOrder)
	return &randomAlbumIterator{albums: p.albums}
}

func (p *randomAlbumsProvider) GetAlbum(id string) (*mediaprovider.AlbumWithTracks, error) {
	p.getCalls.Add(1)
	for _, album := range p.albums {
		if album.ID == id {
			return &mediaprovider.AlbumWithTracks{
				Album:  *album,
				Tracks: []*mediaprovider.Track{{ID: id + "-track", Title: id}},
			}, nil
		}
	}
	return nil, fmt.Errorf("unknown album %q", id)
}

func (p *randomAlbumsProvider) GetStreamURL(id string, _ *mediaprovider.TranscodeSettings, _ bool) (string, error) {
	return "test://" + id, nil
}

type randomAlbumIterator struct {
	albums []*mediaprovider.Album
	index  int
}

func (i *randomAlbumIterator) Next() *mediaprovider.Album {
	if i.index >= len(i.albums) {
		return nil
	}
	album := i.albums[i.index]
	i.index++
	return album
}

type randomAlbumTestPlayer struct {
	endlessPlayTestPlayer
}

func (p *randomAlbumTestPlayer) PlayFile(string, mediaprovider.MediaItemMetadata, float64) error {
	return nil
}

func (p *randomAlbumTestPlayer) SetNextFile(string, mediaprovider.MediaItemMetadata) error {
	return nil
}

func waitForRandomQueueChange(t *testing.T, changed chan struct{}) {
	t.Helper()
	select {
	case <-changed:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for random album queue update")
	}
}

func TestPlayRandomAlbumsLimitsQueueToTwenty(t *testing.T) {
	provider := newRandomAlbumsProvider(25)
	cfg := DefaultConfig("test")
	cfg.ReplayGain.Mode = ReplayGainNone
	cfg.Playback.Shuffle = false
	ctx, cancel := context.WithCancel(context.Background())
	testPlayer := &randomAlbumTestPlayer{endlessPlayTestPlayer{status: player.Status{State: player.Playing}}}
	manager := NewPlaybackManager(ctx, &ServerManager{Server: provider}, nil, testPlayer, &cfg.Playback, &cfg.Scrobbling, &cfg.Transcoding, &cfg.Application)
	t.Cleanup(func() {
		manager.Shutdown()
		cancel()
	})
	changed := make(chan struct{}, 64)
	manager.OnQueueChange(func() {
		select {
		case changed <- struct{}{}:
		default:
		}
	})

	if err := manager.PlayRandomAlbums(""); err != nil {
		t.Fatal(err)
	}
	if got := provider.iterateCalls.Load(); got != 1 {
		t.Fatalf("album iterator calls = %d, want one", got)
	}
	if got := provider.sortOrder.Load(); got != mediaprovider.AlbumSortRandom {
		t.Fatalf("album sort order = %v, want random", got)
	}
	if got := provider.getCalls.Load(); got != 20 {
		t.Fatalf("albums loaded = %d, want exactly 20", got)
	}
	for range 20 {
		waitForRandomQueueChange(t, changed)
	}

	queue := manager.GetActivePlayQueue()
	if len(queue) != 20 {
		t.Fatalf("queue length = %d, want 20", len(queue))
	}
	if got := queue[0].Metadata().ID; got != "00-track" {
		t.Fatalf("first queued track = %q, want 00-track", got)
	}
	if got := queue[19].Metadata().ID; got != "19-track" {
		t.Fatalf("last queued track = %q, want 19-track", got)
	}
}
