package ui

import (
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
)

func TestStatusBarIsConfinedToContentPane(t *testing.T) {
	m := &Model{
		tr:         newTranslator("en"),
		route:      mygoUI.NewSignal(routeWelcome),
		servers:    mygoUI.NewSignalFunc([]*backend.ServerConfig(nil), nil),
		status:     mygoUI.NewSignal("Ready"),
		loading:    mygoUI.NewSignal(false),
		connecting: mygoUI.NewSignal(false),
	}
	percent := mygoUI.NewSignal(float32(20))
	tt := mygoUI.NewTester(func() {
		mygoUI.SplitPercent(percent, m.content, func() {
			mygoUI.Box().Label("queue")
		}).Second().Collapsed(false).Style(fillStyle)
	}, 600, 400)

	status, ok := tt.Find("status-bar")
	if !ok {
		t.Fatal("status bar not found")
	}
	if status.X != 0 || status.Y != 374 || status.W < 479 || status.W > 480 || status.H != 26 {
		t.Fatalf("status bar = %+v, want x=0 y=374 w≈480 h=26", status)
	}
	queue, ok := tt.Find("queue")
	if !ok || queue.X < 479 || queue.X > 481 || queue.W < 119 || queue.W > 121 {
		t.Fatalf("queue pane = %+v, %v; want x≈480 w≈120", queue, ok)
	}
}
