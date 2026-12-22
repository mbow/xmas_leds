package effects

import "testing"

func TestScannerRedSweepEnds(t *testing.T) {
	t.Parallel()
	const trip = 4 * FPS
	var pixels, first Strip
	Scanner(&first, 0)

	peakAt := func(frame uint32) int {
		clear(pixels[:])
		Scanner(&pixels, frame)
		bestIdx := 0
		bestRed := -1
		for i, pixel := range pixels {
			red, green, blue := pixelChannels(pixel)
			if green != 0 || blue != 0 {
				t.Fatalf("frame %d LED %d expected pure red beam, got G=%d B=%d", frame, i, green, blue)
			}
			if red > bestRed {
				bestRed = red
				bestIdx = i
			}
		}
		if bestRed != 100 {
			t.Fatalf("frame %d peak red = %d, want 100", frame, bestRed)
		}
		return bestIdx
	}

	if got := peakAt(0); got != 0 {
		t.Fatalf("frame 0 peak LED = %d, want 0", got)
	}
	if got := peakAt(trip / 2); got != len(pixels)-1 {
		t.Fatalf("midpoint peak LED = %d, want %d", got, len(pixels)-1)
	}

	clear(pixels[:])
	Scanner(&pixels, trip)
	if pixels != first {
		t.Fatal("scanner did not return to start after 4 seconds")
	}
}
