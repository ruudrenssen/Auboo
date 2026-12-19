// Fixed settings for the Monster V5 build.
#pragma once

// Stream bitrate in kbit/s (32 or 64). Set from the playback test (README, "Playback test").
#define STREAM_KBPS 64
#define PAGE_LIMIT 20
#define SAVE_EVERY_MS 30000
#define SKIP_REST_MS 1000

// Pins (from the Deauther firmware's DSTIKE_DEAUTHER_MOSTER_V5 board config).
#define PIN_SDA 5
#define PIN_SCL 4
#define PIN_UP 12
#define PIN_DOWN 13
#define PIN_A 14
#define PIN_NEOPIXEL 15
#define PIN_LED 16

// Screen orientation: U8G2_R0 (as the Monster is held) or U8G2_R2 (turned 180 degrees).
#define SCREEN_ROTATION U8G2_R0
