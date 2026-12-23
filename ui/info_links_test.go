package ui

import (
	"fmt"
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func newInfoLinksTestModel() *Model {
	m := newPageStateTestModel()
	m.themes = newThemeManager(m.App)
	m.themes.rebuild()
	m.covers = make(map[string]*coverImage)
	m.coverVersion = mygoUI.NewSignal(0)
	return m
}

func TestTrackInfoLinksNavigateAndCloseDialog(t *testing.T) {
	m := newInfoLinksTestModel()
	track := fullTracklistTestTrack()
	track.Album = "Unique Album Link"
	track.ArtistNames = []string{"Unique Artist Link"}
	track.AlbumArtistNames = []string{"Unique Album Artist Link"}
	track.ComposerNames = []string{"Unique Composer Link"}
	track.Genres = []string{"Unique Genre Link"}
	var navigated string
	m.navigateFunc = func(route string) { navigated = route }
	m.showTrackInfo(track)
	tt := mygoUI.NewTester(m.infoDialog, 1000, 800)

	for _, label := range []string{"Unique Album Link", "Unique Artist Link", "Unique Album Artist Link", "Unique Composer Link", "Unique Genre Link"} {
		if _, ok := tt.AccessByRole(mygoUI.RoleLink, label); !ok {
			t.Errorf("track info link %q is missing", label)
		}
	}
	if err := tt.Click("Unique Album Link"); err != nil {
		t.Fatalf("click album info link: %v", err)
	}
	if navigated != "album:album" {
		t.Fatalf("navigation route = %q, want album:album", navigated)
	}
	if m.extras.infoOpen.Peek() {
		t.Fatal("info dialog stayed open after navigation")
	}
}

func TestAlbumInfoURLsOpenIndependently(t *testing.T) {
	m := newInfoLinksTestModel()
	info := &mediaprovider.AlbumInfo{LastFmUrl: "https://last.fm/example", MusicBrainzID: "mbid"}
	m.setAlbumInfoLinks(info)
	m.extras.infoOpen.Set(true)
	m.extras.infoKind.Set("album")
	var opened []string
	m.openExternalFunc = func(url string) { opened = append(opened, url) }
	tt := mygoUI.NewTester(m.infoDialog, 800, 600)

	if err := tt.Click("Last.fm"); err != nil {
		t.Fatalf("open Last.fm: %v", err)
	}
	if err := tt.Click("MusicBrainz"); err != nil {
		t.Fatalf("open MusicBrainz: %v", err)
	}
	want := []string{"https://last.fm/example", "https://musicbrainz.org/release/mbid"}
	if len(opened) != 2 || opened[0] != want[0] || opened[1] != want[1] {
		t.Fatalf("opened URLs = %v, want %v", opened, want)
	}
	if m.extras.infoURL.Peek() != want[0] {
		t.Fatal("fallback infoURL does not contain the first link")
	}
}

func TestSimilarArtistsAreNotLimitedToFour(t *testing.T) {
	m := newInfoLinksTestModel()
	similar := make([]*mediaprovider.Artist, 6)
	for i := range similar {
		similar[i] = &mediaprovider.Artist{ID: fmt.Sprintf("id-%d", i), Name: fmt.Sprintf("Artist %d", i)}
	}
	m.extras.detailArtistInfo.Set(&mediaprovider.ArtistInfo{SimilarArtists: similar})
	tt := mygoUI.NewTester(func() { m.artistByline(&mediaprovider.Artist{Name: "Main Artist"}) }, 900, 300)
	for _, artist := range similar {
		if _, ok := tt.AccessByRole(mygoUI.RoleLink, artist.Name); !ok {
			t.Errorf("similar artist link %q is missing", artist.Name)
		}
	}
}
