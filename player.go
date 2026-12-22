// Package main drives 11 selectable RGB strip effects on a Pimoroni Plasma 2040.
package main

import "github.com/mbow/xmas_leds/effects"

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
	index   int
	frame   uint32
	buttons buttons
}

// render polls the buttons, clears pixels, draws the active effect frame,
// and advances the frame counter.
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
	isHeld  bool
	samples uint8
}

// Require three matching samples for both press and release. Once either
// button triggers, both must be released before another step is possible.
func (bs *buttons) sample(a, b bool) int {
	const debounce = 3
	if a != bs.a || b != bs.b {
		bs.a, bs.b = a, b
		bs.samples = 0
	}
	if bs.samples == debounce {
		return 0
	}
	bs.samples++
	if bs.samples < debounce {
		return 0
	}
	if !a && !b {
		bs.isHeld = false
		return 0
	}
	if bs.isHeld {
		return 0
	}
	bs.isHeld = true
	switch {
	case a && b:
		return 0
	case a:
		return -1
	default:
		return 1
	}
}
