package effects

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
