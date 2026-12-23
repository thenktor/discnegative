package ui

import (
	"testing"

	mygoUI "github.com/egoist/mygo/ui"
)

func TestColumnsButtonUsesIcon(t *testing.T) {
	m := newPageStateTestModel()
	m.extras.columnsOpen = mygoUI.NewSignal(false)
	tt := mygoUI.NewTester(func() {
		mygoUI.Row().Children(func() { m.columnsButton() })
	}, 200, 100)
	button, ok := tt.AccessNamed("Columns")
	if !ok {
		t.Fatal("columns button with accessible label is missing")
	}
	if button.Bounds.W != 32 || button.Bounds.H != 32 {
		t.Fatalf("columns icon button size = %vx%v, want 32x32", button.Bounds.W, button.Bounds.H)
	}
	if _, ok := tt.AccessByRole(mygoUI.RoleText, "Columns"); ok {
		t.Fatal("columns button still renders a visible text label")
	}
	requireVisibleIconPixels(t, tt, button.Bounds)
	if err := tt.Click("Columns"); err != nil {
		t.Fatalf("open columns dialog: %v", err)
	}
	if !m.extras.columnsOpen.Peek() {
		t.Fatal("columns icon button did not open the dialog")
	}
}
