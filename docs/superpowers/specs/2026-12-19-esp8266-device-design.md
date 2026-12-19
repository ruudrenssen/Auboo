# ESP8266 Device on the DSTIKE Deauther Monster V5: design

Date: 2026-12-19 · Status: approved by Rudy (2026-12-19)

## Intent

Rudy wants the first Auboo **Device**: a small handheld that plays Audiobooks from his Auboo service through a line-out jack. The hardware is a DSTIKE Deauther Monster V5 he already owns. It replaces the Deauther firmware with Auboo firmware. Listening must be seamless across Players: stop on the Device, carry on in the Web Player (or the other way round) at the same spot, because the place is kept on the Listener's account.

## Hardware (from the Deauther firmware's board config, `A_config.h`, `DSTIKE_DEAUTHER_MOSTER_V5`)

- ESP8266 (about 80 KB RAM, roughly 40 KB free with Wi-Fi up), USB-serial chip for flashing, 18650 battery with on-board charger. Rudy keeps the 18650 as the power source and charges over USB between listens. Running on two AA batteries (with a step-up board) is a later to-do in `docs/ROADMAP.md`.
- SH1106 1.3" 128×64 monochrome OLED on I2C (SDA GPIO5, SCL GPIO4), mounted flipped.
- 3-way switch: UP = GPIO12, DOWN = GPIO13, press (A) = GPIO14.
- One NeoPixel (GRB) on GPIO15, plain LED on GPIO16, DS3231 real-time clock on the same I2C bus.
- No audio hardware.

## Goals

