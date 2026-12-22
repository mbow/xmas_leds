package effects

// Wipe paints over the previous colour, one LED at a time.
func Wipe(pixels *Strip, frame uint32) {
	const (
		duration   = 2 * FPS
		colourStep = hueCycleFrames / 6
	)
	pass := int(frame/duration) % 6
	front := 1 + int(frame%duration)*len(pixels)/duration
	oldColour := grb((pass+5)%6*colourStep, 8)
	newColour := grb(pass*colourStep, 8)
	for i := range front {
		pixels[i] = newColour
	}
	for i := front; i < len(pixels); i++ {
		pixels[i] = oldColour
	}
}
