// Skipping with growing steps: 6 x 10 s, 4 x 1 min, 4 x 15 min, then 1 h each.
#pragma once
#include <cstdint>

class SkipStepper {
 public:
  static constexpr uint32_t restMs = 1000;

  // dir: -1 back, +1 forward. Changing direction restarts the steps.
  void step(int dir, uint32_t nowMs);
  bool active() const { return active_; }
  // Seconds to move from where the skip started.
  float offset() const { return offset_; }
  // True once a skip had restMs without a step: time to play at the new place.
  bool settled(uint32_t nowMs) const { return active_ && nowMs - last_ >= restMs; }
  void clear();

 private:
  bool active_ = false;
  float offset_ = 0;
  int count_ = 0, dir_ = 0;
  uint32_t last_ = 0;
};
