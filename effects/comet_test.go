package effects

import "testing"

func TestCometCycle(t *testing.T) {
	t.Parallel()
	var pixels Strip
	// Position repeats every 12,288 frames; hue every 1,200.
	// Exercise their full joint cycle, including both strip ends and the join.
	var firstFrame Strip
	var visited [len(pixels)]bool
	var coloursSeen uint32
	for frame := range 307_200 {
		clear(pixels[:])
		Comet(&pixels, uint32(frame))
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
	clear(pixels[:])
	Comet(&pixels, 307_200)
	if pixels != firstFrame {
		t.Fatal("first frame changed after a complete cycle")
	}
}
