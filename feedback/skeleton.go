package feedback

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Skeleton is a placeholder block with a moving sheen.
func Skeleton() ui.Element {
	c := ui.Current()
	t := c.Theme()
	p := ui.Loop(1600*time.Millisecond, ui.Linear)
	return ui.Box().Style(
		s.Width(s.Fill),
		s.Height(t.Space(4)),
		s.Radius(t.Radius),
		s.Overflow(s.Clip),
		s.Background(func() s.Color {
			alpha := float32(0.45 + 0.3*p.Get())
			return s.Palette.SurfaceHover.Alpha(alpha)
		}),
	)
}
