package main

import (
	"math"
	"testing"

	"github.com/mbow/xmas_leds/effects"
)

func TestButtonNavigation(t *testing.T) {
	t.Parallel()

	type step struct {
		a, b  bool
		count int
		want  int
	}
	last := len(playlist) - 1

	tests := []struct {
		name  string
		steps []step
	}{
		{
			name: "bounce and long press registers once",
			steps: []step{
				{a: false, b: false, count: 1, want: 0},
				{a: true, b: false, count: 1, want: 0},
				{a: false, b: false, count: 1, want: 0},
				{a: true, b: false, count: 2, want: 0},
				{a: true, b: false, count: effects.FPS, want: last},
				{a: false, b: false, count: 1, want: last},
				{a: true, b: false, count: 1, want: last},
				{a: false, b: false, count: 3, want: last},
			},
		},
		{
			name: "two-sample release bounce does not clear held state",
			steps: []step{
				{a: false, b: true, count: 2, want: 0},
				{a: false, b: true, count: 1, want: 1},
				{a: false, b: false, count: 2, want: 1},
				{a: false, b: true, count: 5, want: 1},
				{a: false, b: false, count: 3, want: 1},
				{a: false, b: true, count: 2, want: 1},
				{a: false, b: true, count: 1, want: 2},
			},
		},
		{
			name: "simultaneous press and staggered release leaves selection unchanged",
			steps: []step{
				{a: true, b: true, count: 5, want: 0},
				{a: false, b: true, count: 5, want: 0},
				{a: false, b: false, count: 3, want: 0},
				{a: false, b: true, count: 2, want: 0},
				{a: false, b: true, count: 1, want: 1},
			},
		},
		{
			name: "rolling from a through both to b stays held until full release",
			steps: []step{
				{a: true, b: false, count: 2, want: 0},
				{a: true, b: false, count: 1, want: last},
				{a: true, b: true, count: 3, want: last},
				{a: false, b: true, count: 5, want: last},
				{a: false, b: false, count: 3, want: last},
				{a: false, b: true, count: 2, want: last},
				{a: false, b: true, count: 1, want: 0},
			},
		},
		{
			name: "two samples of a followed by both leaves selection unchanged",
			steps: []step{
				{a: true, b: false, count: 2, want: 0},
				{a: true, b: true, count: 3, want: 0},
				{a: false, b: false, count: 3, want: 0},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var p player
			var pixels effects.Strip
			for _, s := range tt.steps {
				for range s.count {
					p.render(&pixels, s.a, s.b)
					if p.index != s.want {
						t.Fatalf("selected effect %d, want %d", p.index, s.want)
					}
				}
			}
		})
	}
}

func TestPlayerFrameWraparound(t *testing.T) {
	t.Parallel()
	var pixels effects.Strip
	p := player{frame: math.MaxUint32}
	p.render(&pixels, false, false)
	if p.frame != 0 {
		t.Fatalf("frame after MaxUint32 = %d, want 0", p.frame)
	}
	p.render(&pixels, false, false)
	if p.frame != 1 {
		t.Fatalf("frame after wraparound = %d, want 1", p.frame)
	}
}

func TestPlaylist(t *testing.T) {
	t.Parallel()
	var p player
	var pixels, first effects.Strip
	effects.Comet(&first, 0)
	p.render(&pixels, false, false)
	if pixels != first {
		t.Fatal("expected the comet on power-up")
	}

	// Visit every effect in both directions, including both wraparounds.
	for _, step := range []int{1, -1} {
		for i := 1; i <= len(playlist); i++ {
			for range 3 {
				p.render(&pixels, step < 0, step > 0)
			}
			wantIndex := (len(playlist) + i*step) % len(playlist)
			var wantPixels effects.Strip
			playlist[wantIndex].draw(&wantPixels, 0)
			if p.index != wantIndex || pixels != wantPixels {
				t.Fatalf("expected a clean first frame of %s", playlist[wantIndex].name)
			}
			for range 3 {
				p.render(&pixels, false, false)
			}
		}
	}
}

func TestEffects(t *testing.T) {
	t.Parallel()
	for i, effect := range playlist {
		t.Run(effect.name, func(t *testing.T) {
			t.Parallel()
			p := player{index: i}
			var pixels, first effects.Strip
			var changed bool
			for frame := range 12 * effects.FPS {
				// Poison the shared buffer so sparse effects can't leave stale LEDs.
				for j := range pixels {
					pixels[j] = 0xffffffff
				}
				p.render(&pixels, false, false)
				if frame == 0 {
					first = pixels
				}
				changed = changed || pixels != first
				var total int
				for j, pixel := range pixels {
					if pixel&0xff != 0 {
						t.Fatalf("frame %d, LED %d has nonzero padding", frame, j)
					}
					total += int((pixel>>24)&0xff) + int((pixel>>16)&0xff) + int((pixel>>8)&0xff)
				}
				// Check the examples' brightness budget, not an electrical current measurement.
				if total == 0 || total > 12*len(pixels) {
					t.Fatalf("frame %d has unexpected total brightness %d", frame, total)
				}
			}
			if !changed {
				t.Fatal("effect never moved or changed colour")
			}
		})
	}
}

//nolint:paralleltest // testing.AllocsPerRun reads global MemStats and must not overlap concurrent tests
func TestRenderZeroAllocs(t *testing.T) {
	var pixels effects.Strip
	for i, effect := range playlist {
		p := player{index: i}
		allocs := testing.AllocsPerRun(100, func() {
			p.render(&pixels, false, false)
		})
		if allocs != 0 {
			t.Errorf("%s allocated %.1f times per frame, want 0", effect.name, allocs)
		}
	}
}

func FuzzEffects(f *testing.F) {
	for _, seed := range []uint32{
		0,
		1,
		effects.FPS,
		10 * effects.FPS,
		307_200,
		math.MaxUint32 - 1,
		math.MaxUint32,
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, frame uint32) {
		var pixels effects.Strip
		for _, effect := range playlist {
			clear(pixels[:])
			effect.draw(&pixels, frame)
			var total int
			for i, pixel := range pixels {
				if pixel&0xff != 0 {
					t.Fatalf("%s frame %d LED %d has nonzero padding %#08x", effect.name, frame, i, pixel)
				}
				total += int((pixel>>24)&0xff) + int((pixel>>16)&0xff) + int((pixel>>8)&0xff)
			}
			if total == 0 || total > 12*len(pixels) {
				t.Fatalf("%s frame %d has unexpected total brightness %d", effect.name, frame, total)
			}
		}
	})
}
