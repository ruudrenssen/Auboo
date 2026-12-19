// Copy this file to include/secrets.h and fill it in. secrets.h is never committed.
#pragma once

#define WIFI_SSID "your-network"
#define WIFI_PASSWORD "your-password"
// Where the Web Player is, without a trailing slash. Plain http only.
#define AUBOO_URL "http://192.168.1.20:8080"
// Only for the playback test (pio run -e spike): the test MP3 as your Mac serves it.
// Run `python3 -m http.server 8000` in the folder with spike64.mp3, then use your Mac's
// own address on your network (`ipconfig getifaddr en0`), port 8000 and the file name.
// "localhost" won't work: to the Monster that means the Monster itself.
#define SPIKE_URL "http://192.168.1.10:8000/spike64.mp3"
