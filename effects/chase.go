package effects

// Chase advances rows of warm marquee lights in three steps.
func Chase(pixels *Strip, frame uint32) {
	const step = FPS / 8
	for i := int(frame / step % 3); i < len(pixels); i += 3 {
		pixels[i] = rgb(15, 10, 4)
	}
}
