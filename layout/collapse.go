package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/icepie/CrychicUI/kit"
)

// Collapse shows content while open; its height springs.
func Collapse(open bool, content func()) ui.Element {
	return ui.Column().Style(
		s.Width(s.Fill),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Size: true}),
	).Children(func() {
		if open {
			ui.Column().Key("body").Style(s.Width(s.Fill), kit.Enter).Children(content)
		}
	})
}
