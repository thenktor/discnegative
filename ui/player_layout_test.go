package ui

import (
	"image"
	"image/color"
	"strings"
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
)

func newPlayerBarTestModel() *Model {
	m := newTrackListTestModel(routeNowPlaying)
	m.nowPlaying.Set(fullTracklistTestTrack())
	m.playing = mygoUI.NewSignal(false)
	m.position = mygoUI.NewSignal(0.0)
	m.duration = mygoUI.NewSignal(100.0)
	m.seek = mygoUI.NewSignal(0.0)
	m.volume = mygoUI.NewSignal(100.0)
	m.shuffle = mygoUI.NewSignal(false)
	m.loopMode = mygoUI.NewSignal(int(backend.LoopNone))
	m.queue = mygoUI.NewSignalFunc([]queueItem(nil), nil)
	m.extras.endless = mygoUI.NewSignal(false)
	return m
}

func TestPlayerMenuStaysNextToTrackTitle(t *testing.T) {
	for _, test := range []struct {
		name  string
		title string
	}{{"short", "Song"}, {"long", strings.Repeat("Long track title ", 20)}} {
		m := newPlayerBarTestModel()
		track := fullTracklistTestTrack()
		track.Title = test.title
		m.nowPlaying.Set(track)
		tt := mygoUI.NewTester(m.playerNowPlayingCard, 700, 120)
		link, ok := tt.AccessByRole(mygoUI.RoleLink, test.title)
		if !ok {
			t.Fatalf("%s title link is missing", test.name)
		}
		actions, ok := tt.Find("Actions")
		if !ok {
			t.Fatalf("%s actions menu is missing", test.name)
		}
		_, titleRight := playerTextInkBounds(tt.Image(), link.Bounds, tt.Image().RGBAAt(0, 0))
		gap := actions.X - float32(titleRight+1)
		if gap < 0 || gap > 16 {
			t.Errorf("%s title: menu is not directly adjacent, visible gap = %v DIP (link %+v menu %+v)", test.name, gap, link.Bounds, actions)
		}
		if link.Bounds.H > 25 {
			t.Errorf("%s title wraps to multiple lines: %+v", test.name, link.Bounds)
		}
		tt.Close()
	}
}

func playerTextInkBounds(img *image.RGBA, rect mygoUI.Rect, background color.RGBA) (minX, maxX int) {
	bounds := img.Bounds()
	x0 := max(bounds.Min.X, int(rect.X))
	x1 := min(bounds.Max.X, int(rect.X+rect.W))
	y0 := max(bounds.Min.Y, int(rect.Y))
	y1 := min(bounds.Max.Y, int(rect.Y+rect.H))
	minX, maxX = x1, x0-1
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if img.RGBAAt(x, y) == background {
				continue
			}
			minX = min(minX, x)
			maxX = max(maxX, x)
		}
	}
	return minX, maxX
}

func TestPlayerSeekTimeGapsAreEqual(t *testing.T) {
	m := newPlayerBarTestModel()
	m.position.Set(65)
	m.seek.Set(65)
	tt := mygoUI.NewTester(func() {
		mygoUI.Current().SetTheme(mygoUI.LightTheme())
		m.playerBar()
	}, 1200, 140)
	position, positionOK := tt.AccessByRole(mygoUI.RoleText, "1:05")
	duration, durationOK := tt.AccessByRole(mygoUI.RoleText, "1:40")
	seek, seekOK := tt.Find("Seek")
	if !positionOK || !durationOK || !seekOK {
		t.Fatalf("missing seek geometry: position=%+v/%v duration=%+v/%v seek=%+v/%v", position, positionOK, duration, durationOK, seek, seekOK)
	}
	background := tt.Image().RGBAAt(0, 0)
	_, positionRight := playerTextInkBounds(tt.Image(), position.Bounds, background)
	durationLeft, _ := playerTextInkBounds(tt.Image(), duration.Bounds, background)
	leftGap := seek.X - float32(positionRight+1)
	rightGap := float32(durationLeft) - (seek.X + seek.W)
	if leftGap < 8 {
		t.Errorf("current-time gap is too small: %v DIP", leftGap)
	}
	if difference := leftGap - rightGap; difference < -3 || difference > 3 {
		t.Errorf("seek time gaps differ: current-time=%v total-time=%v", leftGap, rightGap)
	}
}

