package ui

import (
	"testing"

	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func requireRectNear(t *testing.T, got, want mygoUI.Rect) {
	t.Helper()
	values := [][2]float32{{got.X, want.X}, {got.Y, want.Y}, {got.W, want.W}, {got.H, want.H}}
	for _, pair := range values {
		difference := pair[0] - pair[1]
		if difference < 0 {
			difference = -difference
		}
		if difference > 0.01 {
			t.Fatalf("rect = %+v, want %+v", got, want)
		}
	}
}

func TestNowPlayingMainContentGeometry(t *testing.T) {
	tt := mygoUI.NewTester(func() {
		nowPlayingMainContent(
			func() {
				mygoUI.Box().Label("left").Style(s.Width(s.Percent(80)), s.Height(s.Percent(80)))
			},
			func() {
				mygoUI.Box().Label("right").Style(s.Width(s.Percent(80)), s.Height(s.Percent(80)))
			},
		)
	}, 1000, 600)
	left, _ := tt.Find("left")
	right, _ := tt.Find("right")
	requireRectNear(t, left, mygoUI.Rect{X: 50, Y: 60, W: 400, H: 480})
	requireRectNear(t, right, mygoUI.Rect{X: 550, Y: 60, W: 400, H: 480})
}

func newNowPlayingLayoutModel(t *testing.T) *Model {
	t.Helper()
	m := newCoverTestModel()
	previous := currentThemeManager
	t.Cleanup(func() { currentThemeManager = previous })
	themes := newThemeManager(&backend.App{Config: backend.DefaultConfig("test")})
	themes.rebuild()
	m.themes = themes
	m.nowPlaying = mygoUI.NewSignalFunc[mediaprovider.MediaItem](nil, nil)
	m.nowCoverID = mygoUI.NewSignal("")
	m.extras.settingsShowYears = mygoUI.NewSignal(true)
	m.extras.settingsDisableFavorites = mygoUI.NewSignal(false)
	m.extras.settingsDisableRatings = mygoUI.NewSignal(false)
	m.nowPlaying.Set(&mediaprovider.Track{
		Title: "Song", ArtistNames: []string{"Artist"}, ArtistIDs: []string{"artist"},
		Album: "Album", AlbumID: "album", Year: 2024,
	})
	return m
}

func TestNowPlayingCoverGrowsAndStaysSquare(t *testing.T) {
	for _, test := range []struct {
		name   string
		height float32
	}{
		{name: "normal height", height: 700},
		{name: "limited height", height: 500},
	} {
		t.Run(test.name, func(t *testing.T) {
			m := newNowPlayingLayoutModel(t)
			tt := mygoUI.NewTester(func() {
				nowPlayingMainContent(m.nowPlayingCoverCard, func() {
					mygoUI.Box().Label("right").Style(s.Width(s.Percent(80)), s.Height(s.Percent(80)))
				})
			}, 1000, test.height)
			for range 3 {
				tt.Frame()
			}
			tt.Frame()
			if tt.FrameRequested() {
				t.Fatal("cover layout keeps requesting frames after it should have settled")
			}
			card, _ := tt.Find("now-playing-card")
			cover, _ := tt.Find("now-playing-cover")
			title, _ := tt.Find("now-playing-title")
			artist, _ := tt.Find("now-playing-artist")
			album, _ := tt.Find("now-playing-album")
			actions, _ := tt.Find("now-playing-actions")
			captionsHeight := title.H + artist.H + album.H + actions.H + 4*nowPlayingCardGap
			expected := min(card.W, card.H-captionsHeight)
			if difference := cover.W - expected; difference < -1 || difference > 1 {
				t.Fatalf("cover width = %v, want %v (card %+v, captions %v)", cover.W, expected, card, captionsHeight)
			}
			if cover.W != cover.H {
				t.Fatalf("cover is not square: %+v", cover)
			}
			if title.W != cover.W || artist.W != cover.W || album.W != cover.W || actions.W != cover.W {
				t.Fatalf("caption widths do not match cover %+v: title %+v artist %+v album %+v actions %+v", cover, title, artist, album, actions)
			}
			if test.height == 700 && cover.W <= 300 {
				t.Fatalf("cover did not grow beyond the old 300 DIP size: %+v", cover)
			}
			if test.height == 500 && cover.W >= 400 {
				t.Fatalf("cover ignored the limited height: %+v", cover)
			}
			if title.H <= artist.H {
				t.Fatalf("title height %v is not larger than artist height %v", title.H, artist.H)
			}
		})
	}
}

func TestFyneFontSizes(t *testing.T) {
	if fyneTextSize != 14 || fyneSubTextSize != 13 || fyneSubHeadingSize != 18 || fyneSubSubHeadingSize != 15.5 || fyneSuffixSize != 12 {
		t.Fatal("font sizes do not match the original Fyne theme")
	}
	if got := s.Resolve(mutedStyle).FontSize(); got != fyneSubTextSize {
		t.Fatalf("secondary text size = %v, want %v", got, fyneSubTextSize)
	}
	m, _ := newBundledThemeTestManager(t, "")
	if m.light.FontSize != fyneTextSize || m.dark.FontSize != fyneTextSize {
		t.Fatalf("theme font sizes = %v/%v, want %v", m.light.FontSize, m.dark.FontSize, fyneTextSize)
	}
}
