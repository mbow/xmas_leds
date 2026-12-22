package effects

const ballScale = 8 // eighths of a pixel

// Balls bounces three coloured lights at different speeds. Where they
// overlap, their red, green and blue channels mix.
func Balls(pixels *Strip, frame uint32) {
	const radius = 5 * ballScale
	red := ballPosition(frame, 2*FPS)
	green := ballPosition(frame+FPS/2, 3*FPS/2)
	blue := ballPosition(frame+FPS/4, 5*FPS/2)
	for i := range pixels {
		x := i * ballScale
		pixels[i] = rgb(
			glow(x-red, radius),
			glow(x-green, radius),
			glow(x-blue, radius),
		)
	}
}

// A parabolic arc slows near the top and speeds up towards the floor.
func ballPosition(frame, period uint32) int {
	const height = (pixelCount - 1) * ballScale
	t := frame % period
	return int(4 * height * t * (period - t) / (period * period))
}
