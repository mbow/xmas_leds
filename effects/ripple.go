package effects

// Ripple sends matching waves outwards from the join between the strips.
func Ripple(pixels *Strip, frame uint32) {
	const spacing = 64 // half-pixels between crests
	offset := int(frame%FPS) * spacing / FPS
	hue := int(frame % hueCycleFrames)
	for i := range len(pixels) / 2 {
		distance := len(pixels) - 1 - 2*i
		wave := (distance+spacing+spacing/2-offset)%spacing - spacing/2
		// Fade to a fifth of the peak by the time the wave reaches the ends.
		strength := 100 - 80*distance/len(pixels)
		level := glow(wave, 12) * strength / 100
		if level == 0 {
			continue
		}
		phase := (hue + hueCycleFrames - 2*distance) % hueCycleFrames
		colour := grb(phase, level)
		pixels[i] = colour
		pixels[len(pixels)-1-i] = colour
	}
}
