package ui

import (
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
)

func newUpdateTestModel() *Model {
	m := newPageStateTestModel()
	m.extras.updateVersion = mygoUI.NewSignal("")
	m.extras.updateOpen = mygoUI.NewSignal(false)
	return m
}

func TestShowUpdateAllowsManualCheckAfterSkip(t *testing.T) {
	m := newUpdateTestModel()
	m.App.Config.Application.LastCheckedVersion = "v2"
	m.showUpdate("v2")
	if !m.extras.updateOpen.Peek() || m.extras.updateVersion.Peek() != "v2" {
		t.Fatal("manual check suppressed a previously skipped release")
	}
}

func TestAutomaticUpdateIsSavedAndNotRepeated(t *testing.T) {
	m := newUpdateTestModel()
	saveCalls := 0
	m.saveConfigFile = func() { saveCalls++ }
	m.App.Config.Application.LastCheckedVersion = "v1"

	m.handleUpdatedVersionFound("v2")
	if m.App.Config.Application.LastCheckedVersion != "v2" || saveCalls != 1 {
		t.Fatalf("automatic update was not saved once: tag=%q calls=%d", m.App.Config.Application.LastCheckedVersion, saveCalls)
	}
	if !m.extras.updateOpen.Peek() {
		t.Fatal("automatic update dialog did not open")
	}

	m.finishUpdate()
	if m.extras.updateOpen.Peek() || saveCalls != 1 {
		t.Fatal("closing an automatically saved update wrote again or stayed open")
	}
	m.handleUpdatedVersionFound("v2")
	if m.extras.updateOpen.Peek() || saveCalls != 1 {
		t.Fatal("the same automatic update was repeated")
	}
}

func TestFinishUpdateActionsMarkChecked(t *testing.T) {
	for _, test := range []struct {
		name   string
		action func(*Model)
	}{
		{name: "skip", action: (*Model).skipUpdate},
		{name: "later", action: (*Model).laterUpdate},
		{name: "release", action: (*Model).releaseUpdate},
	} {
		t.Run(test.name, func(t *testing.T) {
			m := newUpdateTestModel()
			saveCalls := 0
			m.saveConfigFile = func() { saveCalls++ }
			m.App.Config.Application.LastCheckedVersion = "v1"
			m.extras.updateVersion.Set("v2")
			m.extras.updateOpen.Set(true)

			test.action(m)
			if m.App.Config.Application.LastCheckedVersion != "v2" || saveCalls != 1 {
				t.Fatalf("action did not mark the release once: tag=%q calls=%d", m.App.Config.Application.LastCheckedVersion, saveCalls)
			}
			if m.extras.updateOpen.Peek() {
				t.Fatal("update dialog stayed open")
			}
		})
	}
}
