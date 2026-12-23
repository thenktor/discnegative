package ui

import (
	"math"
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
)

func requireZoom(t *testing.T, m *Model, want float32) {
	t.Helper()
	if got := m.ctx.Zoom(); math.Abs(float64(got-want)) > 0.001 {
		t.Fatalf("zoom = %v, want %v", got, want)
	}
}

func TestDisableDPIDetectionCompensatesMonitorScale(t *testing.T) {
	m := newPageStateTestModel()
	scale := mygoUI.NewSignal(float32(2))
	m.scaleReader = func() float32 { return scale.Get() }
	m.App.Config.Application.UIScaleSize = "Normal"
	m.App.Config.Application.DisableDPIDetection = true
	tt := mygoUI.NewTester(func() {
		m.ctx = mygoUI.Current()
		m.applyUIScale()
	}, 400, 300)
	requireZoom(t, m, 0.5)

	scale.Set(4)
	tt.Frame()
	requireZoom(t, m, 0.25)

	m.App.Config.Application.UIScaleSize = "Larger"
	m.applyUIScale()
	requireZoom(t, m, 0.275)

	m.App.Config.Application.DisableDPIDetection = false
	m.applyUIScale()
	requireZoom(t, m, 1.1)

	m.App.Config.Application.UIScaleSize = "Smaller"
	m.applyUIScale()
	requireZoom(t, m, 0.85)
}
