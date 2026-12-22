package effects

import "testing"

func TestRainbowFullSpectrumAndCycle(t *testing.T) {
	t.Parallel()
	var pixels, first Strip
	Rainbow(&first, 0)

	var sawRed, sawGreen, sawBlue bool
	for i, pixel := range first {
		if pixelBrightness(pixel) != 10 {
			t.Fatalf("frame 0 LED %d brightness = %d, want 10", i, pixelBrightness(pixel))
		}
		red, green, blue := pixelChannels(pixel)
		sawRed = sawRed || red > 0
		sawGreen = sawGreen || green > 0
		sawBlue = sawBlue || blue > 0
	}
	if !sawRed || !sawGreen || !sawBlue {
		t.Fatalf("expected full RGB spectrum on frame 0: R=%t G=%t B=%t", sawRed, sawGreen, sawBlue)
	}

	Rainbow(&pixels, hueCycleFrames/12)
	if pixels == first {
		t.Fatal("expected rainbow to scroll across frames")
	}

	clear(pixels[:])
	Rainbow(&pixels, hueCycleFrames)
	if pixels != first {
		t.Fatal("rainbow did not repeat cleanly after hueCycleFrames")
	}
}
