package ui

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func TestReleaseTypeLabels(t *testing.T) {
	m := &Model{tr: newTranslator("en")}
	tests := []struct {
		name  string
		types mediaprovider.ReleaseTypes
		want  string
	}{
		{name: "album", types: mediaprovider.ReleaseTypeAlbum, want: "Album"},
		{name: "audiobook", types: mediaprovider.ReleaseTypeAudiobook, want: "Audiobook"},
		{name: "audio drama", types: mediaprovider.ReleaseTypeAudioDrama, want: "Audio Drama"},
		{name: "broadcast", types: mediaprovider.ReleaseTypeBroadcast, want: "Broadcast"},
		{name: "dj mix", types: mediaprovider.ReleaseTypeDJMix, want: "DJ-Mix"},
		{name: "ep", types: mediaprovider.ReleaseTypeEP, want: "EP"},
		{name: "field recording", types: mediaprovider.ReleaseTypeFieldRecording, want: "Field Recording"},
		{name: "interview", types: mediaprovider.ReleaseTypeInterview, want: "Interview"},
		{name: "mixtape", types: mediaprovider.ReleaseTypeMixtape, want: "Mixtape"},
		{name: "single", types: mediaprovider.ReleaseTypeSingle, want: "Single"},
		{name: "soundtrack", types: mediaprovider.ReleaseTypeSoundtrack, want: "Soundtrack"},
		{name: "live compilation", types: mediaprovider.ReleaseTypeLive | mediaprovider.ReleaseTypeCompilation | mediaprovider.ReleaseTypeAlbum, want: "Live Compilation Album"},
		{name: "remix ep", types: mediaprovider.ReleaseTypeRemix | mediaprovider.ReleaseTypeEP, want: "Remix EP"},
		{name: "all modifiers", types: mediaprovider.ReleaseTypeLive | mediaprovider.ReleaseTypeDemo | mediaprovider.ReleaseTypeRemix | mediaprovider.ReleaseTypeSpokenWord | mediaprovider.ReleaseTypeCompilation | mediaprovider.ReleaseTypeAlbum, want: "Live Demo Remix Spoken Word Compilation Album"},
		{name: "base type priority", types: mediaprovider.ReleaseTypeAudiobook | mediaprovider.ReleaseTypeBroadcast, want: "Audiobook"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := m.releaseTypeLabel(test.types); got != test.want {
				t.Fatalf("releaseTypeLabel() = %q, want %q", got, test.want)
			}
		})
	}
}

func initMetadataInfoSignals(m *Model) {
	m.extras.infoTrack = mygoUI.NewSignal[*mediaprovider.Track](nil)
	m.extras.infoLinks = mygoUI.NewSignalFunc([]infoLink(nil), nil)
	m.extras.infoTitle = mygoUI.NewSignal("")
	m.extras.infoBody = mygoUI.NewSignal("")
	m.extras.infoCoverID = mygoUI.NewSignal("")
	m.extras.infoImage = mygoUI.NewSignal[mygoUI.ImageSource](nil)
	m.extras.infoURL = mygoUI.NewSignal("")
	m.extras.infoCopyText = mygoUI.NewSignal("")
	m.extras.infoKind = mygoUI.NewSignal("")
	m.extras.infoOpen = mygoUI.NewSignal(false)
}

func TestTrackInfoIncludesContentTypeAndExtension(t *testing.T) {
	m := newCoverTestModel()
	initMetadataInfoSignals(m)
	m.showTrackInfo(&mediaprovider.Track{Title: "Song", ContentType: "audio/mpeg", Extension: "mp3"})
	body := m.extras.infoBody.Peek()
	for _, want := range []string{"Content type: audio/mpeg", "File type: mp3"} {
		if !strings.Contains(body, want) {
			t.Errorf("track info does not contain %q:\n%s", want, body)
		}
	}
	if !m.extras.infoOpen.Peek() {
		t.Fatal("track info dialog did not open")
	}
}

func TestSearchResultSubtitles(t *testing.T) {
	m := newCoverTestModel()
	tests := []struct {
		name   string
		result *mediaprovider.SearchResult
		want   string
	}{
		{name: "one album", result: &mediaprovider.SearchResult{Type: mediaprovider.ContentTypeArtist, Size: 1}, want: "Artist · 1 album"},
		{name: "many albums", result: &mediaprovider.SearchResult{Type: mediaprovider.ContentTypeArtist, Size: 2}, want: "Artist · 2 albums"},
		{name: "one track", result: &mediaprovider.SearchResult{Type: mediaprovider.ContentTypePlaylist, Size: 1}, want: "Playlist · 1 track"},
		{name: "many tracks", result: &mediaprovider.SearchResult{Type: mediaprovider.ContentTypePlaylist, Size: 3}, want: "Playlist · 3 tracks"},
		{name: "empty genre", result: &mediaprovider.SearchResult{Type: mediaprovider.ContentTypeGenre, Size: 0}, want: "Genre"},
		{name: "genre albums", result: &mediaprovider.SearchResult{Type: mediaprovider.ContentTypeGenre, Size: 2}, want: "Genre · 2 albums"},
		{name: "other without type prefix", result: &mediaprovider.SearchResult{Type: mediaprovider.ContentTypeOther, ArtistName: "Interpreter"}, want: "Interpreter"},
		{name: "album artist", result: &mediaprovider.SearchResult{Type: mediaprovider.ContentTypeAlbum, ArtistName: "Interpreter"}, want: "Album · Interpreter"},
		{name: "track artist", result: &mediaprovider.SearchResult{Type: mediaprovider.ContentTypeTrack, ArtistName: "Interpreter"}, want: "Track · Interpreter"},
		{name: "radio", result: &mediaprovider.SearchResult{Type: mediaprovider.ContentTypeRadioStation}, want: "Radio station"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := m.searchResultSubtitle(test.result); got != test.want {
				t.Fatalf("searchResultSubtitle() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestSearchResultIconDecodingCacheAndRendering(t *testing.T) {
	m := newCoverTestModel()
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" viewBox="0 0 10 10"><rect width="10" height="10" fill="#ff0000"/></svg>`)
	result := &mediaprovider.SearchResult{Type: mediaprovider.ContentTypeOther, Icon: svg}
	placeholder := m.searchResultPlaceholder(result)
	if placeholder == nil {
		t.Fatal("custom SVG icon was not decoded")
	}
	first := m.searchResultIcon(svg)
	second := m.searchResultIcon(svg)
	if first == nil || first != second {
		t.Fatal("decoded icon was not cached")
	}

	tt := mygoUI.NewTester(func() {
		m.coverView(func() string { return "" }, placeholder, nil, nil).
			Style(s.Width(100), s.Height(100))
	}, 100, 100)
	if got := tt.Image().RGBAAt(50, 50); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("custom icon center = %#v, want red", got)
	}

	var encoded bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i+2] = 255
		img.Pix[i+3] = 255
	}
	if err := png.Encode(&encoded, img); err != nil {
		t.Fatal(err)
	}
	if icon := m.searchResultIcon(encoded.Bytes()); icon == nil {
		t.Fatal("PNG icon was not decoded")
	}
}
