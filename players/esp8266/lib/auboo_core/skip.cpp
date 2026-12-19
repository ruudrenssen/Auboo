#include "skip.h"

static float stepSeconds(int count) {
  if (count < 6) return 10;
  if (count < 10) return 60;
  if (count < 14) return 900;
  return 3600;
}

void SkipStepper::step(int dir, uint32_t nowMs) {
  if (!active_) clear();
  if (dir != dir_) count_ = 0;
  dir_ = dir;
  offset_ += dir * stepSeconds(count_);
  count_++;
  last_ = nowMs;
  active_ = true;
}

void SkipStepper::clear() {
  active_ = false;
  offset_ = 0;
  count_ = 0;
  dir_ = 0;
}
