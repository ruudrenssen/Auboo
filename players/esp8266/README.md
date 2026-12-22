# Auboo Device: DSTIKE Deauther Monster V5

Firmware that turns a DSTIKE Deauther Monster V5 (ESP8266, 1.3" OLED, 3-way switch) into an Auboo Device. It pairs with a code on its screen, browses your Libraries, plays Audiobooks to a line-out jack, and keeps your place on your account so any Player can continue.

Design: [`docs/superpowers/specs/2026-12-19-esp8266-device-design.md`](../../docs/superpowers/specs/2026-12-19-esp8266-device-design.md).

Run every command below from this folder (`players/esp8266`), not from the top of the Auboo repo:

```sh
cd players/esp8266
```

## Install the tools (macOS)

```sh
brew install platformio
softwareupdate --install-rosetta --agree-to-license   # Apple silicon Macs only
```

The ESP8266 compiler only comes as an Intel build, so Apple silicon Macs (M1 and later) need Rosetta. Without it the build stops with `Bad CPU type in executable`.

Plug the Monster in with a data USB cable. It shows up as `/dev/cu.usbserial-*` or `/dev/cu.wchusbserial-*`. If nothing appears, install the driver for the board's USB-serial chip (CH340: the WCH driver for macOS) and plug it in again.

## Back up the Deauther firmware first

```sh
pio pkg exec -p tool-esptoolpy -- esptool.py flash_id   # note "Detected flash size", e.g. 4MB
pio pkg exec -p tool-esptoolpy -- esptool.py read_flash 0 0x400000 deauther-backup.bin   # 0x100000 for 1 MB
```

Keep `deauther-backup.bin` somewhere safe. To go back to the Deauther firmware at any time:

```sh
pio pkg exec -p tool-esptoolpy -- esptool.py write_flash 0 deauther-backup.bin
```

`pio pkg exec -p tool-esptoolpy` runs the esptool that PlatformIO already installed, so nothing else is needed. Without a backup, the Deauther project's releases page has ready-made firmware files for DSTIKE boards.

## Erase the chip once

The Deauther firmware leaves Wi-Fi settings at the end of the flash that make the board restart as soon as Wi-Fi starts. Erase everything once before the first Auboo flash:

```sh
pio run -e spike -t erase
```

## Secrets

```sh
cp include/secrets.example.h include/secrets.h
```

Fill in your Wi-Fi name and password and the address of your Auboo Web Player (for example `http://192.168.1.20:8080`). `secrets.h` is git-ignored and is built into the firmware.

## Build and flash

```sh
pio run -e monster -t upload       # audio to the I2S DAC board (default)
pio run -e monster-rx -t upload    # audio to the cheap line-out on the RX pin
```

Host tests for the logic need only a C++ compiler: `make test`.

## Playback test (do this first)

Before the full firmware, check that the Monster plays Auboo's MP3 stream cleanly. On your Mac, make 15 minutes of test audio the same way Auboo does, and serve it:

```sh
ffmpeg -i book.m4b -map 0:a:0 -vn -c:a libmp3lame -b:a 64k -t 900 spike64.mp3
ffmpeg -i book.m4b -map 0:a:0 -vn -c:a libmp3lame -b:a 32k -t 900 spike32.mp3
python3 -m http.server 8000
```

Set `SPIKE_URL` in `include/secrets.h` to `http://<your Mac's IP>:8000/spike64.mp3`. Find your Mac's IP with `ipconfig getifaddr en0` (or System Settings → Wi-Fi → Details); `localhost` won't work, because to the Monster that means itself. Then wire up the DAC (below) and run `pio run -e spike -t upload`. With the cheap RX line-out instead, use `pio run -e spike-rx -t upload`.

Listen for 10 minutes. It passes when there are no dropouts, `net events` stays at 0, and the screen's `min` heap stays above 12000. If 64 kbit/s fails, try `spike32.mp3`, and set `STREAM_KBPS` in `include/config.h` to the rate that passed.

| Date | Rate | Result | Min heap |
|---|---|---|---|
| | 64 | not run yet | |

The full firmware uses about 33 KB of RAM for itself (CI build, 2026-12-19), leaving roughly 48 KB for Wi-Fi, buffers and the decoder.

## DAC wiring (PCM5102A board)

Take the 18650 out and unplug USB before soldering.

| DAC pin | Monster |
|---|---|
| VIN | 3V3 |
| GND | GND |
| DIN | RX (GPIO3) |
| LRCK (LCK) | GPIO2 |
| BCK | GPIO15 |
| SCK | GND |

GPIO15 isn't on the Monster's pin row: it is the RGB LED's data line. Solder to the LED's data-in pad, or to the GPIO15 pad of the ESP-12 module. Check the point with a multimeter first. The firmware never drives the LED, but it may flicker while audio plays. Keep the wires short, BCK most of all.

Set the four solder jumpers on the back of the board by bridging the middle pad to one side:

| Jumper | Side | What it does |
|---|---|---|
| H1L (FLT) | L | normal filter |
| H2L (DEMP) | L | de-emphasis off |
| H3L (XSMT) | H | un-mute (left open or L, the DAC stays silent) |
| H4L (FMT) | L | I2S format |

Plug headphones or a speaker into the DAC's own jack. It's line level, so powered speakers or an amplifier sound best.

## Line-out wiring (cheap route, `-rx` builds)

Without a DAC, the `monster-rx` and `spike-rx` builds send 1-bit audio out of the RX pin (GPIO3), and a small filter turns it into a line-level signal:

```
RX (GPIO3) ──[ 1 kΩ ]──┬──[ 10 µF + ]──┬── jack tip (left)
                       │               └── jack ring (right)
                     [10 nF]
                       │
GND ───────────────────┴───────────────── jack sleeve
```

The 10 µF capacitor's + side faces the ESP8266. Expect a little hiss: it's fine for speech.

With either output, don't play with USB plugged in: the USB-serial chip shares the RX pin and will add noise.

## First run

1. Fill in `include/secrets.h` (above) and flash with `pio run -e monster -t upload`.
2. The screen shows "Connecting to <your network>", then a Pairing Code.
3. In the Web Player, signed in, open `<your Auboo address>/pair` and enter the code. The Device goes to Home.

## Try it on the device

- [ ] Pairs with the code on the screen.
- [ ] Libraries open, books list, and scrolling past the 20th book loads more.
- [ ] A book plays from where you left it in the Web Player.
- [ ] Press pauses and plays.
- [ ] Holding down walks 10 s, 1 min, 15 min, 1 h steps; after 1 s it plays from the new spot. Same for up (back).
- [ ] Holding press goes Home, with "Now playing" on top; pressing it returns without a restart.
- [ ] Pause on the Device, listen on in the Web Player, press play on the Device: it jumps to the Web Player's spot.
- [ ] Listen on the Device, then open the book in the Web Player: it starts where the Device was (within 30 s).
- [ ] Unpair it on the Web Player's Your Players page: the Device shows a new Pairing Code.

## Controls

- Lists: up/down move, press opens. Every list below Home starts with a "< Back" row; holding press also goes back.
- Playing: press = play/pause, up = skip back, down = skip forward, hold press = back to the menu (the book keeps playing; the screen shows "<Back: hold" as a reminder). Holding up or down, or tapping quickly, walks the steps 6 × 10 s, 4 × 1 min, 4 × 15 min, then 1 h each. After 1 s without input, playback continues at the new spot.
