package ui

import (
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
)

func TestCollectionHeaderSearchTitleFollowsQuery(t *testing.T) {
	m := newPageStateTestModel()
	m.route.Set(routeSearch)
	m.query.Set("first")
	tt := mygoUI.NewTester(func() { m.collectionHeader(routeSearch) }, 600, 160)
	defer tt.Close()
	if !tt.HasText("Search: first") {
		t.Fatal("initial search title is missing")
	}

	m.query.Set("second")
	tt.Frame()
	if !tt.HasText("Search: second") {
		t.Fatal("search title did not follow the query")
	}
	if tt.HasText("Search: first") {
		t.Fatal("stale search title remained visible")
	}
}
