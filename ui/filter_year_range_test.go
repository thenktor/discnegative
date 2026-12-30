package ui

import (
	"encoding/json"
	"strings"
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/res"
)

func newYearRangeDialogTester(language string) (*Model, *mygoUI.Tester) {
	m := newTrackListTestModel(routeAlbums)
	m.tr = newTranslator(language)
	m.extras.filterOpen = mygoUI.NewSignal(true)
	m.extras.filterLoading = mygoUI.NewSignal(false)
	m.extras.genresLoading = mygoUI.NewSignal(false)
	tt := mygoUI.NewTester(func() {
		m.ctx = mygoUI.Current()
		m.filterDialog()
	}, 500, 650)
	return m, tt
}

func TestAlbumYearRangeUsesSingleRow(t *testing.T) {
	_, tt := newYearRangeDialogTester("en")
	defer tt.Close()
	row, ok := tt.Find("album-year-range")
	if !ok {
		t.Fatal("album year range row is missing")
	}
	from, fromOK := tt.AccessByRole(mygoUI.RoleTextField, "from")
	to, toOK := tt.AccessByRole(mygoUI.RoleTextField, "to")
	if !fromOK || !toOK {
		t.Fatalf("year inputs are missing: from=%v to=%v", fromOK, toOK)
	}
	if from.Placeholder != "from ..." || to.Placeholder != "to ..." {
		t.Fatalf("placeholders = %q/%q, want from .../to ...", from.Placeholder, to.Placeholder)
	}
	label, labelOK := tt.Find("album-year-label")
	if !labelOK || !tt.HasText("Year") {
		t.Fatal("year label is missing")
	}
	if label.X+label.W > from.Bounds.X {
		t.Fatalf("year label is not before the inputs: label=%+v from=%+v", label, from.Bounds)
	}
	if from.Bounds.Y != to.Bounds.Y {
		t.Fatalf("year inputs are on different rows: from=%+v to=%+v", from.Bounds, to.Bounds)
	}
	if gap := to.Bounds.X - (from.Bounds.X + from.Bounds.W); gap < 7.99 || gap > 8.01 {
		t.Fatalf("gap between year inputs = %v, want 8 DIP", gap)
	}
	if row.H != from.Bounds.H || row.H != to.Bounds.H {
		t.Fatalf("year range row height = %v, inputs = %v/%v", row.H, from.Bounds.H, to.Bounds.H)
	}
	if _, ok := tt.AccessByRole(mygoUI.RoleTextField, "Min year"); ok {
		t.Fatal("old Min year label is still present")
	}
	if _, ok := tt.AccessByRole(mygoUI.RoleTextField, "Max year"); ok {
		t.Fatal("old Max year label is still present")
	}
	if tt.HasText("Year (ascending)") || tt.HasText("Year (descending)") {
		t.Fatal("old ascending/descending year labels are still visible")
	}
}

func TestAlbumYearRangeGermanLabels(t *testing.T) {
	_, tt := newYearRangeDialogTester("de")
	defer tt.Close()
	from, fromOK := tt.AccessByRole(mygoUI.RoleTextField, "von")
	to, toOK := tt.AccessByRole(mygoUI.RoleTextField, "bis")
	if !fromOK || !toOK {
		t.Fatalf("German year inputs are missing: from=%v to=%v", fromOK, toOK)
	}
	if from.Placeholder != "von ..." || to.Placeholder != "bis ..." {
		t.Fatalf("German placeholders = %q/%q, want von .../bis ...", from.Placeholder, to.Placeholder)
	}
	if _, ok := tt.Find("album-year-label"); !ok || !tt.HasText("Jahr") {
		t.Fatal("German year label is missing")
	}
}

func TestYearRangeTranslationsExistInEveryCatalog(t *testing.T) {
	entries, err := res.Translations.ReadDir("translations")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		data, err := res.Translations.ReadFile("translations/" + entry.Name())
		if err != nil {
			t.Errorf("read %s: %v", entry.Name(), err)
			continue
		}
		var messages map[string]json.RawMessage
		if err := json.Unmarshal(data, &messages); err != nil {
			t.Errorf("parse %s: %v", entry.Name(), err)
			continue
		}
		for _, key := range []string{"from", "to", "Year label", "Year must have four digits"} {
			raw, ok := messages[key]
			if !ok {
				t.Errorf("%s has no %q translation", entry.Name(), key)
				continue
			}
			var value string
			if err := json.Unmarshal(raw, &value); err != nil || strings.TrimSpace(value) == "" {
				t.Errorf("%s %q translation is empty or invalid: %s", entry.Name(), key, raw)
			}
		}
	}
}
