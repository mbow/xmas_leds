package effects

import (
	"fmt"
	"testing"
)

func TestCometCycle(t *testing.T) {
	t.Parallel()
	const fullCycle = 307_200
	var pixels, firstFrame Strip
	Comet(&firstFrame, 0)

	if testing.Short() {
		boundaryFrames := []uint32{0, 1, 120, 6144, 12_288, fullCycle - 1}
		for _, frame := range boundaryFrames {
			clear(pixels[:])
			Comet(&pixels, frame)
			var lit bool
			for i, pixel := range pixels {
				if pixelBrightness(pixel) > 230 || pixel&0xff != 0 {
					t.Fatalf("frame %d, LED %d: invalid pixel %#08x", frame, i, pixel)
				}
				lit = lit || pixel != 0
			}
			if !lit {
				t.Fatalf("frame %d: comet disappeared", frame)
			}
		}
		clear(pixels[:])
		Comet(&pixels, fullCycle)
		if pixels != firstFrame {
			t.Fatal("first frame changed after a complete cycle")
		}
		return
	}

	// Position repeats every 12,288 frames; hue every 1,200.
	// Exercise their full joint cycle, including both strip ends and the join.
	var visited [len(pixels)]bool
	var coloursSeen uint32
	for frame := range fullCycle {
		clear(pixels[:])
		Comet(&pixels, uint32(frame))
		var lit bool
		for i, pixel := range pixels {
			if pixelBrightness(pixel) > 230 || pixel&0xff != 0 {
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
		if (coloursSeen>>(8*(i+1)))&0xff == 0 {
			t.Fatalf("%s never appeared during the cycle", colour)
		}
	}
	clear(pixels[:])
	Comet(&pixels, fullCycle)
	if pixels != firstFrame {
		t.Fatal("first frame changed after a complete cycle")
	}
}

func ExampleComet() {
	var pixels Strip
	Comet(&pixels, 0)
	var lit int
	for _, pixel := range pixels {
		if pixel != 0 {
			lit++
		}
	}
	fmt.Printf("lit=%d lowByteZero=%t\n", lit, pixels[12]&0xff == 0)
	// Output: lit=16 lowByteZero=true
}
