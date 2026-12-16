package main

const (
	fps   = 120
	cycle = 10 * fps
	unit  = 32 // position units per LED
)

var (
	pixels   [192]uint32
	position = 12 * unit // start with the whole tail visible
	hue      int
)

// PWM levels from leading edge to tail, padded for three-point interpolation.
var profile = [...]int{0, 0, 12, 49, 97, 115, 98, 82, 66, 52, 40, 28, 20, 13, 7, 3, 1, 0, 0}

// Crossfade between primaries at constant total drive. PIO shifts the top
// 24 bits of each word, green first, then red and blue.
func grb(phase, level int) uint32 {
	const sector = cycle / 3
	t := float32(phase%sector) / sector
	up := uint32(float32(level)*t*t*(3-2*t) + 0.5)
	down := uint32(level) - up
	switch phase / sector {
	case 0:
		return up<<24 | down<<16
	case 1:
		return down<<24 | up<<8
	default:
		return up<<16 | down<<8
	}
}

func animate() {
	clear(pixels[:])
	const trip = 2 * len(pixels)
	head := (position + unit/2) / unit
	offset := position - head*unit

	// Quadratic B-spline weights keep the fade continuous between LEDs.
	const scale = 2 * unit * unit
	front := (unit/2 - offset) * (unit/2 - offset)
	back := (unit/2 + offset) * (unit/2 + offset)
	centre := scale - front - back
	for i := 0; i < len(profile)-2; i++ {
		level := (front*profile[i] + centre*profile[i+1] + back*profile[i+2] + scale/2) / scale
		// Four samples precede the crest. The tail lags by 18 frames per LED.
		distance := max(0, (i-4)*unit+offset)
		phase := (hue + cycle - (distance*18+unit/2)/unit) % cycle

		// Reflect each sample independently. At most two overlap, so
		// 2 × 115 fits in each byte without carrying into another colour.
		index := (head + 4 - i + trip) % trip
		index = min(index, trip-1-index)
		pixels[index] += grb(phase, level)
	}
	position = (position + 5) % (trip * unit) // 18.75 LEDs per second
	hue = (hue + 1) % cycle
}
