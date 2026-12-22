package fx

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// shine lifts Base to Glint in a band at At.
var shine = shader.MustCompile(`package main

var Base vec4
var Glint vec4
var At float

func Fragment(dst vec4, pos vec2) vec4 {
	x := pos.x / rectSize().x
	c := mix(Base, Glint, smoothstep(0.15, 0, abs(x-At)))
	return vec4(c.rgb*c.a, c.a)
}
`)

// ShinyText passes a sheen over muted text in a loop.
func ShinyText(text string) ui.Element {
	s := headline(text)
	e := filled(s)
	p := phase(2500 * time.Millisecond)
	return e.Draw(func(p2 *ui.Painter, r ui.Rect) {
		at := -0.2 + 1.4*p.Get()
		o := shader.Options{Uniforms: map[string]any{"Base": style.Palette.TextMuted, "Glint": style.Palette.Text, "At": at}}
		shine.Fill(p2, r, o, func() { p2.RichText(r.X, r.Y, 0, s) })
	})
}
