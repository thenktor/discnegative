package ui

import (
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func TestShouldGroupAlbums(t *testing.T) {
	plain := &mediaprovider.Album{ReleaseTypes: mediaprovider.ReleaseTypeAlbum}
	ep := &mediaprovider.Album{ReleaseTypes: mediaprovider.ReleaseTypeEP}
	live := &mediaprovider.Album{ReleaseTypes: mediaprovider.ReleaseTypeLive}
	if shouldGroupAlbums(nil) || shouldGroupAlbums([]*mediaprovider.Album{plain}) || shouldGroupAlbums([]*mediaprovider.Album{live}) {
		t.Fatal("plain/live-only discography should use a flat grid")
	}
	if !shouldGroupAlbums([]*mediaprovider.Album{plain, ep}) {
		t.Fatal("EP discography should be grouped")
	}
	many := make([]*mediaprovider.Album, 51)
	many[0] = ep
	for i := 1; i < len(many); i++ {
		many[i] = plain
	}
	if shouldGroupAlbums(many) {
		t.Fatal("more than 50 albums should use a flat grid")
	}
	if !shouldGroupAlbums(many[:50]) {
		t.Fatal("50 albums with an EP should be grouped")
	}
}

func TestComputeAlbumGroupsPriorityAndCanonicalTitles(t *testing.T) {
	m := newPageStateTestModel()
	m.tr = newTranslator("de")
	m.albums.Set([]*mediaprovider.Album{
		{ID: "both", ReleaseTypes: mediaprovider.ReleaseTypeEP | mediaprovider.ReleaseTypeCompilation},
		{ID: "compilation", ReleaseTypes: mediaprovider.ReleaseTypeCompilation},
		{ID: "single", ReleaseTypes: mediaprovider.ReleaseTypeSingle},
		{ID: "live", ReleaseTypes: mediaprovider.ReleaseTypeLive},
		{ID: "remix", ReleaseTypes: mediaprovider.ReleaseTypeRemix},
	})
	groups := m.computeAlbumGroups()
	got := make(map[string][]string)
	for _, group := range groups {
		for _, album := range group.albums {
			got[group.title] = append(got[group.title], album.ID)
		}
	}
	if len(got["EPs"]) != 1 || got["EPs"][0] != "both" {
		t.Fatalf("EP priority is incorrect: %+v", got)
	}
	if len(got["Compilations"]) != 1 || got["Compilations"][0] != "compilation" {
		t.Fatalf("compilation group is incorrect: %+v", got)
	}
	if len(got["Singles"]) != 1 || got["Singles"][0] != "single" {
		t.Fatalf("single group is incorrect: %+v", got)
	}
	if len(got["Albums"]) != 2 || got["Albums"][0] != "live" || got["Albums"][1] != "remix" {
		t.Fatalf("live/remix should remain in Albums: %+v", got)
	}
	for _, title := range []string{"Live", "Remixes", "Other releases"} {
		if len(got[title]) != 0 {
			t.Errorf("unexpected extra group %q", title)
		}
	}
}

func TestToggleAlbumGroupPersistsPageState(t *testing.T) {
	m := newPageStateTestModel()
	m.route.Set("artist:1")
	m.toggleAlbumGroup("EPs")
	if !m.extras.collapsedAlbumGroups.Has("EPs") {
		t.Fatal("group did not collapse")
	}
	state := m.pageState("artist:1")
	if !state.collapsedAlbumGroups["EPs"] {
		t.Fatal("collapsed group was not saved in page state")
	}
	m.extras.collapsedAlbumGroups.Clear()
	m.applyPageState(state)
	if !m.extras.collapsedAlbumGroups.Has("EPs") {
		t.Fatal("collapsed group was not restored")
	}
	m.toggleAlbumGroup("EPs")
	if m.extras.collapsedAlbumGroups.Has("EPs") {
		t.Fatal("group did not expand")
	}
}

func artistGroupHeight(t *testing.T, width float32) float32 {
	t.Helper()
	m := newPlaylistViewTestModel()
	m.route.Set("artist:1")
	m.selectedAlbum = mygoUI.NewSignal("")
	albums := make([]*mediaprovider.Album, 5)
	year := 2024
	for i := range albums {
		albums[i] = &mediaprovider.Album{ID: string(rune('a' + i)), Name: "Album", Date: mediaprovider.ItemDate{Year: &year}}
	}
	group := albumGroup{title: "EPs", albums: albums}
	tt := mygoUI.NewTester(func() { m.artistAlbumGroup(group, true) }, width, 900)
	for range 3 {
		tt.Frame()
	}
	info, ok := tt.AccessByRole(mygoUI.RoleList, "Albums")
	if !ok {
		t.Fatal("album group grid is missing")
	}
	return info.Bounds.H
}

func TestArtistsPageUsesGrid(t *testing.T) {
	m := newPlaylistViewTestModel()
	m.route.Set(routeArtists)
	m.selectedArtist = mygoUI.NewSignal("")
	m.extras.settingsDisableFavorites = mygoUI.NewSignal(false)
	m.extras.settingsDisableRatings = mygoUI.NewSignal(false)
	m.artists.Set([]*mediaprovider.Artist{{ID: "artist", Name: "Artist", AlbumCount: 1}})
	tt := mygoUI.NewTester(m.artistsPage, 500, 400)
	if !tt.HasText("Artist") || !tt.HasText("1 album") {
		t.Fatal("artists page did not render the grid card")
	}
	if _, ok := tt.Find("Play"); !ok {
		t.Fatal("artists page grid has no play control")
	}
}

func TestArtistGroupHeightFollowsWidth(t *testing.T) {
	narrow := artistGroupHeight(t, 450)
	wide := artistGroupHeight(t, 900)
	if narrow <= wide {
		t.Fatalf("narrow grid height %v should exceed wide grid height %v", narrow, wide)
	}
	if diff := narrow - 812; diff < -2 || diff > 2 {
		t.Fatalf("narrow grid height = %v, want about 812", narrow)
	}
	if diff := wide - 544; diff < -2 || diff > 2 {
		t.Fatalf("wide grid height = %v, want about 544", wide)
	}
}
