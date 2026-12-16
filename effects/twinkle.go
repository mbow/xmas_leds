package effects

// Twinkle lights a new star in each patch of sky as its predecessor fades.
func Twinkle(pixels *Strip, frame uint32) {
	const (
		width  = 12
		period = 2 * FPS
	)
	for start := 0; start < len(pixels); start += width {
		seed := noise(uint32(start + 1))
		t := frame + seed%period
		star := noise(seed + t/period)
		span := min(width, len(pixels)-start)
		index := start + int(star%uint32(span))
		light := glow(int(t%period)-period/2, period/2)
		if star&0x100 != 0 {
			pixels[index] = rgb(light/2, light/3, light/6)
		} else {
			pixels[index] = rgb(light/4, light/3, light/2)
		}
	}
}
