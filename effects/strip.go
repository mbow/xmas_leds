// Package effects renders one frame at a time into a shared, cleared 192-LED strip.
//
// Callers must pass a non-nil, zeroed *Strip and increment frame at FPS (120 fps).
// Every effect is pure, stateless, non-blocking, and allocation-free so the
// firmware runs cleanly under TinyGo with -gc=none and -scheduler=none.
// Each Strip element holds a 24-bit GRB pixel in its top three bytes (0xGGRRBB00).
package effects

const (
	// FPS is the target refresh rate for every effect.
	FPS            = 120
	pixelCount     = 192
	hueCycleFrames = 10 * FPS
)

// Strip holds 192 24-bit GRB words read by DMA, with a zero low byte.
type Strip [pixelCount]uint32

func clampByte(v int) uint32 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint32(v)
}

// rgb packs red, green and blue channel values (clamped to 0..255) into 0xGGRRBB00.
func rgb(red, green, blue int) uint32 {
	return clampByte(green)<<24 | clampByte(red)<<16 | clampByte(blue)<<8
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// glow falls from 100 at the centre to zero at the given radius.
func glow(distance, radius int) int {
	if radius <= 0 {
		return 0
	}
	remaining := radius - abs(distance)
	if remaining <= 0 {
		return 0
	}
	return 100 * remaining * remaining / (radius * radius)
}

// noise mixes an integer into repeatable pseudo-random bits without maintaining RNG state.
func noise(x uint32) uint32 {
	x ^= x >> 16
	x *= 0x7feb352d
	x ^= x >> 15
	x *= 0x846ca68b
	return x ^ (x >> 16)
}

// grb crossfades between primaries at constant total drive. PIO shifts the top
// 24 bits of each word, green first, then red and blue. phase wraps modulo
// hueCycleFrames and level is clamped to 0..255.
func grb(phase, level int) uint32 {
	const (
		sector = hueCycleFrames / 3
		// Exact smoothstep: s^2 * (3*sector - 2*s) / sector^3.
		// For sector = 400, sector^3 = 64_000_000 = 2 * 31_250 * 1024; dividing
		// by 2 and shifting right by 10 keeps lvl*weight within uint32 without
		// pulling software float32 routines into the RP2040 binary.
		denom = (sector * sector * sector) / (2 * 1024)
	)
	lvl := clampByte(level)
	if lvl == 0 {
		return 0
	}
	var p uint32
	switch {
	case phase >= 0 && phase < hueCycleFrames:
		p = uint32(phase)
	case phase >= hueCycleFrames:
		p = uint32(phase % hueCycleFrames)
	default:
		if rem := -(phase % hueCycleFrames); rem > 0 {
			p = hueCycleFrames - uint32(rem)
		}
	}
	var step, s uint32
	switch {
	case p < sector:
		step, s = 0, p
	case p < 2*sector:
		step, s = 1, p-sector
	default:
		step, s = 2, p-2*sector
	}
	weight := (s*s*(3*sector/2-s) + 512) >> 10
	up := (lvl*weight + denom/2) / denom
	down := lvl - up
	switch step {
	case 0: // red to green
		return up<<24 | down<<16
	case 1: // green to blue
		return down<<24 | up<<8
	default: // blue to red
		return up<<16 | down<<8
	}
}
