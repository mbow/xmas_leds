package effects

// Breathing slowly pulses the whole strip through shades of blue.
func Breathing(pixels *Strip, frame uint32) {
	const half = 2 * FPS
	t := int(frame % (2 * half))
	x := min(t, 2*half-t)
	// Ease in and out with a smoothstep curve in eighths of a PWM step.
	level := x * x * (3*half - 2*x) * 64 / (half * half * half)
	for i := range pixels {
		// Stagger changes across neighbouring LEDs for a smoother fade under the diffuser.
		offset := i * 5 % 8
		pixels[i] = rgb(0, (level/4+offset)/8, 1+(level+offset)/8)
	}
}
