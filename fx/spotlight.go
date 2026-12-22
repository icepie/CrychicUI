package fx

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/icepie/CrychicUI/kit"
)

// Spotlight casts a soft light following the pointer.
func Spotlight(content func()) ui.Element {
	c := ui.Current()
	root := scene(content)
	t := c.Theme()
	x, y, a := follow(root)
	return root.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		if alpha := a.Get(); alpha > 0 {
			glow(p, r.X+x.Get(), r.Y+y.Get(), t.Space(30), s.Palette.Accent, 0.4*alpha)
		}
	})).Children(content)
}
