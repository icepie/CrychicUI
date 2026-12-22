package feedback

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/icepie/CrychicUI/kit"
)

// ProgressBar is a bar whose fill eases to the value.
func ProgressBar(label string, value float64) ui.Element {
	if label == "" {
		panic("feedback: ProgressBar needs a label")
	}
	if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || value > 1 {
		panic(fmt.Sprintf("feedback: ProgressBar value out of [0,1]: %v", value))
	}
	c := ui.Current()
	t := c.Theme()
	rad := t.Space(0.75)
	v := float32(value)
	w := ui.AnimateTo(func() float32 { return v }, ui.Smooth)
	return ui.Box().Style(
		s.Width(s.Fill),
		s.Height(t.Space(1.5)),
		s.Radius(rad),
		s.Background(s.Palette.Border),
		s.Overflow(s.Clip),
	).Role(ui.RoleProgress).Label(label).Range(0, 1, value).Draw(kit.Inside(rad, func(p *ui.Painter, r ui.Rect) {
		if frac := w.Get(); frac > 0 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * frac, H: r.H}, s.Palette.Accent, rad)
		}
	}))
}
