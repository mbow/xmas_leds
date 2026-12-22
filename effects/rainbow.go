package effects

// Compile-time check that hueCycleFrames / pixelCount == 25 / 4 exactly.
const (
	_ uint = hueCycleFrames*4 - 25*pixelCount
	_ uint = 25*pixelCount - hueCycleFrames*4
)

// Rainbow scrolls one complete spectrum along the strip.
func Rainbow(pixels *Strip, frame uint32) {
	offset := int(frame % hueCycleFrames)
	for i := range pixels {
		// hueCycleFrames / len(pixels) == 1200 / 192 == 25 / 4.
		phase := (i*25)>>2 + offset
		if phase >= hueCycleFrames {
			phase -= hueCycleFrames
		}
		pixels[i] = grb(phase, 10)
	}
}
