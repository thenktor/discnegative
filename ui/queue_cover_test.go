package ui

import (
	"context"
	"image"
	"image/color"
	"slices"
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
)

func newQueueCoverTestModel(t *testing.T) (*Model, []queueItem) {
	t.Helper()
	m, items, _ := newQueueLayoutModel(t)
	m.queue = mygoUI.NewSignalFunc(items, nil)
	m.extras.settingsDisableFavorites = mygoUI.NewSignal(false)
	m.extras.settingsDisableRatings = mygoUI.NewSignal(false)
	m.extras.queueSelection = mygoUI.NewSet[int]()
	m.extras.relatedSelection = mygoUI.NewSet[int]()
	m.extras.infoImage = mygoUI.NewSignal[mygoUI.ImageSource](nil)
	m.extras.infoCoverID = mygoUI.NewSignal("")
	m.extras.coverOpen = mygoUI.NewSignal(false)
	return m, items
}

func newQueueCoverTester(m *Model, items []queueItem) *mygoUI.Tester {
	return mygoUI.NewTester(func() {
		m.ctx = mygoUI.Current()
		mygoUI.List(items, func(item queueItem) int { return item.Index },
			func(item queueItem, row mygoUI.ListRow) { m.queueRow(item, row, false) },
		).RowHeight(queueRowHeight)
	}, 500, 160)
}

func TestQueueCoverClickDoesNotOpenEnlargedCover(t *testing.T) {
	m, items := newQueueCoverTestModel(t)
	tt := newQueueCoverTester(m, items)
	if err := tt.Click("One Cover"); err != nil {
		t.Fatalf("click queue cover: %v", err)
	}
	if m.extras.coverOpen.Peek() {
		t.Fatal("clicking a queue cover opened the enlarged cover dialog")
	}
}

func TestQueueCoverContextMenuOpensCover(t *testing.T) {
	m, items := newQueueCoverTestModel(t)
	requested := ""
	m.fullCoverLoader = func(id string, callback func(image.Image, error)) context.CancelFunc {
		requested = id
		callback(solidNowPlayingTestImage(color.RGBA{R: 255, A: 255}), nil)
		return func() {}
	}
	tt := newQueueCoverTester(m, items)
	if err := tt.RightClick("One"); err != nil {
		t.Fatalf("open queue context menu: %v", err)
	}
	infoIndex, coverIndex := -1, -1
	for i, label := range tt.Menu() {
		switch label {
		case "Show info":
			infoIndex = i
		case "Show cover artwork":
			coverIndex = i
		}
	}
	if infoIndex < 0 || coverIndex != infoIndex+1 {
		t.Fatalf("cover action is not directly below Show info: %v", tt.Menu())
	}
	if err := tt.ChooseMenuItem("Show cover artwork"); err != nil {
		t.Fatalf("choose cover action: %v", err)
	}
	tt.Frame()
	if requested != "one" {
		t.Fatalf("requested cover = %q, want one", requested)
	}
	if !m.extras.coverOpen.Peek() || m.extras.infoImage.Peek() == nil {
		t.Fatal("cover action did not open the enlarged cover")
	}
}

func TestQueueCoverContextMenuDisabledForMultiSelect(t *testing.T) {
	m, items := newQueueCoverTestModel(t)
	m.extras.queueSelection.Replace(0, 1)
	tt := newQueueCoverTester(m, items)
	if err := tt.RightClick("One"); err != nil {
		t.Fatal(err)
	}
	for _, item := range tt.SystemMenu().Items {
		if item.Label == "Show cover artwork" && item.Enabled {
			t.Fatal("cover action is enabled for multiple selected tracks")
		}
	}
}

func TestQueueCoverActionGermanTranslation(t *testing.T) {
	tr := newTranslator("de")
	if got := tr.L("Show cover artwork"); got != "Cover Artwort anzeigen" {
		t.Fatalf("German cover action = %q", got)
	}
}

func TestQueueCoverActionPresent(t *testing.T) {
	m, items := newQueueCoverTestModel(t)
	tt := newQueueCoverTester(m, items)
	if err := tt.RightClick("One"); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(tt.Menu(), "Show cover artwork") {
		t.Fatal("cover action is missing from queue context menu")
	}
	if !slices.Contains(tt.Menu(), "Show info") || slices.Contains(tt.Menu(), "Show info…") {
		t.Fatalf("queue info label is not exactly Show info: %v", tt.Menu())
	}
}
