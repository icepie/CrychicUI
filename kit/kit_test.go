package kit

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestKitHelpersRender(t *testing.T) {
	tt := ui.NewTester(func() {
		Card().Children(func() {
			CardHead("info", "Overview", func() {
				Chip("OK", s.Palette.Success)
			})
			Muted("Secondary text")
			Numeric("42")
		})
	}, 360, 200)
	if !tt.HasText("Overview") || !tt.HasText("OK") || !tt.HasText("Secondary text") || !tt.HasText("42") {
		t.Fatalf("missing rendered kit content: %q", tt.Texts())
	}
}

func TestIndexFoldAndMarked(t *testing.T) {
	lo, hi := IndexFold("AuroraOps Server", "ops")
	if lo != 6 || hi != 9 {
		t.Fatalf("IndexFold = (%d, %d), want (6, 9)", lo, hi)
	}
	spans := Marked("AuroraOps Server", lo, hi)
	if len(spans) != 3 || spans[1].Text != "Ops" {
		t.Fatalf("unexpected Marked spans: %+v", spans)
	}
}
