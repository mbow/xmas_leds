// Package effects renders one frame at a time into a shared, cleared strip.
package effects

const (
	// FPS is the target refresh rate for every effect.
	FPS            = 120
	pixelCount     = 192
	hueCycleFrames = 10 * FPS
)

// Strip holds the 24-bit GRB words read by DMA, with a zero low byte.
type Strip [pixelCount]uint32

// rgb accepts channel values from 0 to 255.
func rgb(red, green, blue int) uint32 {
	return uint32(green)<<24 | uint32(red)<<16 | uint32(blue)<<8
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// glow falls from 100 at the centre to zero at the given radius.
func glow(distance, radius int) int {
	remaining := max(0, radius-abs(distance))
	return 100 * remaining * remaining / (radius * radius)
}

// Mix an integer into repeatable pseudo-random bits without maintaining RNG state.
func noise(x uint32) uint32 {
	x ^= x >> 16
	x *= 0x7feb352d
	x ^= x >> 15
	x *= 0x846ca68b
	return x ^ (x >> 16)
}

// Crossfade between primaries at constant total drive. PIO shifts the top
// 24 bits of each word, green first, then red and blue.
// phase is a frame within hueCycleFrames.
func grb(phase, level int) uint32 {
	const sector = hueCycleFrames / 3
	t := float32(phase%sector) / sector
	up := uint32(float32(level)*t*t*(3-2*t) + 0.5)
	down := uint32(level) - up
	switch phase / sector {
	case 0: // red to green
		return up<<24 | down<<16
	case 1: // green to blue
		return down<<24 | up<<8
	default: // blue to red
		return up<<16 | down<<8
	}
}
