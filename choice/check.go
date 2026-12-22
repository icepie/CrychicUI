package choice

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/icepie/CrychicUI/kit"
	"github.com/icepie/CrychicUI/sound"
)

// Check is a check box whose mark draws in.
func Check(label string, checked *bool) ui.Element {
	c := ui.Current()
	if checked == nil || label == "" {
		panic("choice: " + who("Check", label) + " needs a label and state")
	}
	t := c.Theme()
	sig := ui.NewSignal(*checked)
	root := ui.CheckboxBase(sig).Label(label).Style(s.Gap(t.Space(2)))
	root.Children(func() {
		box(sig.Get)
		ui.Text(label)
	})
	root.OnChange(func() {
		*checked = sig.Get()
		sound.Play(sound.Toggle)
		kit.Log("Check", "toggled", "on", *checked)
	})
	return root
}
