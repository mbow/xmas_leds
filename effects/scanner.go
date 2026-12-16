package effects

// Scanner sweeps a red beam from end to end and back in four seconds.
func Scanner(pixels *Strip, frame uint32) {
	const (
		trip  = 4 * FPS
		scale = 8 // eighths of a pixel
	)
	t := int(frame % trip)
	position := min(t, trip-t) * (len(pixels) - 1) * scale / (trip / 2)
	for i := range pixels {
		pixels[i] = rgb(glow(i*scale-position, 14*scale), 0, 0)
	}
}
