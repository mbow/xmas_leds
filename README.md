# RGB strip effects for Plasma 2040

Start with a rainbow comet bouncing along two metres of neon-style LED strip.
Press **B** for the next effect or **A** for the previous one. All eleven effects
run from a single TinyGo firmware image on the Pimoroni Plasma 2040.

<p align="center">
  <img src="rPIplasma2040.jpg" width="800" alt="Pimoroni Plasma 2040 connected to two coiled LED strips, with the diffused comet glowing blue and cyan.">
</p>

<p align="center">
  <strong>192 LEDs</strong> · <strong>2 metres</strong> · <strong>120 fps target</strong> · <strong>11 effects</strong>
</p>

[Controls](#controls) · [Effects](#effects) · [Hardware](#hardware) · [Wiring](#wiring) · [Build and flash](#build-and-flash) · [Development](#development)

## Controls

| Action | Result |
| --- | --- |
| Power on or reset | Start the rainbow comet |
| Press **A** | Previous effect, wrapping from Comet to Bouncing balls |
| Press **B** | Next effect, wrapping from Bouncing balls to Comet |

Each selection starts at frame zero. Holding a button keeps the selected effect
playing. Release both buttons before pressing again. Pressing both together
leaves the selection unchanged.

## Effects

The list follows the order of the **B** button. Each link opens the effect's source.

| Effect | What you see |
| --- | --- |
| [Comet](effects/comet.go) | A tapered trail bounces at each end and cycles through the rainbow every ten seconds |
| [Rainbow](effects/rainbow.go) | A full spectrum scrolls along the strip |
| [Colour wipe](effects/wipe.go) | Each new colour paints over the last from one end to the other |
| [Theatre chase](effects/chase.go) | Rows of warm marquee lights advance in three steps |
| [Scanner](effects/scanner.go) | A red beam sweeps back and forth |
| [Breathing](effects/breathing.go) | The whole strip gently brightens and dims in blue |
| [Twinkle](effects/twinkle.go) | Warm and cool stars fade in and out at changing positions |
| [Fire](effects/fire.go) | Orange flames flicker and fade away from the first LED |
| [Ripple](effects/ripple.go) | Coloured waves spread out from the join between the strips |
| [Candy cane](effects/candy_cane.go) | Red and white stripes scroll along the strip |
| [Bouncing balls](effects/balls.go) | Red, green and blue lights bounce at different speeds and mix on contact |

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
straight away and the onboard LED blinks dim red once per second.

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

## Development

[main.go](main.go) handles the Plasma pins, status LED, frame timing and PIO/DMA
output. [player.go](player.go) debounces the buttons, selects an effect and clears
the shared pixel buffer before drawing each frame. [effects/strip.go](effects/strip.go)
defines the strip and colour helpers. No external Go modules are required.

### Add an effect

1. Create a file in [effects/](effects/), for example `effects/dot.go`.

   ```go
   package effects

   // Dot moves a green light one LED every six frames.
   func Dot(pixels *Strip, frame uint32) {
       index := (frame / 6) % uint32(len(pixels))
       pixels[index] = rgb(0, 64, 0)
   }
   ```

2. Insert `{name: "Dot", draw: effects.Dot},` into the playlist in
   [player.go](player.go) where you want it to appear.
3. Run the checks below, then [build and flash](#build-and-flash).

Draw just one frame per call. The player supplies the frame number at a target
of 120 frames per second. Use `rgb(red, green, blue)` for individual colours or
`grb(phase, level)` for the comet's colour cycle. Leave untouched pixels dark.
Keep full-strip effects dim and avoid allocations, sleeps and hardware access
inside effects. The firmware builds with garbage collection disabled.

### Checks

Run the tests and Go checks without connecting the board.

```sh
GOWORK=off go test ./...
GOWORK=off go vet ./...
```

Tests cover button presses, wraparound, clean restarts, animation and colour packing,
including the comet's **307,200-frame repeat cycle**. The examples are tested with
a combined brightness budget of 12 channel units per LED averaged over a frame.
This is a software check only. `GOWORK=off` isolates the project from a parent
directory's Go workspace.

With golangci-lint v2 installed:

```sh
GOWORK=off GOTOOLCHAIN=go1.26.2 golangci-lint run ./...
```

Host checks cover the animation code. Run `./build.sh` to compile the hardware
code, then check the controls and strip output on the board.

[plasma]: https://shop.pimoroni.com/products/plasma-2040
[strip]: https://shop.pimoroni.com/products/neon-like-rgb-led-strip-with-diffuser-neopixel-ws2812-sk6812-compatible
