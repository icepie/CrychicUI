package fx

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BorderBeam runs a light segment around content's border.
func BorderBeam(content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("fx: BorderBeam needs content")
	}
	t := c.Theme()
	root := ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.AlignSelf(s.Start), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	p := phase(4 * time.Second)
	none := s.Palette.Accent.Alpha(0)
	return root.Children(func() {
		ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.Padding(t.Space(4))).Children(content)
		ui.Box().Style(
			s.ColumnStart(1),
			s.RowStart(1),
			s.Radius(t.Radius),
			s.BorderWidth(t.Space(0.5)),
			s.BorderColor(s.Transparent),
			s.Dynamic(func() s.Attr {
				return ui.BorderGradient(ui.ConicGradient{
					Angle: 360 * p.Get(),
					Stops: []ui.GradientStop{at(none, 0), at(none, 0.8), at(s.Palette.Accent, 0.95), at(none, 1)},
				})
			}),
		).PassThrough(true)
	})
}