func TestPlayerCaptionRowsHaveEqualFyneSpacing(t *testing.T) {
	m := newPlayerBarTestModel()
	tt := mygoUI.NewTester(m.playerNowPlayingCard, 700, 120)
	track, trackOK := tt.Find("player-track")
	artist, artistOK := tt.Find("player-artist")
	album, albumOK := tt.Find("player-album")
	captions, captionsOK := tt.Find("player-captions")
	cover, coverOK := tt.Find("player-cover")
	if !trackOK || !artistOK || !albumOK || !captionsOK || !coverOK {
		t.Fatalf("missing caption geometry: track=%+v/%v artist=%+v/%v album=%+v/%v captions=%+v/%v cover=%+v/%v", track, trackOK, artist, artistOK, album, albumOK, captions, captionsOK, cover, coverOK)
	}
	for name, rect := range map[string]mygoUI.Rect{"track": track, "artist": artist, "album": album} {
		if rect.H != playerCaptionRowHeight {
			t.Errorf("%s row height = %v, want %v", name, rect.H, playerCaptionRowHeight)
		}
	}
	firstGap := artist.Y - (track.Y + track.H)
	secondGap := album.Y - (artist.Y + artist.H)
	if firstGap != playerCaptionGap || secondGap != playerCaptionGap {
		t.Errorf("caption gaps = %v/%v, want %v/%v", firstGap, secondGap, playerCaptionGap, playerCaptionGap)
	}
	trackMiddle := track.Y + track.H/2
	artistMiddle := artist.Y + artist.H/2
	albumMiddle := album.Y + album.H/2
	firstSpacing := artistMiddle - trackMiddle
	secondSpacing := albumMiddle - artistMiddle
	if difference := firstSpacing - secondSpacing; difference < -1 || difference > 1 {
		t.Errorf("visible caption spacing differs: track-artist=%v artist-album=%v", firstSpacing, secondSpacing)
	}
	if firstSpacing < 24 {
		t.Errorf("caption lines are not visibly separated: spacing=%v", firstSpacing)
	}
	wantCaptionsHeight := float32(3*playerCaptionRowHeight + 2*playerCaptionGap)
	if captions.H != wantCaptionsHeight {
		t.Errorf("captions height = %v, want %v", captions.H, wantCaptionsHeight)
	}
	if cover.H-captions.H > 4 {
		t.Errorf("captions do not use the Fyne cover height: cover=%v captions=%v", cover.H, captions.H)
	}
}

func TestPlayerBarMatchesFyneWidthDistribution(t *testing.T) {
	for _, width := range []int{800, 1200, 1440} {
		m := newPlayerBarTestModel()
		tt := mygoUI.NewTester(m.playerBar, float32(width), 140)
		left, leftOK := tt.Find("player-now-playing")
		middle, middleOK := tt.Find("player-controls")
		right, rightOK := tt.Find("player-aux")
		seek, seekOK := tt.Find("Seek")
		if !leftOK || !middleOK || !rightOK || !seekOK {
			t.Fatalf("width %d: missing player geometry: left=%+v/%v middle=%+v/%v right=%+v/%v seek=%+v/%v", width, left, leftOK, middle, middleOK, right, rightOK, seek, seekOK)
		}

		contentWidth := float32(width - 8)
		wantMiddle := max(float32(300), contentWidth*0.4)
		if difference := middle.W - wantMiddle; difference < -2 || difference > 2 {
			t.Errorf("width %d: middle width = %v, want Fyne fraction %v", width, middle.W, wantMiddle)
		}
		if difference := left.W - right.W; difference < -2 || difference > 2 {
			t.Errorf("width %d: left/right widths differ: left=%v right=%v", width, left.W, right.W)
		}
		wantSeek := middle.W - 110
		if difference := seek.W - wantSeek; difference < -2 || difference > 2 {
			t.Errorf("width %d: seek width = %v, want middle minus two 55 DIP labels %v", width, seek.W, wantSeek)
		}
		if width == 1440 && left.W <= 300 {
			t.Errorf("left current-track area did not grow beyond its old 300 DIP width: %+v", left)
		}
		tt.Close()
	}
}
