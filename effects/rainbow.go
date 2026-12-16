package effects

// Rainbow scrolls one complete spectrum along the strip.
func Rainbow(pixels *Strip, frame uint32) {
	offset := int(frame % hueCycleFrames)
	for i := range pixels {
		phase := (i*hueCycleFrames/len(pixels) + offset) % hueCycleFrames
		pixels[i] = grb(phase, 10)
	}
}
