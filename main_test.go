package main

import "testing"

type fakeDockVisibility struct {
	showCalls int
	hideCalls int
}

func (f *fakeDockVisibility) Show() { f.showCalls++ }
func (f *fakeDockVisibility) Hide() { f.hideCalls++ }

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
