package ui

import (
	"runtime"
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

func TestValidFilterYear(t *testing.T) {
	for _, test := range []struct {
		value string
		want  bool
	}{
		{value: "", want: true},
		{value: "2024", want: true},
		{value: "0000", want: true},
		{value: "123", want: false},
		{value: "12345", want: false},
		{value: "20x4", want: false},
		{value: "2024-05-17", want: false},
		{value: "２０２４", want: false},
		{value: " 2024", want: false},
	} {
		if got := validFilterYear(test.value); got != test.want {
			t.Errorf("validFilterYear(%q) = %v, want %v", test.value, got, test.want)
		}
	}
}

func TestFilterYearInputAllowsOnlyFourDigits(t *testing.T) {
	m, tt := newYearRangeDialogTester("en")
	defer tt.Close()
	tt.Focus("from")
	tt.Type("12a3-456")
	tt.Frame()
	if got := m.extras.filterMinYear.Peek(); got != "1234" {
		t.Fatalf("typed year = %q, want 1234", got)
	}
	tt.Focus("to")
	tt.Type("abcd")
	tt.Frame()
	if got := m.extras.filterMaxYear.Peek(); got != "" {
		t.Fatalf("letters remained in year input: %q", got)
	}

	mods := mygoUI.Ctrl
	if runtime.GOOS == "darwin" {
		mods = mygoUI.Cmd
	}
	tt.Focus("from")
	tt.SetClipboard("20x24")
	tt.Key(mods, mygoUI.KeyA)
	tt.Key(mods, mygoUI.KeyV)
	tt.Frame()
	if got := m.extras.filterMinYear.Peek(); got != "1234" {
		t.Fatalf("invalid paste changed year to %q", got)
	}
	tt.SetClipboard("20205")
	tt.Key(mods, mygoUI.KeyA)
	tt.Key(mods, mygoUI.KeyV)
	tt.Frame()
	if got := m.extras.filterMinYear.Peek(); got != "2020" {
		t.Fatalf("valid paste was not limited to four digits: %q", got)
	}
}

func TestFilterYearApplyValidation(t *testing.T) {
	m, tt := newYearRangeDialogTester("en")
	defer tt.Close()
	provider := &routeMockProvider{albums: []*mediaprovider.Album{{ID: "album", Name: "Filtered Album"}}}
	m.App.ServerManager = &backend.ServerManager{Server: provider}

	m.extras.filterMinYear.Set("123")
	tt.Frame()
	if !tt.HasText("Year must have four digits") {
		t.Fatal("validation error is missing for a three-digit year")
	}
	apply, ok := tt.AccessNamed("Apply")
	if !ok || !apply.Disabled {
		t.Fatal("Apply is not disabled for an invalid year")
	}
	if got := provider.iterateCalls.Load(); got != 0 {
		t.Fatalf("invalid filter triggered %d requests", got)
	}

	m.extras.filterMinYear.Set("2000")
	m.extras.filterMaxYear.Set("2020")
	tt.Frame()
	if tt.HasText("Year must have four digits") {
		t.Fatal("validation error remained for valid years")
	}
	apply, _ = tt.AccessNamed("Apply")
	if apply.Disabled {
		t.Fatal("Apply is disabled for valid years")
	}
	if err := tt.Click("Apply"); err != nil {
		t.Fatal(err)
	}
	waitForRouteCount(t, tt, m, 1, func() int { return len(m.albums.Peek()) })
	options, ok := provider.lastFilter.Load().(mediaprovider.AlbumFilterOptions)
	if !ok || options.MinYear != 2000 || options.MaxYear != 2020 {
		t.Fatalf("applied filter options = %+v, want 2000/2020", options)
	}

	m.extras.filterOpen.Set(true)
	m.extras.filterMinYear.Set("20x0")
	tt.Frame()
	if !tt.HasText("Year must have four digits") {
		t.Fatal("programmatically set invalid year was not rejected")
	}
	apply, _ = tt.AccessNamed("Apply")
	if !apply.Disabled {
		t.Fatal("Apply accepted a programmatically set invalid year")
	}
	if got := provider.iterateCalls.Load(); got != 1 {
		t.Fatalf("invalid programmatic value triggered another request: %d", got)
	}
}
