package ui

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
	"github.com/thenktor/discnegative/backend/player"
)

func newNowPlayingStatusTestModel() *Model {
	return &Model{
		tr:          newTranslator("en"),
		route:       mygoUI.NewSignal(routeNowPlaying),
		status:      mygoUI.NewSignal(""),
		loading:     mygoUI.NewSignal(false),
		extras:      &modelExtras{playbackState: mygoUI.NewSignal(int(player.Stopped))},
		position:    mygoUI.NewSignal(0.0),
		duration:    mygoUI.NewSignal(0.0),
		detailTab:   mygoUI.NewSignal(0),
		mediaInfo:   mygoUI.NewSignal(""),
		lyricsLoad:  mygoUI.NewSignal(false),
		relatedLoad: mygoUI.NewSignal(false),
	}
}

func TestNowPlayingLoadingUsesActiveTab(t *testing.T) {
	m := newNowPlayingStatusTestModel()
	m.lyricsLoad.Set(true)
	m.relatedLoad.Set(true)
	if !m.nowPlayingLoading() {
		t.Fatal("lyrics loading is not shown on the lyrics tab")
	}
	m.lyricsLoad.Set(false)
	if m.nowPlayingLoading() {
		t.Fatal("related loading is shown while the lyrics tab is active")
	}
	m.detailTab.Set(1)
	if !m.nowPlayingLoading() {
		t.Fatal("related loading is not shown on the related tab")
	}
	m.relatedLoad.Set(false)
	m.lyricsLoad.Set(true)
	if m.nowPlayingLoading() {
		t.Fatal("lyrics loading is shown while the related tab is active")
	}
}

func TestGlobalStatusLoadingDoesNotChangeLayout(t *testing.T) {
	m := newNowPlayingStatusTestModel()
	tt := mygoUI.NewTester(m.globalStatusBar, 400, 40)
	before, ok := tt.Find("status-bar")
	if !ok {
		t.Fatal("status bar not found")
	}

	m.lyricsLoad.Set(true)
	tt.Frame()
	after, ok := tt.Find("status-bar")
	if !ok {
		t.Fatal("status bar disappeared while loading")
	}
	if after != before {
		t.Fatalf("status bar changed from %+v to %+v while loading", before, after)
	}
	loading, ok := tt.Find("Loading…")
	if !ok {
		t.Fatal("loading text is not visible")
	}
	wantRight := after.X + after.W - 16
	if difference := loading.X + loading.W - wantRight; difference < -1 || difference > 1 {
		t.Fatalf("loading text right edge = %v, want %v", loading.X+loading.W, wantRight)
	}

	m.lyricsLoad.Set(false)
	tt.Frame()
	hidden, _ := tt.Find("status-bar")
	if hidden != before {
		t.Fatalf("status bar changed from %+v to %+v after loading", before, hidden)
	}
}

func TestGlobalStatusText(t *testing.T) {
	m := newNowPlayingStatusTestModel()
	m.route.Set(routeAlbums)
	m.status.Set("Working")
	left, right := m.globalStatusText()
	if left != "Working" || right != "" {
		t.Fatalf("idle status = %q/%q, want Working/empty", left, right)
	}
	m.loading.Set(true)
	left, right = m.globalStatusText()
	if left != "Working" || right != "Loading…" {
		t.Fatalf("loading status = %q/%q, want Working/Loading…", left, right)
	}

	m.route.Set(routeNowPlaying)
	m.mediaInfo.Set("MP3 44.1 kHz, 191 kbps")
	m.status.Set("Server")
	m.loading.Set(false)
	left, right = m.globalStatusText()
	if left != "MP3 44.1 kHz, 191 kbps" || right != "Server" {
		t.Fatalf("Now Playing status = %q/%q", left, right)
	}
	m.lyricsLoad.Set(true)
	_, right = m.globalStatusText()
	if right != "Loading…" {
		t.Fatalf("Now Playing loading = %q, want Loading…", right)
	}
}

func TestGlobalStatusBarHiddenWhenIdleOutsideNowPlaying(t *testing.T) {
	m := newNowPlayingStatusTestModel()
	m.route.Set(routeAlbums)
	tt := mygoUI.NewTester(m.globalStatusBar, 400, 40)
	if rect, ok := tt.Find("status-bar"); ok && rect.W > 0 && rect.H > 0 {
		t.Fatalf("idle status bar is visible outside Now Playing: %+v", rect)
	}
}

