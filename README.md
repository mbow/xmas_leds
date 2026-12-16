# Pimoroni Plasma 2040 rainbow comet

Two joined 96-LED strips, **192 pixels total**. The comet starts on power-up,
targets 120 frames per second and cycles through the rainbow every ten seconds.
Tap **B** to pause, hold **B** to stop refreshing the strip and press **A** to resume.

## Build

On x86-64 Linux, install Go 1.26 or 1.27, `curl`, `tar` and `sha256sum`.

```sh
cd ~/code/xmas_leds
./build.sh
```

The script downloads and verifies TinyGo 0.45.0 on first use. It produces
**`build/leds-smooth.uf2`**. TinyGo's `pico` target supplies the RP2040 boot code.
[main.go](main.go) sets the Plasma pins and drives the strip using PIO and DMA.
[comet.go](comet.go) renders the animation. No external Go modules are required.

Run the animation tests on the host without connecting the board:

```sh
go test comet.go comet_test.go
go vet comet.go comet_test.go
```

The explicit file list excludes `main.go`, which uses TinyGo's hardware packages.
The tests cover colour packing, brightness and a complete animation repeat cycle.

## Wire

Disconnect power first. The strips are labelled RGBW but use **24-bit GRB**.
Connect the Plasma's `5V` to `+5V`, `−` to `GND` and `DA` (GP15) to `DIN`.
Leave `CL` empty. Point both strips' arrows away from the board. Connect
the first strip's `DOUT` to the second's `DIN` and match the power rails.

The [Plasma USB input](https://shop.pimoroni.com/products/plasma-2040) has a
3 A limit. The PC may supply less. Both strips together are rated for 6 A
at 5 V. Avoid full-strip white. There is no software current limiter.

## Flash

1. Connect a USB-C data cable. Hold **BOOT**, tap **RESET**, then release **BOOT**.
2. Open the **RPI-RP2** drive. Copy the UF2 onto it to replace the firmware.
   On this PC, run the following from the project directory.

```sh
cp build/leds-smooth.uf2 "/run/media/$USER/RPI-RP2/"
```

If the path differs, find the mount point with `lsblk -o NAME,LABEL,MOUNTPOINTS`.
The drive disappears on reboot. Look for a dim red blink once per second
and the comet crossing the join in both directions.
