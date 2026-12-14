# Auboo
Audiobook service hosted on the local network. Clients can stream or download audiobooks from the server. Every player, whether it's an app or a ESP-device, has its own git submodule

## How to play an audiobook?
- Stream via http in the browser
- App as player
  - iOs app
  - Android app
  - PWA
- Device as player
  - A LILYGO T5-4.7-S3 E-Paper Pro ESP32-S3 SX1262 LoRa 915 Mhz
  - DSTIKE Deauther Monster V5 turned into an audiobook player (ESP8266)

## Build plan
Start with the main service. Once authentication and streaming are available, players (submodules) can be added
