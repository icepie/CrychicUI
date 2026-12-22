// Package agent holds prompt, run and answer components.
package agent

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/icepie/CrychicUI/display"
	"github.com/icepie/CrychicUI/icon"
	"github.com/icepie/CrychicUI/kit"
)

// def fills an empty string with its default.
func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

func unit(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

// StepState is the state of a step or tool call.
type StepState uint8

// Step states.
const (
	StepPending StepState = iota
	StepRunning
	StepDone
	StepFailed
)

// mark draws a state: dashed, spinning, checked or crossed.
func mark(s StepState) ui.Element {
	c := ui.Current()
	t := c.Theme()
	box := ui.Box().Style(style.Width(t.Space(5)), style.Height(t.Space(5)), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center))
	return box.Children(func() {
		switch s {
		case StepRunning:
			spin := ui.Loop(time.Second, ui.Linear)
			ui.Icon(icon.Must("loader-circle")).Key(s).Style(
				style.Width(16),
				style.Height(16),
				style.TextColor(style.Palette.Accent),
				style.Rotate(func() float32 { return 360 * spin.Get() }),
			)
		case StepDone:
			ui.Icon(icon.Must("circle-check")).Key(s).Style(
				style.Width(16),
				style.Height(16),
				style.TextColor(style.Palette.Success),
				kit.Pop,
			)
		case StepFailed:
			ui.Icon(icon.Must("circle-x")).Key(s).Style(
				style.Width(16),
				style.Height(16),
				style.TextColor(style.Palette.Danger),
				kit.Pop,
			)
		default:
			ui.Icon(icon.Must("circle-dashed")).Key(s).Style(style.Width(16), style.Height(16), style.TextColor(style.Palette.TextMuted))
		}
	})
}

// stateBadge is a colored pill naming s.
func stateBadge(s StepState, pending, running, done, failed string) ui.Element {
	text, v := pending, display.BadgeNeutral
	switch s {
	case StepRunning:
		text, v = running, display.BadgeAccent
	case StepDone:
		text, v = done, display.BadgeSuccess
	case StepFailed:
		text, v = failed, display.BadgeDanger
	}
	return display.Badge(text, display.BadgeOptions{Variant: v}).Key(s)
}
