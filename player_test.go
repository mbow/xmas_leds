package main

import (
	"testing"

	"xmas_leds/effects"
)

func TestButtonNavigation(t *testing.T) {
	t.Parallel()
	var p player
	var pixels effects.Strip
	check := func(a, b bool, want int) {
		t.Helper()
		p.render(&pixels, a, b)
		if p.index != want {
			t.Fatalf("selected effect %d, want %d", p.index, want)
		}
	}
	check(false, false, 0)
	// Contact bounce, then a long press. Only one step should register.
	check(true, false, 0)
	check(false, false, 0)
	check(true, false, 0)
	check(true, false, 0)
	last := len(playlist) - 1
	for range effects.FPS {
		check(true, false, last)
	}
	check(false, false, last)
	check(true, false, last)
	for range 3 {
		check(false, false, last)
	}

	// Releasing two buttons at different times must not select an effect.
	for range 5 {
		check(true, true, last)
	}
	for range 5 {
		check(false, true, last)
	}
	for range 3 {
		check(false, false, last)
	}
	check(false, true, last)
	check(false, true, last)
	check(false, true, 0)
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
			want := (len(playlist) + i*step) % len(playlist)
			var expected effects.Strip
			playlist[want].draw(&expected, 0)
			if p.index != want || pixels != expected {
				t.Fatalf("expected a clean first frame of %s", playlist[want].name)
			}
			for range 3 {
				p.render(&pixels, false, false)
			}
		}
	}
}

func TestEffects(t *testing.T) {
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
					if byte(pixel) != 0 {
						t.Fatalf("frame %d, LED %d has nonzero padding", frame, j)
					}
					total += int(byte(pixel>>24)) + int(byte(pixel>>16)) + int(byte(pixel>>8))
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