func TestGlobalStatusBarAlwaysPresentOnNowPlaying(t *testing.T) {
	m := newNowPlayingStatusTestModel()
	tt := mygoUI.NewTester(m.globalStatusBar, 400, 40)
	rect, ok := tt.Find("status-bar")
	if !ok || rect.H != 26 {
		t.Fatalf("Now Playing status bar = %+v, %v; want permanent 26 DIP bar", rect, ok)
	}
}

func TestNowPlayingStatusHasSeparatorWithoutBackground(t *testing.T) {
	m := newNowPlayingStatusTestModel()
	backdrop := s.RGB(10, 20, 30)
	backdropPixel := color.RGBA{R: backdrop.R, G: backdrop.G, B: backdrop.B, A: 255}
	tt := mygoUI.NewTester(func() {
		mygoUI.Current().SetTheme(mygoUI.LightTheme())
		mygoUI.Column().Style(fillStyle, s.Background(backdrop)).Children(m.globalStatusBar)
	}, 400, 40)
	statusRect := func() mygoUI.Rect {
		rect, ok := tt.Find("status-bar")
		if !ok {
			t.Fatal("status bar not found")
		}
		return rect
	}
	rect := statusRect()
	background := tt.Image().RGBAAt(int(rect.X+rect.W-4), int(rect.Y+rect.H/2))
	if background != backdropPixel {
		t.Fatalf("Now Playing status has its own background: got %+v, want transparent backdrop %+v", background, backdropPixel)
	}
	separator := tt.Image().RGBAAt(int(rect.X+rect.W/2), int(rect.Y))
	if separator == backdropPixel {
		t.Fatal("horizontal separator above Now Playing status is missing")
	}
	for _, x := range []float32{rect.X + 4, rect.X + rect.W/2, rect.X + rect.W - 4} {
		if got := tt.Image().RGBAAt(int(x), int(rect.Y)); got != separator {
			t.Fatalf("separator is not a continuous horizontal line at x=%v: got %+v, want %+v", x, got, separator)
		}
	}

	m.route.Set(routeAlbums)
	m.status.Set("Working")
	tt.Frame()
	rect = statusRect()
	other := tt.Image().RGBAAt(int(rect.X+rect.W-4), int(rect.Y+rect.H/2))
	if other == backdropPixel {
		t.Fatal("other routes lost their solid status overlay")
	}
}

func TestGlobalStatusOverlayDoesNotChangePageLayout(t *testing.T) {
	m := newNowPlayingStatusTestModel()
	m.route.Set(routeAlbums)
	tt := mygoUI.NewTester(func() {
		mygoUI.Column().Style(fillStyle, s.Position(s.Relative)).Children(func() {
			mygoUI.Box().Label("page").Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
			m.globalStatusBar()
		})
	}, 400, 400)
	before, _ := tt.Find("page")

	m.loading.Set(true)
	tt.Frame()
	after, _ := tt.Find("page")
	if after != before {
		t.Fatalf("page changed from %+v to %+v when status appeared", before, after)
	}
	status, ok := tt.Find("status-bar")
	if !ok || status.Y != 374 || status.H != 26 {
		t.Fatalf("overlay status bar = %+v, %v; want y=374 h=26", status, ok)
	}

	m.loading.Set(false)
	tt.Frame()
	hiddenPage, _ := tt.Find("page")
	if hiddenPage != before {
		t.Fatalf("page changed from %+v to %+v when status disappeared", before, hiddenPage)
	}
	if rect, ok := tt.Find("status-bar"); ok && rect.W > 0 && rect.H > 0 {
		t.Fatalf("status bar remained visible after loading: %+v", rect)
	}
}

func TestUpdateRelatedWithoutItemPreservesToolbarStatus(t *testing.T) {
	status := mygoUI.NewSignal("server status")
	relatedLoad := mygoUI.NewSignal(true)
	m := &Model{
		nowPlaying:  mygoUI.NewSignalFunc[mediaprovider.MediaItem](nil, nil),
		relatedLoad: relatedLoad,
		status:      status,
		extras: &modelExtras{
			related: mygoUI.NewSignalFunc([]mediaprovider.MediaItem(nil), nil),
		},
	}
	m.updateRelated()
	if got := status.Peek(); got != "server status" {
		t.Fatalf("toolbar status changed to %q", got)
	}
	if relatedLoad.Peek() {
		t.Fatal("related loading remained active without a current item")
	}
}
