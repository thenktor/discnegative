package main

import "testing"

type fakeDockVisibility struct {
	showCalls int
	hideCalls int
}

func (f *fakeDockVisibility) Show() { f.showCalls++ }
func (f *fakeDockVisibility) Hide() { f.hideCalls++ }

func TestRelativeVolume(t *testing.T) {
	for _, test := range []struct {
		volume int
		factor float64
		want   int
	}{
		{volume: 50, factor: 0.1, want: 55},
		{volume: 50, factor: -0.1, want: 45},
		{volume: 5, factor: 0.1, want: 5},
		{volume: 100, factor: 0.1, want: 100},
		{volume: 0, factor: -0.1, want: 0},
	} {
		if got := relativeVolume(test.volume, test.factor); got != test.want {
			t.Errorf("relativeVolume(%d, %v) = %d, want %d", test.volume, test.factor, got, test.want)
		}
	}
}

func TestUpdateDockVisibility(t *testing.T) {
	tests := []struct {
		name          string
		goos          string
		closeToTray   bool
		windowVisible bool
		wantShow      int
		wantHide      int
	}{
		{name: "show on macOS", goos: "darwin", windowVisible: true, wantShow: 1},
		{name: "hide with close to tray", goos: "darwin", closeToTray: true, windowVisible: false, wantHide: 1},
		{name: "hide without close to tray", goos: "darwin", closeToTray: false, windowVisible: false},
		{name: "show on other platform", goos: "linux", closeToTray: true, windowVisible: true},
		{name: "hide on other platform", goos: "linux", closeToTray: true, windowVisible: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dock := &fakeDockVisibility{}
			updateDockVisibility(dock, test.goos, test.closeToTray, test.windowVisible)
			if dock.showCalls != test.wantShow || dock.hideCalls != test.wantHide {
				t.Fatalf("Show=%d Hide=%d, want Show=%d Hide=%d", dock.showCalls, dock.hideCalls, test.wantShow, test.wantHide)
			}
		})
	}
}
