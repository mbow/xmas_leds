package effects

// CandyCane scrolls alternating peppermint stripes with soft edges.
func CandyCane(pixels *Strip, frame uint32) {
	const period = 24
	offset := int(frame%(2*FPS)) * period / (2 * FPS)
	for i := range pixels {
		x := (i + offset) % period
		white := min(4, max(0, min(x, period-x)-4))
		pixels[i] = rgb(12-2*white, white, white)
	}
}
