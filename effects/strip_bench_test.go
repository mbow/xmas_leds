package effects

import "testing"

func BenchmarkGlow(b *testing.B) {
	b.ReportAllocs()
	var sink int
	for b.Loop() {
		sink = glow(17, 40)
	}
	_ = sink
}

func BenchmarkGRB(b *testing.B) {
	b.ReportAllocs()
	var sink uint32
	var phase int
	for b.Loop() {
		sink = grb(phase, 100)
		phase++
		if phase == hueCycleFrames {
			phase = 0
		}
	}
	_ = sink
}

func BenchmarkEffects(b *testing.B) {
	cases := []struct {
		name string
		draw func(*Strip, uint32)
	}{
		{name: "comet", draw: Comet},
		{name: "rainbow", draw: Rainbow},
		{name: "wipe", draw: Wipe},
		{name: "chase", draw: Chase},
		{name: "scanner", draw: Scanner},
		{name: "breathing", draw: Breathing},
		{name: "twinkle", draw: Twinkle},
		{name: "fire", draw: Fire},
		{name: "ripple", draw: Ripple},
		{name: "candy cane", draw: CandyCane},
		{name: "balls", draw: Balls},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			var pixels Strip
			var frame uint32
			for b.Loop() {
				clear(pixels[:])
				tc.draw(&pixels, frame)
				frame++
			}
		})
	}
}
