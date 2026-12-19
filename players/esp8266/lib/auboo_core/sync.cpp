#include "sync.h"
#include <cmath>

void ProgressSync::open(const Progress& remote, uint32_t nowMs) {
  latest_ = remote;
  unsent_ = now_ = false;
  lastSendMs_ = nowMs;
}

void ProgressSync::moved(Place place, int64_t now) {
  latest_ = {place, now};
  unsent_ = true;
  version_++;
}

std::optional<Progress> ProgressSync::due(uint32_t nowMs) {
  if (!unsent_) {
    now_ = false;
    return std::nullopt;
  }
  if (!now_ && nowMs - lastSendMs_ < everyMs) return std::nullopt;
  inFlight_ = version_;
  return latest_;
}

void ProgressSync::sent(bool ok, uint32_t nowMs) {
  if (ok && inFlight_ == version_) unsent_ = false;
  now_ = false;
  lastSendMs_ = nowMs;
}

bool ProgressSync::shouldJump(const Progress& remote) const {
  if (remote.savedAt <= latest_.savedAt) return false;
  if (remote.place.track != latest_.place.track) return true;
  return std::fabs(remote.place.position - latest_.place.position) > 2;
}
