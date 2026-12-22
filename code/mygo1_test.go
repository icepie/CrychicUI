package code

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTerminalRendersLines(t *testing.T) {
	tt := ui.NewTester(func() {
		Terminal("auroraops · diagnostics", []string{
			"diag> status",
			"12:00:00 [INFO] connected",
		}, TerminalOptions{Height: 200, Prompt: "diag>"})
	}, 480, 260)
	if !tt.HasText("auroraops · diagnostics") || !tt.HasText("12:00:00 [INFO] connected") {
		t.Fatalf("missing terminal lines: %q", tt.Texts())
	}
}
