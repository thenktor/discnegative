package ui

import (
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
)

func TestAlbumsRandomButtonReplacesMenu(t *testing.T) {
	provider := newFilterBlockingProvider()
	scratch, manager, _ := newShuffleTestModel(t, provider)
	m := newTrackListTestModel(routeAlbums)
	m.App.PlaybackManager = manager
	m.App.ServerManager = scratch.App.ServerManager
	m.extras.settingsPlayInOrder = mygoUI.NewSignal(false)
	tt := mygoUI.NewTester(func() {
		m.ctx = mygoUI.Current()
		m.browsingControls(routeAlbums)
	}, 1200, 160)
	defer tt.Close()

	if _, ok := tt.Find("Play random albums"); !ok {
		t.Fatal("direct random albums button is missing")
	}
	if _, ok := tt.AccessNamed("Play random tracks"); ok {
		t.Fatal("random tracks menu is still present on the albums page")
	}
	m.closed.Store(true)
	if err := tt.Click("Play random albums"); err != nil {
		t.Fatalf("click random albums button: %v", err)
	}
	waitForSignal(t, provider.albumStarted, "random album request")
	if got := provider.albumCalls.Load(); got != 1 {
		t.Fatalf("random album requests = %d, want one direct request", got)
	}
	close(provider.release)
}

func TestAlbumsRandomButtonGermanLabel(t *testing.T) {
	m := newTrackListTestModel(routeAlbums)
	m.App.ServerManager = &backend.ServerManager{Server: newFilterBlockingProvider()}
	m.tr = newTranslator("de")
	m.extras.settingsPlayInOrder = mygoUI.NewSignal(false)
	tt := mygoUI.NewTester(func() { m.browsingControls(routeAlbums) }, 1200, 160)
	defer tt.Close()
	if !tt.HasText("Zufällige Alben abspielen") {
		t.Fatal("German random albums button label is missing")
	}
}

func TestTracksPageKeepsRandomTracksButton(t *testing.T) {
	m := newPageStateTestModel()
	m.route.Set(routeTracks)
	tt := mygoUI.NewTester(func() { m.browsingControls(routeTracks) }, 1200, 160)
	defer tt.Close()
	if _, ok := tt.Find("Play random tracks"); !ok {
		t.Fatal("random tracks button was removed from the tracks page")
	}
}
