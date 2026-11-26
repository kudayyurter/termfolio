package main

import "testing"

func benchLook(b *testing.B, l look) {
	s := &state{t: 3, dt: 1.0 / 24}
	for i := 0; i < b.N; i++ {
		c := newCanvas(190, 52)
		l.draw(c, s)
		_ = c.render()
	}
}
func BenchmarkSynth(b *testing.B)     { benchLook(b, &synth{}) }
func BenchmarkEditorial(b *testing.B) { benchLook(b, &editorial{}) }
func BenchmarkScene(b *testing.B)     { benchLook(b, &scene{}) }
func BenchmarkRender(b *testing.B) {
	c := newCanvas(190, 52)
	(&synth{}).draw(c, &state{t: 3})
	for i := 0; i < b.N; i++ {
		_ = c.render()
	}
}
