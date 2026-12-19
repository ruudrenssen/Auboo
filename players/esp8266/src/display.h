// Draws each screen on the 128x64 SH1106. Text is Latin-1 (see text.h).
#pragma once
#include <Arduino.h>
#include <functional>
#include <string>
#include <vector>

class Display {
 public:
  void begin();
  void connecting(const char* ssid);
  void pairing(const char* code, const char* url, bool error);
  // Info lines are drawn above the list (only on the info screen).
  void list(const std::string& title, const std::vector<std::string>& items, int selected, uint32_t nowMs,
            const std::vector<std::string>& info = {});
  void playing(const std::string& book, const std::string& chapter, float bookSeconds, float totalSeconds,
               bool paused, bool skipping, float target, bool loading);
  void message(const char* line1, const char* line2);
  // Sends the picture in 8 strips, calling between() after each so audio keeps flowing.
  void flush(const std::function<void()>& between);
};
