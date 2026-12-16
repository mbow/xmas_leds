//go:build tinygo

package main

import (
	"device/rp"
	"machine"
	"machine/usb"
	"time"
	"unsafe"
)

func main() {
	usb.Manufacturer, usb.Product = "Pimoroni", "Plasma 2040"
	const buttonA, buttonB = machine.GPIO12, machine.GPIO13
	buttonA.Configure(machine.PinConfig{Mode: machine.PinInputPullup})
	buttonB.Configure(machine.PinConfig{Mode: machine.PinInputPullup})
	initStrip()
	initStatusLED()

	moving := true
	next := time.Now()
	for tick := 0; ; tick = (tick + 1) % fps {
		switch tick {
		case 0:
			rp.PWM.CH0_CC.Set(4) // dim red, 0.4% duty
		case fps / 2:
			rp.PWM.CH0_CC.Set(0)
		}
		if !buttonB.Get() {
			moving = false // Holding B also stops refresh.
		} else {
			if !buttonA.Get() {
				moving = true
			}
			if moving {
				animate()
			}
			sendPixels()
		}

		next = next.Add(time.Second / fps)
		if wait := time.Until(next); wait > 0 {
			time.Sleep(wait)
		} else {
			next = time.Now()
		}
	}
}

func initStatusLED() {
	// Active-low red LED on GP16. PWM0A counts 1,000 ticks at 1 MHz.
	rp.PWM.CH0_DIV.Set(machine.CPUFrequency() / 1_000_000 << rp.PWM_CH0_DIV_INT_Pos)
	rp.PWM.CH0_TOP.Set(999)
	rp.PWM.CH0_CSR.Set(rp.PWM_CH0_CSR_A_INV | rp.PWM_CH0_CSR_EN)
	machine.GPIO16.Configure(machine.PinConfig{Mode: machine.PinPWM})
	// Keep the unused green and blue channels off.
	machine.GPIO17.Configure(machine.PinConfig{Mode: machine.PinInputPullup})
	machine.GPIO18.Configure(machine.PinConfig{Mode: machine.PinInputPullup})
}

// PIO0, state machine 0. At 20 MHz each bit takes 25 cycles, high for
// 6 cycles on zero and 14 on one. A stalled OUT holds DA low.
func initStrip() {
	const data = machine.GPIO15
	data.Configure(machine.PinConfig{Mode: machine.PinPIO0})
	pio := rp.PIO0
	pio.INSTR_MEM0.Set(0x6a21) // out x, 1   side 0 [10]
	pio.INSTR_MEM1.Set(0x1523) // jmp !x, 3  side 1 [5]
	pio.INSTR_MEM2.Set(0x1700) // jmp 0      side 1 [7]
	pio.INSTR_MEM3.Set(0xa742) // nop        side 0 [7]
	pio.SetSM0_CLKDIV_INT(machine.CPUFrequency() / 20_000_000)
	pio.SetSM0_EXECCTRL_WRAP_TOP(3)
	// Shift left (MSB first), pulling a new word after each 24-bit pixel.
	pio.SM0_SHIFTCTRL.Set(rp.PIO0_SM0_SHIFTCTRL_FJOIN_TX |
		rp.PIO0_SM0_SHIFTCTRL_AUTOPULL |
		24<<rp.PIO0_SM0_SHIFTCTRL_PULL_THRESH_Pos)
	pio.SetSM0_PINCTRL_SET_BASE(uint32(data))
	pio.SetSM0_PINCTRL_SET_COUNT(1)
	pio.SetSM0_PINCTRL_SIDESET_BASE(uint32(data))
	pio.SetSM0_PINCTRL_SIDESET_COUNT(1)
	pio.SM0_INSTR.Set(0xe000) // set pins, 0
	pio.SM0_INSTR.Set(0xe081) // set pindirs, 1
	pio.SetCTRL_SM_ENABLE(1)
	time.Sleep(350 * time.Microsecond)
}

// sendPixels blocks until the frame has been transmitted and latched.
func sendPixels() {
	// DMA2 feeds PIO0 TX0 (request 0). Chaining to itself disables chaining.
	dma := rp.DMA
	dma.CH2_READ_ADDR.Set(uint32(uintptr(unsafe.Pointer(&pixels[0]))))
	dma.CH2_WRITE_ADDR.Set(uint32(uintptr(unsafe.Pointer(&rp.PIO0.TXF0))))
	dma.CH2_TRANS_COUNT.Set(uint32(len(pixels)))
	dma.CH2_CTRL_TRIG.Set(rp.DMA_CH2_CTRL_TRIG_EN |
		rp.DMA_CH2_CTRL_TRIG_INCR_READ |
		2<<rp.DMA_CH2_CTRL_TRIG_CHAIN_TO_Pos |
		rp.DMA_CH2_CTRL_TRIG_DATA_SIZE_SIZE_WORD<<rp.DMA_CH2_CTRL_TRIG_DATA_SIZE_Pos)
	for dma.CH2_CTRL_TRIG.HasBits(rp.DMA_CH2_CTRL_TRIG_BUSY) {
	}
	if dma.CH2_CTRL_TRIG.HasBits(rp.DMA_CH2_CTRL_TRIG_AHB_ERROR) {
		panic("strip DMA error")
	}
	for rp.PIO0.GetFSTAT_TXEMPTY()&1 == 0 {
	}
	// An empty FIFO can still leave a pixel in the shift register.
	// Allow just over 30 µs to finish it, then at least 300 µs low to latch.
	time.Sleep(350 * time.Microsecond)
}
