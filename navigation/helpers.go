// Package navigation holds bars, tabs, menus and paths.
package navigation

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// stack puts the indicator under face, one cell.
func stack(on func() bool, indicator func() ui.Element, face func() ui.Element) {
	ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Width(s.Fill)).Children(func() {
		ui.Show(on, func() {
			indicator().Key("mark").Style(s.ColumnStart(1), s.RowStart(1))
		})
		face().Key("face").Style(s.ColumnStart(1), s.RowStart(1))
	})
}

// valid reports whether i indexes n items.
func valid(i, n int) bool { return i >= 0 && i < n }

func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}
