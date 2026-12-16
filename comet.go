package main

const (
	fps            = 120
	hueCycleFrames = 10 * fps
	unitsPerLED    = 32
	positionStep   = 5  // units per frame: 18.75 LEDs per second
	crestOffset    = 4  // profile samples ahead of the crest
	hueLagPerLED   = 18 // frames of colour delay per LED behind the crest
)

var (
	pixels   [192]uint32
	position = 12 * unitsPerLED // start with the whole tail visible
	hue      int
)

// PWM levels from leading edge to tail, padded for three-point interpolation.
var profile = [...]int{0, 0, 12, 49, 97, 115, 98, 82, 66, 52, 40, 28, 20, 13, 7, 3, 1, 0, 0}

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

func animate() {
	clear(pixels[:])
	const roundTrip = 2 * len(pixels)
	head := (position + unitsPerLED/2) / unitsPerLED
	offset := position - head*unitsPerLED

	// Quadratic B-spline weights keep the fade continuous between LEDs.
	const scale = 2 * unitsPerLED * unitsPerLED
	front := (unitsPerLED/2 - offset) * (unitsPerLED/2 - offset)
	back := (unitsPerLED/2 + offset) * (unitsPerLED/2 + offset)
	centre := scale - front - back
	for i := range len(profile) - 2 {
		level := (front*profile[i] + centre*profile[i+1] + back*profile[i+2] + scale/2) / scale
		distance := max(0, (i-crestOffset)*unitsPerLED+offset)
		lag := (distance*hueLagPerLED + unitsPerLED/2) / unitsPerLED
		phase := (hue + hueCycleFrames - lag) % hueCycleFrames

		// Reflect each sample independently. At most two overlap, so
		// 2 × 115 fits in each byte without carrying into another colour.
		index := (head + crestOffset - i + roundTrip) % roundTrip
		index = min(index, roundTrip-1-index)
		pixels[index] += grb(phase, level)
	}
	position = (position + positionStep) % (roundTrip * unitsPerLED)
	hue = (hue + 1) % hueCycleFrames
}
