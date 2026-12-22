package effects

import "testing"

func TestTwinklePatchesAndStarTemperature(t *testing.T) {
	t.Parallel()
	var pixels Strip
	var sawWarm, sawCool bool
	positions := make(map[int]struct{})

	for frame := range 4 * FPS {
		clear(pixels[:])
		Twinkle(&pixels, uint32(frame))
		var litCount int
		for i, pixel := range pixels {
			if pixel == 0 {
				continue
			}
			litCount++
			positions[i] = struct{}{}
			red, _, blue := pixelChannels(pixel)
			sawWarm = sawWarm || red > blue
			sawCool = sawCool || blue > red
		}
		if litCount == 0 || litCount > len(pixels)/12 {
			t.Fatalf("frame %d lit %d stars, want 1..%d", frame, litCount, len(pixels)/12)
		}
	}
	if !sawWarm || !sawCool {
		t.Fatalf("expected both warm (%t) and cool (%t) stars", sawWarm, sawCool)
	}
	if len(positions) <= len(pixels)/12 {
		t.Fatalf("expected stars to move to new positions over time, only saw %d unique LEDs", len(positions))
	}
}
