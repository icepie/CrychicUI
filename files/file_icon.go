package files

import (
	"fmt"
	"path/filepath"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FileIconOptions size a FileIcon.
type FileIconOptions struct {
	// Size is the tile's side; zero gives the default.
	Size float32
}

// FileIcon is a tile picked by extension; it swaps.
func FileIcon(name string, o FileIconOptions) ui.Element {
	c := ui.Current()
	if name == "" {
		panic(fmt.Sprintf("files: FileIcon needs a name, got %q", name))
	}
	t := c.Theme()
	dimension("FileIcon", &o.Size, t.Space(12))
	f := FileItem{Name: name}
	ink := kindInk(t, f)
	ext := strings.ToUpper(strings.TrimPrefix(filepath.Ext(name), "."))
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1)), s.Align(s.Center)).Role(ui.RoleImage).Label(name)
	return root.Children(func() {
		fileTile(f, o.Size)
		if ext != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Background(ink.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(ext).Style(s.FontSize(t.Rem(0.6)), s.FontWeight(s.Bold), s.TextColor(ink), s.Padding(0, t.Space(1.5)), s.Radius(999), s.Background(ink.Alpha(0.12)), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
		}
	})
}
