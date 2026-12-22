// Playback test (throwaway): streams SPIKE_URL to the DAC (or the RX-pin line-out) and shows
// free memory and elapsed time on the screen. See README, "Playback test".
#include <Arduino.h>
#include <ESP8266WiFi.h>
#include <U8g2lib.h>
#include <AudioFileSourceHTTPStream.h>
#include <AudioFileSourceBuffer.h>
#include <AudioGeneratorMP3.h>
#ifdef AUBOO_RX_OUT
#include <AudioOutputI2SNoDAC.h>
typedef AudioOutputI2SNoDAC Output;
#else
#include <AudioOutputI2S.h>
typedef AudioOutputI2S Output;
#endif

#include "config.h"
#include "secrets_guard.h"

static U8G2_SH1106_128X64_NONAME_F_HW_I2C display(SCREEN_ROTATION, U8X8_PIN_NONE, PIN_SCL, PIN_SDA);
static AudioFileSourceHTTPStream *file;
static AudioFileSourceBuffer *buffer;
static AudioGeneratorMP3 *mp3;
static Output *out;
static uint32_t started, lastDraw, minHeap = UINT32_MAX, dropouts;
static const char *state = "connecting";
static String resetReason;

static void draw() {
  char line[32];
  display.clearBuffer();
  display.setFont(u8g2_font_6x12_tf);
  display.drawStr(0, 10, "Auboo playback test");
  display.drawStr(0, 24, state);
  uint32_t s = (millis() - started) / 1000;
  snprintf(line, sizeof line, "time  %02lu:%02lu", (unsigned long)(s / 60), (unsigned long)(s % 60));
  display.drawStr(0, 38, line);
  snprintf(line, sizeof line, "heap  %lu (min %lu)", (unsigned long)ESP.getFreeHeap(), (unsigned long)minHeap);
  display.drawStr(0, 50, line);
  if (started) {
    snprintf(line, sizeof line, "net events %lu", (unsigned long)dropouts);
    display.drawStr(0, 62, line);
  } else {
    display.drawStr(0, 62, resetReason.c_str());  // why the board last restarted
  }
  display.sendBuffer();
}

// The HTTP source and the buffer report trouble (reconnects, no data, underflow) here.
static void onStatus(void *, int, const char *) { dropouts++; }

void setup() {
  resetReason = "reset: " + ESP.getResetReason();
  display.begin();
  draw();
  WiFi.mode(WIFI_STA);
  WiFi.begin(WIFI_SSID, WIFI_PASSWORD);
  while (WiFi.status() != WL_CONNECTED) {
    switch (WiFi.status()) {
      case WL_NO_SSID_AVAIL: state = "wifi: network not found"; break;   // name, or 5 GHz only
      case WL_WRONG_PASSWORD: state = "wifi: wrong password"; break;
      case WL_CONNECT_FAILED: state = "wifi: connect failed"; break;
      default: state = "wifi: connecting " WIFI_SSID;
    }
    delay(250);
    draw();
  }
  state = "playing " SPIKE_URL;
  file = new AudioFileSourceHTTPStream(SPIKE_URL);
  file->RegisterStatusCB(onStatus, nullptr);
  buffer = new AudioFileSourceBuffer(file, 8192);
  buffer->RegisterStatusCB(onStatus, nullptr);
  out = new Output();
  mp3 = new AudioGeneratorMP3();
  mp3->begin(buffer, out);
  started = millis();
}

void loop() {
  if (mp3->isRunning()) {
    if (!mp3->loop()) {
      mp3->stop();
      state = "finished";
    }
  }
  uint32_t heap = ESP.getFreeHeap();
  if (heap < minHeap) minHeap = heap;
  if (millis() - lastDraw > 1000) {
    lastDraw = millis();
    draw();
  }
}
