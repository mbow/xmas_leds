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

[Controls](#controls) · [Effects](#effects) · [Hardware](#hardware) · [Wiring](#wiring) · [Build and flash](#build-and-flash) · [Development](#development) · [License](#license)

## Controls

| Action | Result |
| --- | --- |
| Power on or reset | Start the rainbow comet |
| Press **A** | Previous effect, wrapping from Comet to Bouncing balls |
| Press **B** | Next effect, wrapping from Bouncing balls to Comet |

Each press switches effects once, even if you hold the button. The new effect
starts from the beginning. Release both buttons before pressing again.
Pressing both together leaves the selection unchanged.

## Effects

Press **B** to move down this list. Select an effect name to view its source.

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

The two strips join end to end to form one **192-pixel strip**. Pimoroni has
retired the [Plasma 2040][plasma].

## Wiring

Disconnect power before wiring the strips. Connect the **input** end of the
first strip to the Plasma's screw terminals as shown below.

| Plasma terminal | Strip connection | Wire on the linked strip |
| --- | --- | --- |
| `5V` | `+5V` | Red |
| `DA` / GP15 | `DIN` | Green |
| `−` | `GND` | White |
| `CL` | Leave unconnected | — |

Connect the first strip's `DOUT` to the second strip's `DIN`, with `+5V` and `GND`
connected through. Follow the data arrows from the board towards the far end.
These strips use **24-bit GRB** data, even if their labels say RGBW.

> **Power limit** — The [Plasma's USB input][plasma] supports up to 3 A. A computer
> USB port may supply less. The [strips are rated at 15 W per metre at 5 V][strip],
> equivalent to 6 A for both metres at rated power. Avoid full-strip white.
> The firmware has no current limiter.

## Build and flash

### 1. Build the firmware

On **x86-64 Linux**, install **Go 1.26 or 1.27**, `curl`, `tar` and `sha256sum`.
Run the [build script](build.sh) from the repository root.

```sh
./build.sh
```

The first build downloads and verifies **TinyGo 0.45.0**. Later builds reuse
the cached compiler. When the script prints `Built build/plasma2040.uf2`,
the file is ready to flash. It contains all eleven effects.

### 2. Copy it to the board

1. Connect the Plasma with a USB-C data cable.
2. Hold **BOOT**, tap **RESET**, then release **BOOT**.
3. Open the **RPI-RP2** drive and copy **`build/plasma2040.uf2`** onto it.
   This replaces the firmware on the board.

<details>
<summary>Copy from a Linux terminal</summary>

After opening **RPI-RP2**, find its mount point.

```sh
lsblk -o NAME,LABEL,MOUNTPOINTS
```

If the mount point is `/run/media/$USER/RPI-RP2`, run this from the repository
root. Otherwise, replace the destination with the path shown by `lsblk`.

```sh
cp build/plasma2040.uf2 "/run/media/$USER/RPI-RP2/"
```

</details>

### 3. Check the board

The drive disappears as the board reboots. Look for the rainbow comet and a
dim red blink on the board once per second. Press **B** to switch to Rainbow,
then **A** to return to Comet.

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
   [player.go](player.go) after `Comet` (or update `TestPlaylist` in
   [player_test.go](player_test.go) if changing the power-up effect).
3. Run the [checks](#checks), then [build and flash](#build-and-flash).

Draw just one frame per call. The player supplies the frame number at a target
of 120 frames per second. Use `rgb(red, green, blue)` for individual colours
(channels clamp to `0..255`) or `grb(phase, level)` for the comet's colour cycle
(`phase` wraps modulo `10 * FPS`, `level` clamps to `0..255`). Pixels you skip
stay dark. Keep full-strip effects dim and avoid allocations, sleeps and
hardware access inside effects. The firmware builds with garbage collection
disabled.

### Checks

Run these checks from the repository root without connecting the board.
`GOWORK=off` isolates the project from any Go workspace in a parent directory.

```sh
GOWORK=off go test -race -shuffle=on ./...
GOWORK=off go vet ./...
```

Pass `-short` to `go test` for a fast local run that checks key boundaries of
the comet cycle instead of all 307,200 frames, or `-bench=. -benchmem` to
measure per-frame throughput and verify zero allocations.

Tests cover button debouncing and wraparound, effect restarts, zero-allocation
rendering, `rgb`/`grb`/`glow`/`noise` helpers, behavioural specs for all eleven
effects, and the comet's **307,200-frame repeat cycle**. For the first 12
seconds of each effect (and via `FuzzEffects`), the tests check that the sum of
red, green and blue averages at most 12 per LED in each frame. This check does
not measure or limit current.

If you have golangci-lint v2 installed (built with a Go version matching or
newer than your active Go toolchain), run the linter and formatter checks:

```sh
GOWORK=off golangci-lint run ./...
GOWORK=off golangci-lint fmt --diff ./...
```

The host checks cover the player and effects. Run `./build.sh` to compile the
hardware code, then [flash and check the board](#build-and-flash).

## License

Licensed under the [MIT License](LICENSE).

[plasma]: https://shop.pimoroni.com/products/plasma-2040
[strip]: https://shop.pimoroni.com/products/neon-like-rgb-led-strip-with-diffuser-neopixel-ws2812-sk6812-compatible
