package ui

import (
	"slices"
	"strings"
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func TestFilteredPlaylistsOwnerSearchAndSort(t *testing.T) {
	m := newPageStateTestModel()
	m.playlists.Set([]*mediaprovider.Playlist{
		{ID: "1", Name: "Zeta", Description: "Alpha description", Owner: "alice", TrackCount: 2},
		{ID: "2", Name: "Alpha", Description: "Zulu", Owner: "bob", TrackCount: 10},
		{ID: "3", Name: "Beta", Description: "Other", Owner: "alice", TrackCount: 1},
	})
	m.extras.pageQuery.Set("alice")
	got := m.filteredPlaylists()()
	if len(got) != 2 || got[0].ID != "1" || got[1].ID != "3" {
		t.Fatalf("owner search returned %+v", got)
	}

	m.extras.pageQuery.Set("")
	got = m.filteredPlaylists()()
	if got[0].ID != "1" || got[1].ID != "2" || got[2].ID != "3" {
		t.Fatal("default playlist order was not preserved")
	}
	m.extras.playlistSort.Set("Name (A-Z)")
	got = m.filteredPlaylists()()
	if got[0].ID != "2" || got[1].ID != "3" || got[2].ID != "1" {
		t.Fatalf("name sort returned %+v", got)
	}
	m.extras.playlistSort.Set("Owner (Z-A)")
	got = m.filteredPlaylists()()
	if got[0].ID != "2" || got[1].ID != "1" || got[2].ID != "3" {
		t.Fatalf("owner sort returned %+v", got)
	}
	m.extras.playlistSort.Set("Track count (descending)")
	got = m.filteredPlaylists()()
	if got[0].ID != "2" || got[1].ID != "1" || got[2].ID != "3" {
		t.Fatalf("track count sort returned %+v", got)
	}
	m.extras.playlistSort.Set("Description (A-Z)")
	got = m.filteredPlaylists()()
	if got[0].ID != "1" || got[1].ID != "3" || got[2].ID != "2" {
		t.Fatalf("description sort returned %+v", got)
	}

	m.route.Set(routePlaylists)
	m.rememberPageControls(routePlaylists)
	state := m.pageState(routePlaylists)
	if state.playlistSort != "Description (A-Z)" {
		t.Fatal("playlist sort was not saved in page state")
	}
	m.extras.playlistSort.Set("")
	m.applyPageState(state)
	if m.extras.playlistSort.Peek() != "Description (A-Z)" {
		t.Fatal("playlist sort was not restored")
	}
}

func TestPlaylistPickerOnlyOwnPlaylists(t *testing.T) {
	m := newPageStateTestModel()
	m.App.ServerManager = &backend.ServerManager{LoggedInUser: "alice"}
	m.playlists.Set([]*mediaprovider.Playlist{
		{ID: "own", Name: "Own playlist", Owner: "alice"},
		{ID: "other", Name: "Other playlist", Owner: "bob"},
		{ID: "case", Name: "Case playlist", Owner: "Alice"},
	})
	got := m.filteredPickerPlaylists()()
	if len(got) != 1 || got[0].ID != "own" {
		t.Fatalf("picker returned other users' playlists: %+v", got)
	}
	m.extras.playlistPickerQuery.Set("other")
	if got := m.filteredPickerPlaylists()(); len(got) != 0 {
		t.Fatal("picker query bypassed the owner filter")
	}
	m.App.ServerManager.LoggedInUser = ""
	if got := m.filteredPickerPlaylists()(); len(got) != 0 {
		t.Fatal("picker returned playlists without a logged-in user")
	}
}

func TestPlaylistOwnerGuards(t *testing.T) {
	m := newPageStateTestModel()
	m.App.ServerManager = &backend.ServerManager{LoggedInUser: "alice"}
	own := &mediaprovider.Playlist{ID: "own", Name: "Own", Owner: "alice"}
	other := &mediaprovider.Playlist{ID: "other", Name: "Other", Owner: "bob"}
	if !m.canEditPlaylist(own) || m.canEditPlaylist(other) {
		t.Fatal("owner check is incorrect")
	}

	m.editPlaylist(other)
	if m.extras.playlistEditOpen.Peek() || !strings.Contains(m.errorText.Peek(), "Not authorized") {
		t.Fatal("non-owner edit dialog was not rejected")
	}
	m.editPlaylist(own)
	if !m.extras.playlistEditOpen.Peek() || m.extras.playlistEditOwner.Peek() != "alice" {
		t.Fatal("owner edit dialog did not open with owner state")
	}

	m.extras.playlistEditID.Set("other")
	m.extras.playlistEditOwner.Set("bob")
	m.extras.playlistName.Set("Changed")
	m.savePlaylist()
	if !strings.Contains(m.errorText.Peek(), "Not authorized") {
		t.Fatal("non-owner save was not rejected")
	}
	m.confirmDeletePlaylist(other)
	if m.extras.playlistDeleteOpen.Peek() {
		t.Fatal("non-owner delete dialog opened")
	}
	m.extras.playlistEditID.Set("other")
	m.extras.playlistEditOwner.Set("bob")
	m.deletePlaylistConfirmed()
	if !strings.Contains(m.errorText.Peek(), "Not authorized") {
		t.Fatal("non-owner delete was not rejected")
	}
}

func TestPlaylistBylineMetadata(t *testing.T) {
	for _, test := range []struct {
		name      string
		public    bool
		count     int
		wantOwner string
		wantCount string
	}{
		{name: "public singular", public: true, count: 1, wantOwner: "Public playlist by alice", wantCount: "1 track, 0:00"},
		{name: "private plural", public: false, count: 2, wantOwner: "Private playlist by alice", wantCount: "2 tracks, 0:00"},
	} {
		t.Run(test.name, func(t *testing.T) {
			m := newPageStateTestModel()
			playlist := &mediaprovider.Playlist{Description: "Description", Owner: "alice", Public: test.public, TrackCount: test.count}
			tt := mygoUI.NewTester(func() { m.playlistByline(playlist) }, 600, 250)
			text := strings.Join(tt.Texts(), "|")
			for _, want := range []string{"Description", test.wantOwner, test.wantCount} {
				if !strings.Contains(text, want) {
					t.Errorf("playlist byline %q does not contain %q", text, want)
				}
			}
		})
	}
}

func TestFallbackPlaylistCover(t *testing.T) {
	m := newPageStateTestModel()
	m.route.Set("playlist:1")
	playlist := &mediaprovider.Playlist{ID: "playlist-id", CoverArtID: "primary"}
	m.extras.detailPlaylist.Set(playlist)
	m.detailCoverID.Set("primary")
	m.fallbackPlaylistCover("primary")
	if got := m.detailCoverID.Peek(); got != "playlist-id" {
		t.Fatalf("cover fallback = %q, want playlist-id", got)
	}
	m.fallbackPlaylistCover("playlist-id")
	if got := m.detailCoverID.Peek(); got != "playlist-id" {
		t.Fatal("fallback cover caused a retry loop")
	}

	m.detailCoverID.Set("primary")
	m.fallbackPlaylistCover("stale-request")
	if got := m.detailCoverID.Peek(); got != "primary" {
		t.Fatal("stale cover response changed the current cover")
	}
	m.route.Set(routeAlbums)
	m.fallbackPlaylistCover("primary")
	if got := m.detailCoverID.Peek(); got != "primary" {
		t.Fatal("cover response from another route changed the cover")
	}
}

func newPlaylistViewTestModel() *Model {
	m := newPageStateTestModel()
	m.selectedPlaylist = mygoUI.NewSignal("")
	m.covers = make(map[string]*coverImage)
	m.coverVersion = mygoUI.NewSignal(0)
	m.extras.settingsRoundedCorners = mygoUI.NewSignal(false)
	m.themes = newThemeManager(m.App)
	m.themes.rebuild()
	return m
}

func TestPlaylistGridHasHoverPlay(t *testing.T) {
	m := newPlaylistViewTestModel()
	m.route.Set(routePlaylists)
	m.playlists.Set([]*mediaprovider.Playlist{{ID: "playlist", Name: "Playlist", TrackCount: 1}})
	tt := mygoUI.NewTester(m.playlistGrid, 500, 400)
	if !tt.HasText("Playlist") || !tt.HasText("1 track") {
		t.Fatal("playlist grid did not render its card and singular track count")
	}
	if _, ok := tt.Find("Play"); !ok {
		t.Fatal("playlist grid cover has no hover play control")
	}
}

func TestPlaylistListShowsOwner(t *testing.T) {
	m := newPlaylistViewTestModel()
	m.route.Set(routePlaylists)
	m.playlists.Set([]*mediaprovider.Playlist{{ID: "playlist", Name: "Playlist", Description: "Description", Owner: "alice", TrackCount: 2}})
	tt := mygoUI.NewTester(m.playlistList, 1100, 350)
	for _, label := range []string{"Name", "Description", "Owner", "Track count", "alice", "2 tracks"} {
		if !tt.HasText(label) {
			t.Errorf("playlist list is missing %q", label)
		}
	}
	if _, ok := tt.Find("Sort"); ok {
		t.Fatal("playlist list header retained its old sort icon")
	}
}

func TestPlaylistSortOptionsIncludeAllFyneColumns(t *testing.T) {
	for _, want := range []string{"Name (A-Z)", "Description (A-Z)", "Owner (A-Z)", "Track count (ascending)"} {
		if !slices.Contains(playlistSortOptions, want) {
			t.Errorf("playlist sort options do not contain %q", want)
		}
	}
}
