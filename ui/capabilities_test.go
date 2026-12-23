package ui

import (
	"net/url"
	"slices"
	"strings"
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

type ratingProvider struct{ mediaprovider.MediaProvider }

func (ratingProvider) SetRating(mediaprovider.RatingFavoriteParameters, int) error { return nil }

type sharingProvider struct {
	mediaprovider.MediaProvider
	artists bool
}

func (p *sharingProvider) CreateShareURL(id string) (*url.URL, error) {
	return url.Parse("https://share.example/" + id)
}

func (p *sharingProvider) CanShareArtists() bool { return p.artists }

type queueProvider struct{ mediaprovider.MediaProvider }

func (queueProvider) SavePlayQueue([]string, int, int) error { return nil }
func (queueProvider) GetPlayQueue() (*mediaprovider.SavedPlayQueue, error) {
	return &mediaprovider.SavedPlayQueue{}, nil
}

func TestCapabilityHelpers(t *testing.T) {
	m := newPageStateTestModel()
	if m.canRate() || m.canShare() || m.canSaveQueueToServer() {
		t.Fatal("capabilities were reported without a provider")
	}
	m.App.ServerManager.Server = ratingProvider{}
	if !m.canRate() {
		t.Fatal("rating provider was not detected")
	}
	sharing := &sharingProvider{artists: false}
	m.App.ServerManager.Server = sharing
	if !m.canShare() || m.canShareArtists() || m.canShareKind("artist") {
		t.Fatal("artist sharing capability is incorrect")
	}
	if !m.canShareKind("album") || m.canShareKind("radio") {
		t.Fatal("album/radio sharing capability is incorrect")
	}
	sharing.artists = true
	if !m.canShareArtists() || !m.canShareKind("artist") {
		t.Fatal("artist sharing was not enabled")
	}
	m.App.ServerManager.Server = queueProvider{}
	if !m.canSaveQueueToServer() {
		t.Fatal("queue provider was not detected")
	}
}

func TestRatingCapabilityControls(t *testing.T) {
	m := newTrackListTestModel(routeTracks)
	m.extras.columns.Set([]string{"Rating"})
	m.App.ServerManager.Server = &routeMockProvider{}
	if m.trackColumnVisible("Rating") {
		t.Fatal("rating column is visible without SupportsRating")
	}
	m.App.ServerManager.Server = ratingProvider{}
	if !m.trackColumnVisible("Rating") {
		t.Fatal("rating column is hidden with SupportsRating")
	}
	m.extras.settingsDisableRatings.Set(true)
	if m.trackColumnVisible("Rating") {
		t.Fatal("rating column ignores DisableRatings")
	}
}

func TestMultiSelectInfoAndShareAreDisabled(t *testing.T) {
	m := newTrackListTestModel(routeTracks)
	m.App.ServerManager.Server = &sharingProvider{artists: true}
	first := fullTracklistTestTrack()
	first.ID = "one"
	second := fullTracklistTestTrack()
	second.ID = "two"
	m.tracks.Set([]*mediaprovider.Track{first, second})
	m.extras.trackSelection.Replace("one", "two")
	tt := mygoUI.NewTester(func() {
		mygoUI.Button("Actions").Menu(func(menu *mygoUI.Menu) { m.trackMenu(menu, first) })
	}, 400, 300)
	if err := tt.Click("Actions"); err != nil {
		t.Fatal(err)
	}
	for _, item := range tt.SystemMenu().Items {
		if (item.Label == "Show info…" || item.Label == "Share…") && item.Enabled {
			t.Errorf("%s is enabled for multiple selected tracks", item.Label)
		}
	}
}

func TestPlayerNowPlayingCardUsesMenuAndLargerCover(t *testing.T) {
	m := newTrackListTestModel(routeNowPlaying)
	m.nowPlaying.Set(fullTracklistTestTrack())
	tt := mygoUI.NewTester(m.playerNowPlayingCard, 700, 300)
	cover, ok := tt.Find("player-cover")
	if !ok {
		t.Fatal("player cover is missing")
	}
	if cover.W != 85 || cover.H != 85 {
		t.Fatalf("player cover size = %vx%v, want 85x85", cover.W, cover.H)
	}
	for _, label := range []string{"Favorite", "Set rating 1", "Set rating 5"} {
		if _, ok := tt.Find(label); ok {
			t.Errorf("direct player control %q is still visible", label)
		}
	}

	if err := tt.Click("Actions"); err != nil {
		t.Fatalf("open player actions menu: %v", err)
	}
	for _, label := range []string{"Set favorite", "Unset favorite", "Set rating"} {
		if !slices.Contains(tt.Menu(), label) {
			t.Errorf("player menu item %q is missing from %v", label, tt.Menu())
		}
	}
}

func TestPlayerAlbumYearIsOutsideAlbumLink(t *testing.T) {
	m := newTrackListTestModel(routeNowPlaying)
	track := fullTracklistTestTrack()
	track.Album = "Album"
	track.AlbumID = "album"
	track.Year = 2024
	m.nowPlaying.Set(track)
	m.extras.settingsShowYears.Set(true)
	tt := mygoUI.NewTester(m.playerNowPlayingCard, 700, 300)

	albumLink, ok := tt.AccessByRole(mygoUI.RoleLink, "Album")
	if !ok {
		t.Fatal("album title link is missing")
	}
	if _, ok := tt.AccessByRole(mygoUI.RoleLink, "Album (2024)"); ok {
		t.Fatal("year is still included in the album link")
	}
	year, ok := tt.Find("player-album-year")
	if !ok {
		t.Fatal("album year is missing as separate text")
	}
	if _, ok := tt.AccessByRole(mygoUI.RoleLink, "(2024)"); ok {
		t.Fatal("album year is rendered as a link")
	}
	if !tt.HasText(" (2024)") {
		t.Fatal("album year does not retain its original leading space")
	}
	difference := year.X - (albumLink.Bounds.X + albumLink.Bounds.W)
	if difference < -1 || difference > 1 {
		t.Fatalf("album year is not directly adjacent to the album link: link %+v year %+v", albumLink, year)
	}

	m.extras.settingsShowYears.Set(false)
	tt.Frame()
	if tt.HasText("(2024)") {
		t.Fatal("album year remains visible when ShowYears is disabled")
	}
}

func TestPlayerAlbumYearStaysAdjacentToLongTitle(t *testing.T) {
	m := newTrackListTestModel(routeNowPlaying)
	track := fullTracklistTestTrack()
	track.Album = strings.Repeat("Long album title ", 12)
	track.AlbumID = "album"
	track.Year = 2024
	m.nowPlaying.Set(track)
	m.extras.settingsShowYears.Set(true)
	tt := mygoUI.NewTester(m.playerNowPlayingCard, 700, 300)

	albumLink, ok := tt.AccessByRole(mygoUI.RoleLink, track.Album)
	if !ok {
		t.Fatal("long album title link is missing")
	}
	year, ok := tt.Find("player-album-year")
	if !ok || year.W <= 0 {
		t.Fatalf("album year is not visible beside long title: %+v, %v", year, ok)
	}
	difference := year.X - (albumLink.Bounds.X + albumLink.Bounds.W)
	if difference < -1 || difference > 1 {
		t.Fatalf("album year detached from long title: link %+v year %+v gap %v", albumLink.Bounds, year, difference)
	}
	if albumLink.Bounds.H > 25 || year.H > 25 {
		t.Fatalf("album title and year wrap instead of sharing one ellipsized line: link %+v year %+v", albumLink.Bounds, year)
	}
}

func TestRadioListShowsCurrentAndHomepage(t *testing.T) {
	m := newTrackListTestModel(routeRadios)
	station := &mediaprovider.RadioStation{ID: "station", StationName: "Station", HomePageURL: "https://radio.example", Artists: []string{"Artist"}}
	m.radios.Set([]*mediaprovider.RadioStation{station})
	m.nowPlaying.Set(station)
	tt := mygoUI.NewTester(m.radioList, 900, 350)
	if _, ok := tt.Find("Play"); !ok {
		t.Fatal("current radio station has no play icon")
	}
	if _, ok := tt.AccessByRole(mygoUI.RoleLink, station.HomePageURL); !ok {
		t.Fatal("radio homepage link is missing")
	}

	nowPlaying := mygoUI.NewTester(func() {
		mygoUI.Row().Children(func() { m.mediaArtistLinks(station) })
	}, 500, 100)
	if _, ok := nowPlaying.AccessByRole(mygoUI.RoleLink, station.HomePageURL); !ok {
		t.Fatal("now playing radio homepage link is missing")
	}
}

func TestSaveQueueCapability(t *testing.T) {
	m := newPageStateTestModel()
	if m.canSaveQueueToServer() {
		t.Fatal("queue saving is available without CanSavePlayQueue")
	}
	m.App.ServerManager = &backend.ServerManager{Server: queueProvider{}}
	if !m.canSaveQueueToServer() {
		t.Fatal("queue saving is unavailable with CanSavePlayQueue")
	}
}