1. Flash Auboo firmware from Rudy's Mac over USB, with a documented way to back up and restore the Deauther firmware.
2. Line-out sound through a 3.5 mm jack using the cheap route (below), with a later switch to an I2S DAC board that Rudy is ordering.
3. Join Wi-Fi with an SSID and password from a secrets file on Rudy's Mac, built into the firmware.
4. Pair with a Listener by showing a Pairing Code on the screen (ADR 0003; the Device has a screen, so not ADR 0007's waiting list).
5. Resume shortcut, browse Libraries and Audiobooks, play, pause, and skip with growing steps.
6. Keep the place on the account, so any Player continues where the Device stopped.

## Non-goals (for now)

- Setting Wi-Fi up on the Device itself (hotspot/captive portal, typing a password).
- Finding the service automatically by mDNS: the service address is in the secrets file. mDNS stays on the roadmap.
- HTTPS. The Device talks plain HTTP to the service on the home network (Auboo serves HTTP on port 8080 today).
- Volume control on the Device (it is line-out; volume is set on the speaker/amp).
- Search, Series or Author browsing, cover art, battery level, sleep timer, deep sleep, over-the-air updates.
- Downloading books for offline listening.

## Anti-goals

- Typing anything on the Device (ADR 0003).
- Losing or moving back the Listener's place: the Device must never overwrite a newer position with an older one.
- Stuttering while skipping: the Device must not restart the stream on every skip step.

## Approaches considered

1. **Arduino-style C++ with PlatformIO, ESP8266Audio and U8g2 (picked by Rudy).** Build and flash with `pio run -t upload`. ESP8266Audio decodes MP3 and has both an RX-pin 1-bit output and an I2S DAC output, so the DAC switch is a one-line change. U8g2 drives the SH1106. Shortest route to sound.
2. **Espressif's low-level SDK in plain C.** More control over memory and timing, but the MP3 player, display driver and Wi-Fi glue would be ours to write. Weeks more work for gains we don't need yet.
3. **MicroPython.** Too slow on the ESP8266 to decode MP3 while running Wi-Fi and the screen. Ruled out.

## What was decided

### Where the code lives
A new private repository `auboo-device-esp8266` in Rudy's GitHub account, added to Auboo as a git submodule, as `docs/ROADMAP.md` says for each Player. A PlatformIO project (`platformio.ini`, board `esp12e` or `d1_mini`-compatible, 160 MHz CPU).

### Flashing
- First time: back up the Deauther firmware with `esptool.py read_flash 0 ALL deauther-backup.bin` (or the flash size reported by `esptool.py flash_id`), then `pio run -t upload` over USB. Restore with `esptool.py write_flash 0 deauther-backup.bin`.
- The README in the device repo explains installing PlatformIO on macOS, the USB-serial driver if macOS needs one, and the commands above.

### Secrets
`include/secrets.h` (git-ignored) with `WIFI_SSID`, `WIFI_PASSWORD` and `AUBOO_URL` (e.g. `http://192.168.1.20:8080`). The repo ships `include/secrets.example.h`. The build fails with a clear message if `secrets.h` is missing.

### Line-out (cheap route)
- ESP8266Audio's `AudioOutputI2SNoDAC`: 1-bit delta-sigma on RX (GPIO3). An RC low-pass filter plus a DC-blocking capacitor feeds a 3.5 mm jack. The README has the wiring diagram and part values. Fine for speech; some hiss expected.
- Serial logging moves off RX: use `Serial1` (TX only on GPIO2) or log only when built with a debug flag, because RX now carries audio.
- Rudy won't listen while USB is plugged in, so the USB-serial chip's link to RX needs no board fix. Expect noise if USB is connected during playback.
- Later: `AudioOutputI2S` to an I2S DAC (PCM5102A-style). I2S uses GPIO15 (bit clock), GPIO2 (word select) and GPIO3 (data). GPIO15 is the NeoPixel's pin, so with the DAC the NeoPixel is not used (it may flicker). A build flag chooses the output.

### Audio stream
- `GET /api/v1/audiobooks/{id}/tracks/{track}/stream?format=mp3&bitrate=64&start={seconds}` with `Authorization: Bearer <token>`. The service transcodes any source format.
- The service keeps the source's sample rate and channels (usually 44.1 kHz stereo), which is at the edge of what the ESP8266 decodes comfortably next to Wi-Fi and the screen. The first build uses the stream as it is today and starts with a spike that proves stable playback (fall back to 32 kbit/s if 64 stutters). A mono 22.05 kHz option on the service is a later to-do in `docs/ROADMAP.md` (Rudy, 2026-12-19).
- Seeking uses `start` (a new request and a new ffmpeg run on the service), so the Device only seeks when a skip is finished.
- At the end of a Track, the next Track starts at 0. At the end of the Audiobook, playback stops on the Playing screen.

### Wi-Fi and pairing
- On boot: connect to Wi-Fi from the secrets file, showing "Connecting to <SSID>…". If it fails, show the error and retry.
- If no token is stored: `POST /api/v1/pair` with `{name: "Auboo Monster <last 4 hex of chip id>", kind: "device", hasScreen: true}`. Show the `userCode` large on screen plus the service address and "/pair". Poll `POST /api/v1/pair/token` every `interval` seconds; on 200 store the token in flash (LittleFS) and go Home. On 410 start a new request.
- On any 401 later: delete the stored token and show the pairing screen again (the Listener Unpaired it).

### Screens and controls (approved by Rudy)
Home:
```
 ▶ Resume
   The Hobbit  ·  4:12:07
   Libraries
   Pairing / Wi-Fi info
```
- Up and down move the highlight, press opens, holding press for a moment goes back. Lists scroll, and long titles scroll sideways while highlighted.
- While a book is open on the Device, Home's top item is **Now playing · <title>**, which returns to the Playing screen without restarting the stream (*my call*). Otherwise the top item is **Resume** with the book's title and place as a caption underneath.
- Resume plays the first book of `GET /api/v1/me/continue`, read fresh when Resume is pressed, so a place saved on another Player is used. If the list is empty, Resume is hidden.
- Libraries → `GET /api/v1/libraries` → Audiobooks (`GET /api/v1/libraries/{id}/audiobooks`, paged with `limit` and `cursor`) → pressing a book plays it from the account's place (`GET /api/v1/audiobooks/{id}/progress`), or from the start.
- Pairing / Wi-Fi info shows the network, the Device's IP, the service address, the Listener's name, and an "Unpair this Device" item.

Playing:
```
 The Hobbit
 Ch 7 · Queer Lodgings
 ████████░░░░░░░  4:12:07
 ▶                 -6:48:10
```
- Press = play/pause. Up = skip back, down = skip forward. Holding press = back to Home while the book keeps playing.
- Skip steps (Rudy's): 6 × 10 s, then 4 × 1 min, then 4 × 15 min, then 1 h per step. Holding the switch walks the steps on auto-repeat; quick taps in a row walk the same steps. The count resets after 1 s with no input.
- While skipping, audio pauses and the screen shows the target time. When the steps stop (switch released and 1 s rest), playback starts at the target. Skips cross Track boundaries and are clamped to the start and end of the Audiobook.
- Times shown are for the whole Audiobook (elapsed and remaining). The chapter line comes from the Audiobook's Chapters.

### Keeping the place on the account
- `PUT /api/v1/audiobooks/{id}/progress` with `{track, position}` every 30 s while playing, on pause, on a finished skip, on Track change, and when leaving a book. The service keeps the newest by `savedAt` (it defaults to now), so the Device never moves the place back.
- Each save carries its own `savedAt` (when the Device reached that place), so a retried save can't beat a newer save from another Player. The clock is set by NTP at boot, with the DS3231 as a fallback (*my call*).
- The Device only saves when its own place changed (while playing, or after a skip). A pause on a book that has not moved sends nothing.
- Before playing again after a pause, and whenever a book is opened, the Device re-reads the account's place. If another Player moved it, the Device jumps there (*my call*). This is what makes switching Players seamless in both directions.
- If a save fails, the Device keeps the latest one and retries on the next save moment.

## Constraints

- Free RAM around 40 KB with Wi-Fi up: parse JSON with ArduinoJson filters/streaming, ask for small pages (`limit` around 20), and keep only what the current screen needs.
- The OLED font covers Latin-1 (Dutch, German, French titles fine); other characters show as `?`.
- Plain HTTP only.

- If memory runs out when browsing Libraries while a book plays, browsing pauses playback and Resume picks it up again (*my call*, fallback only). Home and the info screen always work while playing.

## Left to the builder

- Exact RC filter part values and jack wiring for the cheap output.
- Stream buffer size, MP3 decoder choice inside ESP8266Audio (Helix or libmad), and how to keep the UI responsive while decoding.
- Fonts, exact layout pixels, scroll speed, hold and auto-repeat timing (keep them as constants).
- Debounce and the hold-to-go-back threshold.
- Whether the NeoPixel shows state (e.g. blue while pairing) on the cheap-output build.
