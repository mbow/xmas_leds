package effects

import (
	"math"
	"testing"
)

func TestFireHotEndGradient(t *testing.T) {
	t.Parallel()
	var pixels Strip
	var hotSum, coolSum int
	for frame := range 2 * FPS {
		clear(pixels[:])
		Fire(&pixels, uint32(frame))
		for i, pixel := range pixels {
			red, _, blue := pixelChannels(pixel)
			if blue > red {
				t.Fatalf("frame %d LED %d expected warm flame (R >= B), got R=%d B=%d", frame, i, red, blue)
			}
			b := pixelBrightness(pixel)
			if i < 32 {
				hotSum += b
			} else if i >= len(pixels)-32 {
				coolSum += b
			}
		}
	}
	if hotSum <= coolSum*3 {
		t.Fatalf("expected hot end (%d) to be much brighter than cool end (%d)", hotSum, coolSum)
	}

	// Verify uint32 wraparound boundary remains valid and non-dark.
	clear(pixels[:])
	Fire(&pixels, math.MaxUint32)
	if pixelBrightness(pixels[0]) == 0 {
		t.Fatal("expected hot end LED 0 to remain lit at MaxUint32")
	}
}
