package effects

import "testing"

func pixelChannels(pixel uint32) (red, green, blue int) {
	return int((pixel >> 16) & 0xff), int((pixel >> 24) & 0xff), int((pixel >> 8) & 0xff)
}

func pixelBrightness(pixel uint32) int {
	red, green, blue := pixelChannels(pixel)
	return red + green + blue
}

func TestRGB(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name             string
		red, green, blue int
		want             uint32
	}{
		{name: "black", red: 0, green: 0, blue: 0, want: 0x00000000},
		{name: "red", red: 0x12, green: 0, blue: 0, want: 0x00120000},
		{name: "green", red: 0, green: 0x34, blue: 0, want: 0x34000000},
		{name: "blue", red: 0, green: 0, blue: 0x56, want: 0x00005600},
		{name: "mixed grb order", red: 0x11, green: 0x22, blue: 0x33, want: 0x22113300},
		{name: "white", red: 255, green: 255, blue: 255, want: 0xffffff00},
		{name: "clamps negative channels", red: -10, green: -1, blue: -255, want: 0x00000000},
		{name: "clamps overflowing channels", red: 256, green: 1000, blue: 300, want: 0xffffff00},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := rgb(tt.red, tt.green, tt.blue); got != tt.want {
				t.Fatalf("rgb(%d, %d, %d) = %#08x, want %#08x", tt.red, tt.green, tt.blue, got, tt.want)
			}
		})
	}
}

func TestAbs(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		input int
		want  int
	}{
		{name: "negative", input: -42, want: 42},
		{name: "zero", input: 0, want: 0},
		{name: "positive", input: 42, want: 42},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := abs(tt.input); got != tt.want {
				t.Fatalf("abs(%d) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}

func TestGlow(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		distance int
		radius   int
		want     int
	}{
		{name: "centre", distance: 0, radius: 10, want: 100},
		{name: "halfway positive", distance: 5, radius: 10, want: 25},
		{name: "halfway negative", distance: -5, radius: 10, want: 25},
		{name: "at radius", distance: 10, radius: 10, want: 0},
		{name: "beyond radius", distance: 25, radius: 10, want: 0},
		{name: "zero radius", distance: 0, radius: 0, want: 0},
		{name: "negative radius", distance: 0, radius: -5, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := glow(tt.distance, tt.radius); got != tt.want {
				t.Fatalf("glow(%d, %d) = %d, want %d", tt.distance, tt.radius, got, tt.want)
			}
		})
	}
}

func TestNoise(t *testing.T) {
	t.Parallel()
	seen := make(map[uint32]struct{}, 64)
	for i := range uint32(64) {
		first := noise(i)
		if second := noise(i); first != second {
			t.Fatalf("noise(%d) is not deterministic: %#08x vs %#08x", i, first, second)
		}
		seen[first] = struct{}{}
	}
	if len(seen) != 64 {
		t.Fatalf("expected 64 distinct noise outputs, got %d", len(seen))
	}
}

func TestGRBColours(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		phase int
		level int
		want  uint32
	}{
		{name: "red", phase: 0, level: 100, want: 0x00640000},
		{name: "yellow", phase: 200, level: 100, want: 0x32320000},
		{name: "green", phase: 400, level: 100, want: 0x64000000},
		{name: "cyan", phase: 600, level: 100, want: 0x32003200},
		{name: "blue", phase: 800, level: 100, want: 0x00006400},
		{name: "magenta", phase: 1000, level: 100, want: 0x00323200},
		{name: "negative phase wraps", phase: -200, level: 100, want: 0x00323200},
		{name: "negative full cycle wraps to zero", phase: -hueCycleFrames, level: 100, want: 0x00640000},
		{name: "phase above cycle wraps", phase: hueCycleFrames + 200, level: 100, want: 0x32320000},
		{name: "negative level clamps to zero", phase: 200, level: -10, want: 0x00000000},
		{name: "level above 255 clamps", phase: 0, level: 300, want: 0x00ff0000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := grb(tt.phase, tt.level); got != tt.want {
				t.Fatalf("grb(%d, %d) = %#08x, want %#08x", tt.phase, tt.level, got, tt.want)
			}
		})
	}
}

func TestGRBPreservesBrightness(t *testing.T) {
	t.Parallel()
	for level := range 256 {
		for phase := range hueCycleFrames {
			pixel := grb(phase, level)
			if pixelBrightness(pixel) != level || pixel&0xff != 0 {
				t.Fatalf("grb(%d, %d) = %#08x: brightness or padding changed", phase, level, pixel)
			}
		}
	}
}
