// Package fx holds backdrops, particles, borders and text fills.
package fx

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// scene is a clipped backdrop that content sits on.
func scene(content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("fx: a backdrop needs content")
	}
	t := c.Theme()
	return ui.Box().Style(style.Width(style.Fill), style.MinHeight(t.Space(40)), style.Radius(t.Radius), style.Overflow(style.Clip))
}

// phase loops 0 to 1; reduced motion holds 0.
func phase(period time.Duration) *ui.Animated {
	c := ui.Current()
	if c.Preferences().ReduceMotion {
		return ui.AnimateTo(func() float32 { return 0 }, ui.Snappy)
	}
	return ui.Loop(period, ui.Linear)
}

func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// at is a gradient stop of col at place.
func at(col style.Color, place float32) ui.GradientStop {
	return ui.GradientStop{Color: col, At: place}
}

// glow paints a soft disc fading out from its center.
func glow(p *ui.Painter, x, y, radius float32, col style.Color, alpha float32) {
	const rings = 12
	for i := range rings {
		var disc ui.Path
		p.FillPath(disc.Circle(x, y, radius*(1-float32(i)/rings)), col.Alpha(alpha/rings))
	}
}

// follow eases toward the pointer; a fades with hover.
func follow(root ui.Element) (x, y, a *ui.Animated) {
	over := ui.NewSignal(false)
	targetX := ui.NewSignal(float32(0))
	targetY := ui.NewSignal(float32(0))
	x = ui.AnimateTo(targetX.Get, ui.Smooth)
	y = ui.AnimateTo(targetY.Get, ui.Smooth)
	a = ui.AnimateTo(func() float32 { return unit(over.Get()) }, ui.Smooth)
	root.OnHover(func(in bool) {
		over.Set(in)
	}).OnPointerMove(func(px, py float32) {
		if !over.Get() {
			x.Jump(px)
			y.Jump(py)
		}
		targetX.Set(px)
		targetY.Set(py)
	})
	return x, y, a
}

// headline is the bold span the text fills draw.
func headline(text string) ui.Span {
	c := ui.Current()
	if text == "" {
		panic("fx: text effects need text")
	}
	return ui.Span{Text: text, Style: style.Of(style.FontSize(c.Theme().Rem(1.5)), style.FontWeight(700))}
}

// filled is a labeled box sized to s.
func filled(s ui.Span) ui.Element {
	tl := ui.ShapeRichText([]ui.Span{s}, style.Attr{}, 0)
	return ui.Box().Style(style.Width(tl.Width), style.Height(tl.Height), style.NoShrink(true)).Role(ui.RoleText).Label(s.Text)
}
