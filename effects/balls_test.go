package effects

import "testing"

func TestBallsCycleAndMixing(t *testing.T) {
	t.Parallel()
	const fullCycle = 30 * FPS // LCM(240, 180, 300) = 3600 frames
	var pixels, first Strip
	Balls(&first, 0)

	var redLow, redHigh, greenLow, greenHigh, blueLow, blueHigh, mixed bool
	for frame := range fullCycle {
		clear(pixels[:])
		Balls(&pixels, uint32(frame))
		for i, pixel := range pixels {
			red, green, blue := pixelChannels(pixel)
			if i == 0 {
				redLow = redLow || red > 0
				greenLow = greenLow || green > 0
				blueLow = blueLow || blue > 0
			}
			if i == len(pixels)-1 {
				redHigh = redHigh || red > 0
				greenHigh = greenHigh || green > 0
				blueHigh = blueHigh || blue > 0
			}
			channelsLit := 0
			if red > 0 {
				channelsLit++
			}
			if green > 0 {
				channelsLit++
			}
			if blue > 0 {
				channelsLit++
			}
			mixed = mixed || channelsLit >= 2
		}
	}

	if !redLow || !redHigh || !greenLow || !greenHigh || !blueLow || !blueHigh {
		t.Fatalf("expected all three balls to reach both ends: R=(%t,%t) G=(%t,%t) B=(%t,%t)",
			redLow, redHigh, greenLow, greenHigh, blueLow, blueHigh)
	}
	if !mixed {
		t.Fatal("expected balls to overlap and mix RGB channels during the cycle")
	}

	clear(pixels[:])
	Balls(&pixels, fullCycle)
	if pixels != first {
		t.Fatal("balls did not repeat cleanly after full 3,600-frame joint cycle")
	}
}
