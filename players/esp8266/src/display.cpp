#include "display.h"
#include <U8g2lib.h>
#include "config.h"
#include "text.h"

static U8G2_SH1106_128X64_NONAME_F_HW_I2C u8g2(SCREEN_ROTATION, U8X8_PIN_NONE, PIN_SCL, PIN_SDA);
static const uint8_t* const kSmall = u8g2_font_6x12_tf;  // Latin-1
static const uint8_t* const kBig = u8g2_font_10x20_tf;
static constexpr int kRowH = 12, kRows = 4;
static constexpr uint32_t kScrollPauseMs = 1000, kScrollStepMs = 40;

void Display::begin() {
  u8g2.begin();
  u8g2.setBusClock(400000);
  u8g2.setFontMode(1);
}

// Draws text at x,y; when it is wider than the screen and scroll is true, it slides sideways.
static void scrolled(const std::string& s, int y, bool scroll, uint32_t nowMs) {
  int w = u8g2.getStrWidth(s.c_str());
  int x = 2;
  if (scroll && w > 124) {
    uint32_t span = w - 124 + 20;
    uint32_t t = nowMs / kScrollStepMs % (span + kScrollPauseMs / kScrollStepMs);
    x = 2 - static_cast<int>(t < span ? t : span);
  }
  u8g2.drawStr(x, y, s.c_str());
}

void Display::connecting(const char* ssid) {
  u8g2.clearBuffer();
  u8g2.setFont(kSmall);
  u8g2.drawStr(2, 24, "Connecting to");
  u8g2.drawStr(2, 40, toLatin1(ssid).c_str());
}

void Display::pairing(const char* code, const char* url, bool error) {
  u8g2.clearBuffer();
  u8g2.setFont(kSmall);
  if (error) {
    u8g2.drawStr(2, 24, "Can't reach Auboo");
    u8g2.drawStr(2, 40, url);
    u8g2.drawStr(2, 56, "Retrying...");
    return;
  }
  u8g2.drawStr(2, 10, "Pair this Device at");
  u8g2.drawStr(2, 22, (std::string(url) + "/pair").c_str());
  u8g2.setFont(kBig);
  int w = u8g2.getStrWidth(code);
  u8g2.drawStr((128 - w) / 2, 50, code);
}

void Display::list(const std::string& title, const std::vector<std::string>& items, int selected, uint32_t nowMs,
                   const std::vector<std::string>& info) {
  u8g2.clearBuffer();
  u8g2.setFont(kSmall);
  u8g2.drawStr(2, 9, title.c_str());
  u8g2.drawHLine(0, 11, 128);
  int y = 12;
  for (const auto& line : info) {
    y += kRowH;
    u8g2.drawStr(2, y - 2, line.c_str());
  }
  int rows = kRows - static_cast<int>(info.size());
  if (rows < 1) rows = 1;
  int first = selected - rows + 1 > 0 ? selected - rows + 1 : 0;
  for (int i = first; i < static_cast<int>(items.size()) && i < first + rows; i++) {
    int top = y + (i - first) * kRowH;
    if (i == selected) {
      u8g2.setDrawColor(1);
      u8g2.drawBox(0, top, 128, kRowH);
      u8g2.setDrawColor(0);
    }
    scrolled(items[i], top + kRowH - 2, i == selected, nowMs);
    u8g2.setDrawColor(1);
  }
  if (items.empty()) u8g2.drawStr(2, y + kRowH - 2, "Loading...");
}

void Display::playing(const std::string& book, const std::string& chapter, float bookSeconds, float totalSeconds,
                      bool paused, bool skipping, float target, bool loading) {
  u8g2.clearBuffer();
  u8g2.setFont(kSmall);
  u8g2.drawStr(2, 10, clip(book, 21).c_str());
  u8g2.drawStr(2, 23, clip(chapter, 21).c_str());
  float shown = skipping ? target : bookSeconds;
  int filled = totalSeconds > 0 ? static_cast<int>(124 * shown / totalSeconds) : 0;
  u8g2.drawFrame(2, 29, 124, 7);
  u8g2.drawBox(2, 29, filled > 124 ? 124 : filled, 7);
  if (skipping) {
    u8g2.setFont(kBig);
    std::string t = formatClock(target);
    u8g2.drawStr((128 - u8g2.getStrWidth(t.c_str())) / 2, 58, t.c_str());
    return;
  }
  u8g2.drawStr(2, 48, loading ? "..." : paused ? "||" : ">");
  u8g2.drawStr(2, 61, "< Back: hold");  // holding press goes back to the menu
  std::string now = formatClock(bookSeconds), left = "-" + formatClock(totalSeconds - bookSeconds);
  u8g2.drawStr(126 - u8g2.getStrWidth(now.c_str()), 48, now.c_str());
  u8g2.drawStr(126 - u8g2.getStrWidth(left.c_str()), 61, left.c_str());
}

void Display::message(const char* line1, const char* line2) {
  u8g2.clearBuffer();
  u8g2.setFont(kSmall);
  u8g2.drawStr(2, 28, line1);
  u8g2.drawStr(2, 44, line2);
}

void Display::flush(const std::function<void()>& between) {
  for (uint8_t row = 0; row < 8; row++) {
    u8g2.updateDisplayArea(0, row, 16, 1);
    between();
  }
}
