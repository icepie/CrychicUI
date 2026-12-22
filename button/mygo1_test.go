package button

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestButtonsClick(t *testing.T) {
	var hits int
	tt := ui.NewTester(func() {
		ui.Row().Children(func() {
			Solid("Save").OnClick(func() { hits += 1 })
			Outline("Cancel").OnClick(func() { hits += 10 })
			TextButton("More").OnClick(func() { hits += 100 })
		})
	}, 400, 120)

	for _, name := range []string{"Save", "Cancel", "More"} {
		if err := tt.Click(name); err != nil {
			t.Fatalf("Click(%q): %v", name, err)
		}
	}
	if hits != 111 {
		t.Fatalf("hits = %d, want 111", hits)
	}
}
