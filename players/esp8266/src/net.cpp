#include "net.h"
#include <ESP8266WiFi.h>
#include <RTClib.h>
#include <time.h>
#include "log.h"
#include "secrets_guard.h"

namespace net {
static RTC_DS3231 rtc;
static bool haveRtc = false, rtcSet = false;
static constexpr time_t kValid = 1700000000;  // anything earlier is "clock not set"

void begin() {
  WiFi.persistent(false);
  WiFi.mode(WIFI_STA);
  WiFi.setAutoReconnect(true);
  WiFi.begin(WIFI_SSID, WIFI_PASSWORD);
  configTime(0, 0, "pool.ntp.org", "time.google.com");
  haveRtc = rtc.begin();  // Wire is already started by main
  LOG("rtc %d\n", haveRtc);
}

bool connected() { return WiFi.status() == WL_CONNECTED; }

int64_t now() {
  time_t t = time(nullptr);
  if (t > kValid) return t;
  if (haveRtc && !rtc.lostPower()) {
    uint32_t r = rtc.now().unixtime();
    if (r > kValid) return r;
  }
  return 0;
}

void loop() {
  if (rtcSet || !haveRtc) return;
  time_t t = time(nullptr);
  if (t > kValid) {
    rtc.adjust(DateTime(static_cast<uint32_t>(t)));
    rtcSet = true;
  }
}

String ip() { return WiFi.localIP().toString(); }
}  // namespace net
