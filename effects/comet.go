package effects

// PWM levels from leading edge to tail, padded for three-point interpolation.
var cometProfile = [...]uint8{0, 0, 12, 49, 97, 115, 98, 82, 66, 52, 40, 28, 20, 13, 7, 3, 1, 0, 0}

// Comet bounces a rainbow trail off both ends, starting with the whole tail visible.
func Comet(pixels *Strip, frame uint32) {
	const (
		unitsPerLED  = 32
		positionStep = 5  // 18.75 LEDs per second
		crestOffset  = 4  // profile samples ahead of the crest
		hueLagPerLED = 18 // frames of colour delay per LED behind the crest
		roundTrip    = 2 * len(pixels)
		track        = roundTrip * unitsPerLED
		half         = unitsPerLED / 2
		scale        = 2 * unitsPerLED * unitsPerLED
	)
	position := (12*unitsPerLED + int(frame%uint32(track))*positionStep) % track
	hue := int(frame % hueCycleFrames)
	head := (position + half) / unitsPerLED
	offset := position - head*unitsPerLED

	// Quadratic B-spline weights keep the fade continuous between LEDs.
	front := (half - offset) * (half - offset)
	back := (half + offset) * (half + offset)
	centre := scale - front - back
	for i := range len(cometProfile) - 2 {
		weighted := front*int(cometProfile[i]) + centre*int(cometProfile[i+1]) + back*int(cometProfile[i+2])
		level := (weighted + scale/2) / scale
		distance := max(0, (i-crestOffset)*unitsPerLED+offset)
		lag := (distance*hueLagPerLED + half) / unitsPerLED
		phase := (hue + hueCycleFrames - lag) % hueCycleFrames

		// Reflect each sample independently. At most two overlap, so
		// 2 × 115 fits in each byte without carrying into another colour.
		index := (head + crestOffset - i + roundTrip) % roundTrip
		index = min(index, roundTrip-1-index)
		pixels[index] += grb(phase, level)
	}
}
