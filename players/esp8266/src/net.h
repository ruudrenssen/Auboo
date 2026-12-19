// Wi-Fi from secrets.h, and the clock: NTP first, the DS3231 when NTP isn't there.
#pragma once
#include <Arduino.h>

namespace net {
void begin();  // starts Wi-Fi and the clock; returns at once
bool connected();
// Unix seconds, or 0 when neither NTP nor the RTC knows the time.
int64_t now();
// Call often: copies NTP time into the RTC once NTP has synced.
void loop();
String ip();
}  // namespace net
