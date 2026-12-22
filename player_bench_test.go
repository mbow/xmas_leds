package main

import (
	"testing"

	"github.com/mbow/xmas_leds/effects"
)

func BenchmarkPlayerRender(b *testing.B) {
	for i, effect := range playlist {
		b.Run(effect.name, func(b *testing.B) {
			b.ReportAllocs()
			p := player{index: i}
			var pixels effects.Strip
			for b.Loop() {
				p.render(&pixels, false, false)
			}
		})
	}
}
