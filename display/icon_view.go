package display

import (
	"math"

	"github.com/icepie/CrychicUI/icon"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// IconViewOptions tune an IconView.
type IconViewOptions struct {
	// Size is the icon's edge in DIPs; zero is 16.
	Size float32
}

// IconView shows a Lucide icon with smooth content transitions.
func IconView(name string, o IconViewOptions) ui.Element {
	if o.Size == 0 {
		o.Size = 16
	}
	if math.IsNaN(float64(o.Size)) || math.IsInf(float64(o.Size), 0) || o.Size <= 0 {
		panic("display: IconView size must be finite and positive")
	}
	return ui.Icon(icon.Must(name)).Style(
		s.Width(o.Size),
		s.Height(o.Size),
		s.Shrink(0),
	).ContentTransition(ui.ContentTransition{})
}
