// Package kit holds shared CrychicUI helpers built on MyGo 1.0 retained UI.
package kit

import (
	"log/slog"
	"time"

	"github.com/icepie/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Press shrinks e slightly while pressed using MyGo 1.0 state styles.
func Press(e ui.Element) ui.Element {
	return e.Style(
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true}),
		s.Pressed(s.Scale(0.97)),
	)
}

// Lift raises e 2 DIP while hovered.
func Lift(e ui.Element) ui.Element {
	return e.Style(
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true}),
		s.Hover(s.Y(-2)),
	)
}

var (
	// Enter fades an element in from 4 DIP below.
	Enter = s.Of(
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut},
			Opacity:   true,
			Pose:      true,
		}),
		s.Enter(s.Y(4), s.Opacity(0)),
		s.Exit(s.Y(4), s.Opacity(0)),
	)
	// Pop scales an element in and out with a subtle bounce.
	Pop = s.Of(
		ui.Animate(&ui.Transition{
			Animation: ui.Bouncy,
			Opacity:   true,
			Pose:      true,
		}),
		s.Enter(s.Scale(0.92), s.Opacity(0)),
		s.Exit(s.Scale(0.92), s.Opacity(0)),
	)
)

// OnClick attaches a click handler that plays cue before calling fn.
func OnClick(e ui.Element, cue sound.Cue, fn func()) ui.Element {
	return e.OnClick(func() {
		sound.Play(cue)
		if fn != nil {
			fn()
		}
	})
}

// Card returns the shared card surface.
func Card() ui.Element {
	return ui.Column().Style(
		s.Background(s.Palette.Background),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Radius(8),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: Shade(0.06)}),
	)
}

// Inside clips fn to its box rounded by radius.
func Inside(radius float32, fn func(p *ui.Painter, r ui.Rect)) func(p *ui.Painter, r ui.Rect) {
	return func(p *ui.Painter, r ui.Rect) { p.Clip(r, min(radius, r.W/2, r.H/2), func() { fn(p, r) }) }
}

// Shade is black at alpha a, for shadows.
func Shade(a float32) s.Color { return s.RGBA(0, 0, 0, a) }

// Muted returns secondary text.
func Muted[V ui.StringValue](text V) ui.Element {
	return ui.Text(text).Style(s.TextColor(s.Palette.TextMuted))
}

// Numeric returns text whose digits roll on change.
func Numeric[V ui.StringValue](text V) ui.Element {
	return ui.Text(text).ContentTransition(ui.ContentTransition{Numeric: true})
}

// Log records a component state change at debug level.
func Log(component, event string, args ...any) {
	slog.Debug("crychic: "+component+" "+event, args...)
}
