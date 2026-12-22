package effects

import "testing"

func TestRippleReachesBothEnds(t *testing.T) {
	t.Parallel()
	var pixels Strip
	var reachedEnd bool
	var firstPeak, laterPeak int
	for frame := range FPS {
		clear(pixels[:])
		Ripple(&pixels, uint32(frame))
		for i := range len(pixels) / 2 {
			if pixels[i] != pixels[len(pixels)-1-i] {
				t.Fatalf("ripple lost symmetry at frame %d, LED %d", frame, i)
			}
		}
		reachedEnd = reachedEnd || pixels[0] != 0
		if frame == 0 || frame == FPS/4 {
			// Track brightest LED in the second half (index >= 96) closest to the join.
			best := 96
			for i := 96; i < 96+32; i++ {
				if pixelBrightness(pixels[i]) > pixelBrightness(pixels[best]) {
					best = i
				}
			}
			if frame == 0 {
				firstPeak = best
			} else {
				laterPeak = best
			}
		}
	}
	if !reachedEnd {
		t.Fatal("ripple faded out before the last LED")
	}
	if laterPeak <= firstPeak {
		t.Fatalf("expected wave crest to move outward from join: frame 0 peak=%d, frame %d peak=%d", firstPeak, FPS/4, laterPeak)
	}
}
