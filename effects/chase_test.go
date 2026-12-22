package effects

import "testing"

func TestChaseThreeStepProgression(t *testing.T) {
	t.Parallel()
	const step = FPS / 8
	wantLit := rgb(15, 10, 4)
	var pixels Strip

	for phase := range 3 {
		clear(pixels[:])
		Chase(&pixels, uint32(phase*step))
		var litCount int
		for i, pixel := range pixels {
			if i%3 == phase {
				if pixel != wantLit {
					t.Fatalf("phase %d LED %d = %#08x, want %#08x", phase, i, pixel, wantLit)
				}
				litCount++
			} else if pixel != 0 {
				t.Fatalf("phase %d LED %d = %#08x, want dark", phase, i, pixel)
			}
		}
		if litCount != len(pixels)/3 {
			t.Fatalf("phase %d lit %d LEDs, want %d", phase, litCount, len(pixels)/3)
		}
	}
}
