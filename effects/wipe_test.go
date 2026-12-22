package effects

import "testing"

func TestWipeSweepsSixColours(t *testing.T) {
	t.Parallel()
	const (
		duration   = 2 * FPS
		colourStep = hueCycleFrames / 6
	)
	var pixels Strip

	// Frame 0: LED 0 has new colour (red), remaining LEDs have previous colour (magenta).
	Wipe(&pixels, 0)
	red := grb(0, 8)
	magenta := grb(5*colourStep, 8)
	if pixels[0] != red {
		t.Fatalf("frame 0 LED 0 = %#08x, want red %#08x", pixels[0], red)
	}
	for i := 1; i < len(pixels); i++ {
		if pixels[i] != magenta {
			t.Fatalf("frame 0 LED %d = %#08x, want magenta %#08x", i, pixels[i], magenta)
		}
	}

	// Last frame of pass 0: entire strip is painted red.
	clear(pixels[:])
	Wipe(&pixels, duration-1)
	for i, pixel := range pixels {
		if pixel != red {
			t.Fatalf("end of pass 0 LED %d = %#08x, want red %#08x", i, pixel, red)
		}
	}

	// Start of pass 1: LED 0 turns yellow while rest remain red.
	yellow := grb(colourStep, 8)
	clear(pixels[:])
	Wipe(&pixels, duration)
	if pixels[0] != yellow || pixels[len(pixels)-1] != red {
		t.Fatalf("pass 1 start = (%#08x, %#08x), want (%#08x, %#08x)", pixels[0], pixels[len(pixels)-1], yellow, red)
	}

	// Full 6-pass cycle repeats seamlessly.
	var first, wrapped Strip
	Wipe(&first, 0)
	Wipe(&wrapped, 6*duration)
	if wrapped != first {
		t.Fatal("wipe did not repeat cleanly after 6 colour passes")
	}
}
