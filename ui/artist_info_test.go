package ui

import (
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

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
