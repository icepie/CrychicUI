package choice

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/icepie/CrychicUI/kit"
)

var drawIn = ui.Animation{Duration: 160 * time.Millisecond}

// unit converts on to an animation target.
func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// box is a check box whose mark strokes in.
func box(on func() bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	hovered := ui.NewSignal(false)
	b := ui.Box().Style(
		style.Width(t.Space(4)),
		style.Height(t.Space(4)),
		style.Radius(t.Space(1)),
		style.NoShrink(true),
		style.BorderWidth(1),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true}),
		style.Background(func() style.Color {
			if on() {
				return style.Palette.Accent
			}
			return style.Palette.Background
		}),
		style.BorderColor(func() style.Color {
			if on() || hovered.Get() {
				return style.Palette.Accent
			}
			return t.Border.Mix(t.Text, 0.25)
		}),
	).OnHover(hovered.Set)
	drawn := ui.AnimateTo(func() float32 { return unit(on()) }, drawIn)
	return b.DrawOver(func(p *ui.Painter, r ui.Rect) {
		mark(p, r, drawn.Get(), 0, t.Space(0.5), style.Palette.AccentText)
	})
}

// mark strokes a check, part drawn, morphed toward a dash.
func mark(p *ui.Painter, r ui.Rect, drawn, dash, width float32, col style.Color) {
	if drawn <= 0 {
		return
	}
	check := [3][2]float32{{0.22, 0.52}, {0.42, 0.71}, {0.78, 0.31}}
	flat := [3][2]float32{{0.25, 0.5}, {0.5, 0.5}, {0.75, 0.5}}
	var pts [3][2]float32
	for i := range pts {
		pts[i] = [2]float32{
			r.X + r.W*(check[i][0]+(flat[i][0]-check[i][0])*dash),
			r.Y + r.H*(check[i][1]+(flat[i][1]-check[i][1])*dash),
		}
	}
	a, b := span(pts[0], pts[1]), span(pts[1], pts[2])
	left := (a + b) * min(drawn, 1)
	line := [][2]float32{pts[0]}
	if left <= a {
		line = append(line, along(pts[0], pts[1], left/a))
	} else {
		line = append(line, pts[1], along(pts[1], pts[2], (left-a)/b))
	}
	p.StrokePolyline(line, width, col)
}

func span(a, b [2]float32) float32 {
	return float32(math.Hypot(float64(b[0]-a[0]), float64(b[1]-a[1])))
}

func along(a, b [2]float32, f float32) [2]float32 {
	return [2]float32{a[0] + (b[0]-a[0])*f, a[1] + (b[1]-a[1])*f}
}

// track is a switch track whose knob springs across.
func track(on func() bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	w, h, in := t.Space(9), t.Space(5), t.Space(0.5)
	off := t.Border.Mix(t.Text, 0.15)
	tr := ui.Box().Style(
		style.Width(w),
		style.Height(h),
		style.Radius(h/2),
		style.NoShrink(true),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true}),
		style.Background(func() style.Color {
			if on() {
				return t.Accent
			}
			return off
		}),
	)
	x := ui.AnimateTo(func() float32 { return (w - h) * unit(on()) }, ui.Snappy)
	return tr.Children(func() {
		ui.Box().Style(
			style.Position(style.Absolute),
			style.Top(in),
			style.Left(in),
			style.Width(h-2*in),
			style.Height(h-2*in),
			style.Radius(h),
			style.Background(style.Palette.AccentText),
			style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.25)}),
			style.X(x.Get),
		)
	})
}

// who names a component and its caller's label.
func who(component, label string) string { return fmt.Sprintf("%s %q", component, label) }

// distinct panics unless items are non-empty and unique.
func distinct(component string, items []string) {
	if len(items) == 0 {
		panic("choice: " + component + " needs items")
	}
	for i, item := range items {
		if item == "" || slices.Contains(items[:i], item) {
			panic("choice: " + component + " needs distinct, non-empty items")
		}
	}
}
