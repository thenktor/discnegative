package ui

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

type artistLoadingProvider struct {
	mediaprovider.MediaProvider
	artist      mediaprovider.ArtistWithAlbums
	tracks      []*mediaprovider.Track
	infoStarted chan struct{}
	releaseInfo chan struct{}
	infoOnce    sync.Once
	releaseOnce sync.Once
	infoCalls   atomic.Int32
}

func newArtistLoadingProvider() *artistLoadingProvider {
	return &artistLoadingProvider{
		artist: mediaprovider.ArtistWithAlbums{
			Artist: mediaprovider.Artist{ID: "artist", Name: "Artist", CoverArtID: "cover"},
			Albums: []*mediaprovider.Album{{ID: "album", Name: "Album A", ArtistNames: []string{"Artist"}}},
		},
		tracks:      []*mediaprovider.Track{{ID: "track", Title: "Track A", ArtistNames: []string{"Artist"}}},
		infoStarted: make(chan struct{}),
		releaseInfo: make(chan struct{}),
	}
}

func (p *artistLoadingProvider) GetArtist(string) (*mediaprovider.ArtistWithAlbums, error) {
	return &p.artist, nil
}

func (p *artistLoadingProvider) GetArtistTracks(string) ([]*mediaprovider.Track, error) {
	return p.tracks, nil
}

func (p *artistLoadingProvider) GetTopTracks(mediaprovider.Artist, int) ([]*mediaprovider.Track, error) {
	return p.tracks, nil
}

func (p *artistLoadingProvider) GetArtistInfo(string) (*mediaprovider.ArtistInfo, error) {
	p.infoCalls.Add(1)
	p.infoOnce.Do(func() { close(p.infoStarted) })
	<-p.releaseInfo
	return &mediaprovider.ArtistInfo{
		Biography:      "<p>Biography</p>",
		SimilarArtists: []*mediaprovider.Artist{{ID: "similar", Name: "Similar Artist"}},
	}, nil
}

func (p *artistLoadingProvider) releaseInfoNow() {
	p.releaseOnce.Do(func() { close(p.releaseInfo) })
}

func waitForArtistCondition(t *testing.T, tt *mygoUI.Tester, condition func() bool, description string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !condition() && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
		tt.Frame()
	}
	if !condition() {
		t.Fatalf("timed out waiting for %s", description)
	}
}

func TestArtistDiscographyLoadsBeforeBiography(t *testing.T) {
	provider := newArtistLoadingProvider()
	defer provider.releaseInfoNow()
	m := newTrackListTestModel("artist:1")
	m.App.ServerManager = &backend.ServerManager{Server: provider}
	var once sync.Once
	tt := mygoUI.NewTester(func() {
		m.ctx = mygoUI.Current()
		once.Do(func() { m.loadRoute("artist:1") })
		mygoUI.Column().Style(fillStyle).Children(func() {
			m.routeContent("artist:1")
			m.detailByline("artist:1")
		})
	}, 800, 600)
	defer tt.Close()

	waitForSignal(t, provider.infoStarted, "artist info request")
	waitForArtistCondition(t, tt, func() bool {
		return len(m.albums.Peek()) == 1 && m.detailTitle.Peek() == "Artist"
	}, "core artist data")

	if !tt.HasText("Album A") {
		t.Fatal("discography is not visible while biography is blocked")
	}
	if !tt.HasText("Artist biography not available.") {
		t.Fatal("biography placeholder is missing while info is loading")
	}
	if m.extras.detailArtistInfo.Peek() != nil {
		t.Fatal("biography arrived before the blocking request was released")
	}
	if m.loading.Peek() {
		t.Fatal("core artist loading did not finish independently of biography")
	}
	if len(m.tracks.Peek()) != 1 || len(m.extras.topTracks.Peek()) != 1 {
		t.Fatal("tracks or top tracks were not published with the core artist data")
	}

	provider.releaseInfoNow()
	waitForArtistCondition(t, tt, func() bool { return m.extras.detailArtistInfo.Peek() != nil }, "biography")
	tt.Frame()
	if !tt.HasText("Biography") {
		t.Fatal("biography did not appear after the info request completed")
	}
	if !tt.HasText("Similar Artist") {
		t.Fatal("similar artists did not appear after the info request completed")
	}
	if got := provider.infoCalls.Load(); got != 1 {
		t.Fatalf("artist info calls = %d, want one", got)
	}
}
