package feedback

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestToasterDisplaysWindowToast(t *testing.T) {
	tt := ui.NewTester(func() {
		c := ui.Current()
		ui.Column().Children(func() {
			ui.Button("Notify").OnClick(func() {
				c.AddToast(ui.Toast{Type: "success", Title: "Saved changes"})
			})
		})
		Toaster(ToasterOptions{Close: "关闭"})
	}, 480, 240)
	if err := tt.Click("Notify"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Saved changes") {
		t.Fatalf("expected toast text, got %q", tt.Texts())
	}
}
