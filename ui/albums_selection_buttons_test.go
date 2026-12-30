package ui

import (
	"fmt"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

type selectionAlbumsProvider struct {
	mediaprovider.MediaProvider
	albums   []*mediaprovider.Album
	getCalls atomic.Int32
}

func newSelectionAlbumsProvider(count int) *selectionAlbumsProvider {
	provider := &selectionAlbumsProvider{}
	for i := 0; i < count; i++ {
		id := fmt.Sprintf("album-%02d", i)
		provider.albums = append(provider.albums, &mediaprovider.Album{ID: id, Name: id})
	}
	return provider
}

func (p *selectionAlbumsProvider) AlbumSortOrders() []string {
	return []string{mediaprovider.AlbumSortRecentlyAdded, mediaprovider.AlbumSortRandom}
}

func (p *selectionAlbumsProvider) GetAlbum(id string) (*mediaprovider.AlbumWithTracks, error) {
	p.getCalls.Add(1)
	for _, album := range p.albums {
		if album.ID == id {
			return &mediaprovider.AlbumWithTracks{
				Album: *album,
				Tracks: []*mediaprovider.Track{
					{ID: id + "-a", Title: id + " A"},
					{ID: id + "-b", Title: id + " B"},
				},
			}, nil
		}
	}
	return nil, fmt.Errorf("unknown album %q", id)
}

func (p *selectionAlbumsProvider) GetStreamURL(id string, _ *mediaprovider.TranscodeSettings, _ bool) (string, error) {
	return "test://" + id, nil
}

func newSelectionAlbumsModel(t *testing.T, provider *selectionAlbumsProvider) (*Model, *backend.PlaybackManager, chan struct{}, *mygoUI.Tester) {
	t.Helper()
	scratch, manager, changed := newShuffleTestModel(t, provider)
	m := newTrackListTestModel(routeAlbums)
	m.App.Config = scratch.App.Config
	m.App.PlaybackManager = manager
	m.App.ServerManager = scratch.App.ServerManager
	m.albums.Set(provider.albums)
	tt := mygoUI.NewTester(func() {
		m.ctx = mygoUI.Current()
		m.browsingControls(routeAlbums)
	}, 1200, 160)
	return m, manager, changed, tt
}

func selectionQueueIDs(albums int) []string {
	ids := make([]string, 0, albums*2)
	for i := 0; i < albums; i++ {
		base := fmt.Sprintf("album-%02d", i)
		ids = append(ids, base+"-a", base+"-b")
	}
	return ids
}

func selectionAlbumOrder(count int) []int {
	order := make([]int, count)
	for i := range order {
		order[i] = i
	}
	return order
}

func albumOrderForTest(ids []string) ([]int, bool) {
	if len(ids)%2 != 0 {
		return nil, false
	}
	order := make([]int, 0, len(ids)/2)
	for i := 0; i < len(ids); i += 2 {
		var first, second int
		var partA, partB string
		if _, err := fmt.Sscanf(ids[i], "album-%d-%s", &first, &partA); err != nil {
			return nil, false
		}
		if _, err := fmt.Sscanf(ids[i+1], "album-%d-%s", &second, &partB); err != nil {
			return nil, false
		}
		if first != second || partA != "a" || partB != "b" {
			return nil, false
		}
		order = append(order, first)
	}
	return order, true
}

func waitForAlbumQueueChange(t *testing.T, tt *mygoUI.Tester, changed chan struct{}) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case <-changed:
			return
		default:
		}
		time.Sleep(time.Millisecond)
		tt.Frame()
	}
	t.Fatal("timed out waiting for the album queue command")
}

func TestAlbumsSelectionButtonLabels(t *testing.T) {
	for _, test := range []struct {
		language string
		play     string
		shuffle  string
		random   string
	}{
		{language: "en", play: "Play selection", shuffle: "Shuffle selection", random: "Play random albums"},
		{language: "de", play: "Auswahl abspielen", shuffle: "Auswahl zufällig abspielen", random: "Zufällige Alben abspielen"},
	} {
		t.Run(test.language, func(t *testing.T) {
			m := newTrackListTestModel(routeAlbums)
			m.tr = newTranslator(test.language)
			m.App.ServerManager = &backend.ServerManager{Server: newSelectionAlbumsProvider(1)}
			tt := mygoUI.NewTester(func() { m.browsingControls(routeAlbums) }, 1200, 160)
			defer tt.Close()
			if !tt.HasText(test.play) || !tt.HasText(test.shuffle) {
				t.Fatalf("selection labels are missing: %q / %q", test.play, test.shuffle)
			}
			if _, ok := tt.AccessNamed("Play albums"); ok {
				t.Fatal("old Play albums label is still present")
			}
			if _, ok := tt.AccessNamed("Shuffle albums"); ok {
				t.Fatal("old Shuffle albums label is still present")
			}
			if !tt.HasText(test.random) {
				t.Fatal("independent random albums button changed")
			}
		})
	}
}

func TestPlayAllAlbumsCapsAt50AndPreservesOrder(t *testing.T) {
	provider := newSelectionAlbumsProvider(55)
	_, manager, changed, tt := newSelectionAlbumsModel(t, provider)
	defer tt.Close()
	if err := tt.Click("Play selection"); err != nil {
		t.Fatal(err)
	}
	waitForAlbumQueueChange(t, tt, changed)
	if got := provider.getCalls.Load(); got != 50 {
		t.Fatalf("albums loaded = %d, want 50", got)
	}
	if got := activeQueueIDs(manager); !slices.Equal(got, selectionQueueIDs(50)) {
		t.Fatalf("album order or cap is wrong: got %d tracks", len(got))
	}
}

func TestPlayAllAlbumsShufflesAlbumBlocks(t *testing.T) {
	provider := newSelectionAlbumsProvider(55)
	_, manager, changed, tt := newSelectionAlbumsModel(t, provider)
	defer tt.Close()
	original := selectionAlbumOrder(50)
	for attempt := 0; attempt < 8; attempt++ {
		drainQueueChanges(changed)
		if err := tt.Click("Shuffle selection"); err != nil {
			t.Fatal(err)
		}
		waitForAlbumQueueChange(t, tt, changed)
		if got := provider.getCalls.Load(); got != int32(50*(attempt+1)) {
			t.Fatalf("albums loaded after attempt %d = %d, want %d", attempt+1, got, 50*(attempt+1))
		}
		ids := activeQueueIDs(manager)
		if len(ids) != 100 {
			t.Fatalf("queue length = %d, want 100 tracks from 50 albums", len(ids))
		}
		order, ok := albumOrderForTest(ids)
		if !ok {
			t.Fatal("tracks from one album were split or reordered inside the album")
		}
		if !slices.Equal(order, original) {
			if manager.IsShuffle() {
				t.Fatal("album shuffle changed the global shuffle state")
			}
			return
		}
	}
	t.Fatal("album order never changed")
}
