package main

import "xmas_leds/effects"

// The first entry plays on boot. B advances down this list, A goes back.
var playlist = [...]struct {
	name string
	draw func(*effects.Strip, uint32)
}{
	{name: "Comet", draw: effects.Comet},
	{name: "Rainbow", draw: effects.Rainbow},
	{name: "Colour wipe", draw: effects.Wipe},
	{name: "Theatre chase", draw: effects.Chase},
	{name: "Scanner", draw: effects.Scanner},
	{name: "Breathing", draw: effects.Breathing},
	{name: "Twinkle", draw: effects.Twinkle},
	{name: "Fire", draw: effects.Fire},
	{name: "Ripple", draw: effects.Ripple},
	{name: "Candy cane", draw: effects.CandyCane},
	{name: "Bouncing balls", draw: effects.Balls},
}

type player struct {
	buttons buttons
	index   int
	frame   uint32
}

func (p *player) render(pixels *effects.Strip, a, b bool) {
	if step := p.buttons.sample(a, b); step != 0 {
		p.index = (p.index + step + len(playlist)) % len(playlist)
		p.frame = 0
	}
	clear(pixels[:])
	playlist[p.index].draw(pixels, p.frame)
	p.frame++
}

type buttons struct {
	a, b    bool
	samples int
	held    bool
}

// Require three matching samples for both press and release. Once either
// button triggers, both must be released before another step is possible.
func (keys *buttons) sample(a, b bool) int {
	const debounce = 3
	if a != keys.a || b != keys.b {
		keys.a, keys.b = a, b
		keys.samples = 0
	}
	if keys.samples == debounce {
		return 0
	}
	keys.samples++
	if keys.samples < debounce {
		return 0
	}
	if !a && !b {
		keys.held = false
		return 0
	}
	if keys.held {
		return 0
	}
	keys.held = true
	switch {
	case a && b:
		return 0
	case a:
		return -1
	default:
		return 1
	}
}
