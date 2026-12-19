// Turns the 3-way switch's raw states into keys: debounce, auto-repeat and hold.
#pragma once
#include <cstdint>
#include <vector>

enum class Key { Up, Down, Press, Hold };

class ButtonDecoder {
 public:
  static constexpr uint32_t debounceMs = 30, repeatFirstMs = 400, repeatEveryMs = 250, holdMs = 600;

  // Pass true for each direction that is pressed right now.
  std::vector<Key> update(bool up, bool down, bool a, uint32_t nowMs);

 private:
  struct Button {
    bool raw = false, stable = false, held = false;
    uint32_t rawSince = 0, stableSince = 0, nextRepeat = 0;
  };
  // True when the button's debounced state changed in this update.
  static bool settle(Button& b, bool pressed, uint32_t nowMs);
  void direction(Button& b, bool pressed, Key key, uint32_t nowMs, std::vector<Key>& out);

  Button up_, down_, a_;
};
