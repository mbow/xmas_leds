package main

import "testing"

func TestGRBColours(t *testing.T) {
	tests := []struct {
		name  string
		phase int
		want  uint32
	}{
		{name: "red", phase: 0, want: 0x00640000},
		{name: "yellow", phase: 200, want: 0x32320000},
		{name: "green", phase: 400, want: 0x64000000},
		{name: "cyan", phase: 600, want: 0x32003200},
		{name: "blue", phase: 800, want: 0x00006400},
		{name: "magenta", phase: 1000, want: 0x00323200},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := grb(tt.phase, 100); got != tt.want {
				t.Fatalf("grb(%d, 100) = %#08x, want %#08x", tt.phase, got, tt.want)
			}
		})
	}
}

func TestGRBPreservesBrightness(t *testing.T) {
	for level := range 116 {
		for phase := range hueCycleFrames {
			pixel := grb(phase, level)
			total := int(byte(pixel>>24)) + int(byte(pixel>>16)) + int(byte(pixel>>8))
			if total != level || byte(pixel) != 0 {
				t.Fatalf("grb(%d, %d) = %#08x: brightness or padding changed", phase, level, pixel)
			}
		}
	}
}

func TestAnimateCycle(t *testing.T) {
	savedPixels, savedPosition, savedHue := pixels, position, hue
	t.Cleanup(func() {
		pixels, position, hue = savedPixels, savedPosition, savedHue
	})
	position, hue = 12*unitsPerLED, 0
	// Start with a dirty buffer to check that rendering clears old pixels.
	for i := range pixels {
		pixels[i] = 0xffffffff
	}
	// Position repeats every 12,288 frames; hue every 1,200.
	// Exercise their full joint cycle, including both strip ends and the join.
	var firstFrame [len(pixels)]uint32
	var visited [len(pixels)]bool
	var coloursSeen uint32
	for frame := range 307_200 {
		animate()
		if frame == 0 {
			firstFrame = pixels
		}
		lit := false
		for i, pixel := range pixels {
			total := int(byte(pixel>>24)) + int(byte(pixel>>16)) + int(byte(pixel>>8))
			if total > 230 || byte(pixel) != 0 {
				t.Fatalf("frame %d, LED %d: invalid pixel %#08x", frame, i, pixel)
			}
			lit = lit || pixel != 0
			visited[i] = visited[i] || pixel != 0
			coloursSeen |= pixel
		}
		if !lit {
			t.Fatalf("frame %d: comet disappeared", frame)
		}
	}
	for i, seen := range visited {
		if !seen {
			t.Fatalf("comet never reached LED %d", i)
		}
	}
	for i, colour := range []string{"blue", "red", "green"} {
		if byte(coloursSeen>>(8*(i+1))) == 0 {
			t.Fatalf("%s never appeared during the cycle", colour)
		}
	}
	if position != 12*unitsPerLED || hue != 0 {
		t.Fatalf("cycle did not repeat: position=%d, hue=%d", position, hue)
	}
	animate()
	if pixels != firstFrame {
		t.Fatal("first frame changed after a complete cycle")
	}
}
