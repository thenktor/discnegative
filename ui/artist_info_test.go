package ui

import (
	"strings"
	"testing"
	"unicode/utf8"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func TestSimilarArtistDisplayNameLimit(t *testing.T) {
	exact := strings.Repeat("A", 24)
	if got := similarArtistDisplayName(exact); got != exact {
		t.Fatalf("24-rune name was shortened: %q", got)
	}
	long := strings.Repeat("A", 25)
	want := strings.Repeat("A", 23) + "…"
	if got := similarArtistDisplayName(long); got != want {
		t.Fatalf("25-rune name = %q, want %q", got, want)
	} else if utf8.RuneCountInString(got) != 24 {
		t.Fatalf("truncated name has %d runes, want 24", utf8.RuneCountInString(got))
	}
	unicodeName := strings.Repeat("Ä", 25)
	if got, want := similarArtistDisplayName(unicodeName), strings.Repeat("Ä", 23)+"…"; got != want {
		t.Fatalf("Unicode name = %q, want %q", got, want)
	}
	if got := similarArtistDisplayName("Short"); got != "Short" {
		t.Fatalf("short name changed to %q", got)
	}
}

func TestSimilarArtistNamesTruncateOnlyAbove24Runes(t *testing.T) {
	m := newInfoLinksTestModel()
	exact := strings.Repeat("B", 24)
	long := strings.Repeat("L", 25)
	m.extras.detailArtistInfo.Set(&mediaprovider.ArtistInfo{SimilarArtists: []*mediaprovider.Artist{
		{ID: "exact", Name: exact},
		{ID: "long", Name: long},
	}})
	tt := mygoUI.NewTester(func() { m.artistByline(&mediaprovider.Artist{}) }, 1000, 300)
	if !tt.HasText(exact) {
		t.Fatal("24-rune artist name is not shown in full")
	}
	if tt.HasText(long) {
		t.Fatal("25-rune artist name was not shortened")
	}
	truncated := strings.Repeat("L", 23) + "…"
	if !tt.HasText(truncated) {
		t.Fatal("truncated artist name is missing")
	}
	if row, ok := tt.Find("artist-similar"); !ok || row.H != 20 {
		t.Fatalf("similar-artists row height changed: %+v", row)
	}
}

func TestArtistBiographyReservesScrollbarSpace(t *testing.T) {
	m := newInfoLinksTestModel()
	m.extras.detailArtistInfo.Set(&mediaprovider.ArtistInfo{Biography: strings.Repeat("Long biography text ", 200)})
	tt := mygoUI.NewTester(func() { m.artistByline(&mediaprovider.Artist{}) }, 600, 300)
	scroll, ok := tt.Find("artist-biography")
	if !ok {
		t.Fatal("biography scroll view is missing")
	}
	text, ok := tt.Find("artist-biography-text")
	if !ok {
		t.Fatal("biography text is missing")
	}
	remaining := scroll.X + scroll.W - (text.X + text.W)
	if remaining < artistBiographyScrollbarReserve {
		t.Fatalf("biography text reaches into the scrollbar: only %v DIP remain, want %v", remaining, artistBiographyScrollbarReserve)
	}
}

func TestArtistBylinePlaceholderKeepsLayout(t *testing.T) {
	m := newNowPlayingLayoutModel(t)
	m.extras.detailArtistInfo = mygoUI.NewSignal[*mediaprovider.ArtistInfo](nil)
	tt := mygoUI.NewTester(func() {
		mygoUI.Column().Children(func() {
			mygoUI.Dynamic(func() { m.artistByline(&mediaprovider.Artist{}) })
			mygoUI.Text("Actions").Label("actions")
		})
	}, 600, 300)

	bylineBefore, _ := tt.Find("artist-byline")
	actionsBefore, _ := tt.Find("actions")
	if bylineBefore.H != 126 {
		t.Fatalf("empty artist byline height = %v, want 126", bylineBefore.H)
	}
	if !tt.HasText("Artist biography not available.") {
		t.Fatal("biography placeholder is missing")
	}
	if !tt.HasText("None") {
		t.Fatal("similar-artists placeholder is missing")
	}

	m.extras.detailArtistInfo.Set(&mediaprovider.ArtistInfo{Biography: "<p>Biography</p>"})
	tt.Frame()
	bylineAfterBio, _ := tt.Find("artist-byline")
	actionsAfterBio, _ := tt.Find("actions")
	if bylineAfterBio.H != bylineBefore.H || actionsAfterBio.Y != actionsBefore.Y {
		t.Fatalf("layout shifted when biography arrived: byline %+v/%+v actions %+v/%+v", bylineBefore, bylineAfterBio, actionsBefore, actionsAfterBio)
	}
	if !tt.HasText("Biography") {
		t.Fatal("loaded biography is not shown")
	}
	if tt.HasText("Artist biography not available.") {
		t.Fatal("biography placeholder remained after biography arrived")
	}

	m.extras.detailArtistInfo.Set(&mediaprovider.ArtistInfo{
		Biography:      "<p>Biography</p>",
		SimilarArtists: []*mediaprovider.Artist{{ID: "similar", Name: "Similar Person"}},
	})
	tt.Frame()
	bylineAfterSimilar, _ := tt.Find("artist-byline")
	actionsAfterSimilar, _ := tt.Find("actions")
	if bylineAfterSimilar.H != bylineBefore.H || actionsAfterSimilar.Y != actionsBefore.Y {
		t.Fatalf("layout shifted when similar artists arrived: byline %+v/%+v actions %+v/%+v", bylineBefore, bylineAfterSimilar, actionsBefore, actionsAfterSimilar)
	}
	if !tt.HasText("Similar Person") {
		t.Fatal("similar artist link is not shown")
	}
}
