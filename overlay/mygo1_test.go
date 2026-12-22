package overlay

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestModalAndSelectMenu(t *testing.T) {
	modalOpen := ui.NewSignal(false)
	chosen := ui.NewSignal(0)
	menuOpen := ui.NewSignal(false)

	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			ui.Button("Open Modal").OnClick(func() { modalOpen.Set(true) })
			SelectMenu("Location", []string{"Unbound", "Rack A", "Rack B"}, chosen, menuOpen, SelectMenuOptions{
				Search: "Filter",
				Empty:  "None",
			})
		})
		Modal("Verify Password", modalOpen, ModalOptions{Close: "关闭"}, func() {
			ui.Text("Enter device password")
		})
	}, 480, 360)

	if err := tt.Click("Open Modal"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Verify Password") || !tt.HasText("Enter device password") {
		t.Fatalf("modal content missing: %q", tt.Texts())
	}
	if err := tt.Click("关闭"); err != nil {
		t.Fatal(err)
	}
	if modalOpen.Peek() {
		t.Fatalf("expected modal closed")
	}

	if err := tt.Click("Location"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Rack B"); err != nil {
		t.Fatal(err)
	}
	if chosen.Peek() != 2 {
		t.Fatalf("chosen = %d, want 2", chosen.Peek())
	}
}
