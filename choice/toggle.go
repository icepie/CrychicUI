package choice

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/icepie/CrychicUI/kit"
	"github.com/icepie/CrychicUI/sound"
)

// Toggle is a switch whose knob springs.
func Toggle(label string, on *bool) ui.Element {
	c := ui.Current()
	if on == nil || label == "" {
		panic("choice: " + who("Toggle", label) + " needs a label and state")
	}
	t := c.Theme()
	sig := ui.NewSignal(*on)
	root := ui.SwitchBase(sig).Label(label).Style(s.Gap(t.Space(2)))
	root.Children(func() {
		track(sig.Get)
		ui.Text(label)
	})
	root.OnChange(func() {
		*on = sig.Get()
		sound.Play(sound.Toggle)
		kit.Log("Toggle", "toggled", "on", *on)
	})
	return root
}
