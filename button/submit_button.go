package button

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/icepie/CrychicUI/icon"
	"github.com/icepie/CrychicUI/kit"
	"github.com/icepie/CrychicUI/sound"
)

// SubmitState is a SubmitButton's current phase.
type SubmitState int

// Submit phases.
const (
	SubmitIdle SubmitState = iota
	SubmitLoading
	SubmitSuccess
	SubmitError
)

// SubmitButton morphs through idle, loading, success and error.
func SubmitButton(label string, state SubmitState) ui.Element {
	if state < SubmitIdle || state > SubmitError {
		panic("button: SubmitButton state out of range")
	}
	c := ui.Current()
	t := c.Theme()
	root := kit.Press(ui.ButtonBase().Label(label).Style(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(t.Space(2)),
		s.Padding(t.Space(2), t.Space(4)),
		s.Radius(t.Radius),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)).Disabled(state == SubmitLoading)
	if state == SubmitSuccess {
		sound.Play(sound.Success)
	} else if state == SubmitError {
		sound.Play(sound.Error)
	}
	name := "arrow-up"
	switch state {
	case SubmitLoading:
		name = "loader-circle"
	case SubmitSuccess:
		name = "check"
	case SubmitError:
		name = "x"
	}
	spin := ui.Loop(time.Second, ui.Linear)
	root.Children(func() {
		ic := ui.Icon(icon.Must(name)).Style(s.Width(16), s.Height(16))
		if state == SubmitLoading {
			ic.Style(s.Rotate(func() float32 { return spin.Get() * 360 }))
		}
		ui.Text(label).Style(s.SingleLine(true))
	})
	return root
}
