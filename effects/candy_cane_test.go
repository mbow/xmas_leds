package effects

import "testing"

func TestCandyCaneStripesAndConstantDrive(t *testing.T) {
	t.Parallel()
	const fullCycle = 2 * FPS
	var pixels, first Strip
	CandyCane(&first, 0)

	var sawPureRed, sawWhiteStripe bool
	for frame := range fullCycle {
		clear(pixels[:])
		CandyCane(&pixels, uint32(frame))
		for i, pixel := range pixels {
			red, green, blue := pixelChannels(pixel)
			if green != blue {
				t.Fatalf("frame %d LED %d expected green == blue, got G=%d B=%d", frame, i, green, blue)
			}
			if red+green+blue != 12 {
				t.Fatalf("frame %d LED %d brightness = %d, want constant 12", frame, i, red+green+blue)
			}
			sawPureRed = sawPureRed || (red == 12 && green == 0)
			sawWhiteStripe = sawWhiteStripe || (red == 4 && green == 4)
		}
	}
	if !sawPureRed || !sawWhiteStripe {
		t.Fatalf("expected both pure red (%t) and white stripe (%t) pixels", sawPureRed, sawWhiteStripe)
	}

	clear(pixels[:])
	CandyCane(&pixels, fullCycle)
	if pixels != first {
		t.Fatal("candy cane did not repeat cleanly after 2 seconds")
	}
}
