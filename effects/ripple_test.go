package effects

import "testing"

func TestRippleReachesBothEnds(t *testing.T) {
	t.Parallel()
	var pixels Strip
	var reachedEnd bool
	for frame := range FPS {
		Ripple(&pixels, uint32(frame))
		for i := range len(pixels) / 2 {
			if pixels[i] != pixels[len(pixels)-1-i] {
				t.Fatalf("ripple lost symmetry at frame %d, LED %d", frame, i)
			}
		}
		reachedEnd = reachedEnd || pixels[0] != 0
	}
	if !reachedEnd {
		t.Fatal("ripple faded out before the last LED")
	}
}
