package effects

import "testing"

func TestBreathingBlueCycle(t *testing.T) {
	t.Parallel()
	const fullCycle = 4 * FPS
	var pixels, first Strip
	Breathing(&first, 0)

	totalAt := func(frame uint32) int {
		clear(pixels[:])
		Breathing(&pixels, frame)
		var total int
		for i, pixel := range pixels {
			red, green, blue := pixelChannels(pixel)
			if red != 0 {
				t.Fatalf("frame %d LED %d has nonzero red channel %d", frame, i, red)
			}
			if blue < 1 || blue <= green {
				t.Fatalf("frame %d LED %d not blue-dominant: G=%d B=%d", frame, i, green, blue)
			}
			total += green + blue
		}
		return total
	}

	trough := totalAt(0)
	midRise := totalAt(FPS)
	peak := totalAt(2 * FPS)
	midFall := totalAt(3 * FPS)

	if trough >= midRise || midRise >= peak {
		t.Fatalf("expected monotonic brighten to midpoint: trough=%d midRise=%d peak=%d", trough, midRise, peak)
	}
	if midRise != midFall {
		t.Fatalf("expected symmetric breathing curve: rise=%d fall=%d", midRise, midFall)
	}

	clear(pixels[:])
	Breathing(&pixels, fullCycle)
	if pixels != first {
		t.Fatal("breathing did not repeat cleanly after 4 seconds")
	}
}
