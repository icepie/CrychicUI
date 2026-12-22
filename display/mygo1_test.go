package display

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestBadgeAndIconView(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Row().Children(func() {
			IconView("home", IconViewOptions{Size: 16})
			Badge("3", BadgeOptions{Variant: BadgeNeutral})
			Badge("OK", BadgeOptions{Variant: BadgeSuccess})
		})
	}, 300, 100)
	if !tt.HasText("3") || !tt.HasText("OK") {
		t.Fatalf("missing badge texts: %q", tt.Texts())
	}
}
