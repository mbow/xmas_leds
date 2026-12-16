# Rainbow comet for Plasma 2040

A smooth, colour-changing comet that travels along two metres of neon-style LED
strip and bounces at each end. Written in Go with TinyGo for the Pimoroni Plasma 2040.

<p align="center">
  <img src="rPIplasma2040.jpg" width="800" alt="Pimoroni Plasma 2040 connected to two coiled LED strips, with the diffused comet glowing blue and cyan.">
</p>

<p align="center">
  <strong>192 LEDs</strong> · <strong>2 metres</strong> · <strong>120 fps target</strong> · <strong>10-second colour cycle</strong>
</p>

[Hardware](#hardware) · [Wiring](#wiring) · [Build and flash](#build-and-flash) · [Controls](#controls) · [Development](#development)

## Hardware

| Part | Quantity | Notes |
| --- | ---: | --- |
| [Plasma 2040][plasma] | 1 | RP2040 controller with screw terminals and USB-C |
| [Neon LED strip][strip] | 2 | 1 metre each, 96 RGB LEDs per strip, silicone diffuser |
| USB-C data cable | 1 | For programming and power |

The two strips join end to end to form one **192-pixel strip**. Pimoroni now lists
the [Plasma 2040 as retired][plasma]; its product page is linked here for reference.

## Wiring

Disconnect power before connecting the strips. Wire the first strip's **input**
end to the Plasma's screw terminals:

| Plasma terminal | Strip connection | Wire on the linked strip |
| --- | --- | --- |
| `5V` | `+5V` | Red |
| `DA` / GP15 | `DIN` | Green |
| `−` | `GND` | White |
| `CL` | Leave unconnected | — |

Connect the first strip's `DOUT` to the second strip's `DIN`, with `+5V` and `GND`
connected through. Follow the data arrows from the board towards the far end.
These strips use **24-bit GRB** data, even if their labels say RGBW.

> **Power:** The [Plasma's USB input][plasma] supports up to 3 A; a computer USB
> port may supply less. The [strip specification][strip] is 15 W per metre at 5 V,
> or 6 A for both metres. Avoid full-strip white. The firmware has no current limiter.

## Build and flash

### 1. Build the firmware

The build script supports **x86-64 Linux**. Install **Go 1.26 or 1.27**, `curl`,
`tar` and `sha256sum`, then run from the repository directory:

```sh
./build.sh
```

On first use, the script downloads and verifies **TinyGo 0.45.0**. The firmware
is written to **`build/leds-smooth.uf2`**.

### 2. Copy it to the board

1. Connect the Plasma with a USB-C data cable.
2. Hold **BOOT**, tap **RESET**, then release **BOOT**.
3. Open the **RPI-RP2** drive and copy `build/leds-smooth.uf2` onto it.

The board reboots automatically and the drive disappears. The comet starts
straight away; the onboard LED blinks dim red once per second.

<details>
<summary>Copy from a Linux terminal</summary>

Find the drive's mount point:

```sh
lsblk -o NAME,LABEL,MOUNTPOINTS
```

For a drive mounted under `/run/media/$USER`, copy from the repository directory:

```sh
cp build/leds-smooth.uf2 "/run/media/$USER/RPI-RP2/"
```

Use the mount point shown by `lsblk` if yours differs.

</details>

## Controls

| Action | Result |
| --- | --- |
| Power on or reset | Start the comet |
| Tap **B** | Pause movement and colour changes |
| Hold **B** | Also stop sending updates; the LEDs retain their last frame |
| Press **A** | Resume, once **B** is released |

## Development

The firmware uses RP2040 PIO and DMA to send pixel data. TinyGo's `pico` target
provides the boot code; the Go source sets up the Plasma's pins. No external Go
modules are required.

| File | Purpose |
| --- | --- |
| [comet.go](comet.go) | Animation, colour blending and motion settings |
| [main.go](main.go) | Buttons, status LED, timing and PIO/DMA output |
| [comet_test.go](comet_test.go) | Colour, brightness and complete animation cycle checks |
| [build.sh](build.sh) | Download the pinned TinyGo toolchain and build the UF2 |

Run the tests and Go checks without connecting the board:

```sh
GOWORK=off go test ./...
GOWORK=off go vet ./...
```

The tests check colour packing, brightness, traversal of all 192 LEDs and the
complete **307,200-frame repeat cycle**. `GOWORK=off` keeps a parent directory's
Go workspace from affecting the checks.

With golangci-lint v2 installed:

```sh
GOWORK=off GOTOOLCHAIN=go1.26.2 golangci-lint run ./...
```

Host checks cover the animation code. Run `./build.sh` to compile the hardware
code, then check the controls and strip output on the board.

[plasma]: https://shop.pimoroni.com/products/plasma-2040
[strip]: https://shop.pimoroni.com/products/neon-like-rgb-led-strip-with-diffuser-neopixel-ws2812-sk6812-compatible
