package effects

// Fire carries broad flames and smaller flickers away from the hot end.
func Fire(pixels *Strip, frame uint32) {
	for i := range pixels {
		flame := fireNoise(frame*7 - uint32(i)*16)
		spark := fireNoise(frame*23 - uint32(i)*64)
		heat := (2*flame+spark)/3 + 100 - 280*i/len(pixels)
		red := min(14, max(0, heat/15))
		green := max(0, (heat-150)/22)
		blue := max(0, (heat-270)/40)
		pixels[i] = rgb(red, green, blue)
	}
}

// Interpolate between random values at consecutive points, 256 ticks apart.
func fireNoise(t uint32) int {
	cell, fraction := t>>8, int(t&255)
	a := int(noise(cell) >> 24)
	b := int(noise((cell+1)&0xffffff) >> 24)
	return (a*(256-fraction) + b*fraction) / 256
}
