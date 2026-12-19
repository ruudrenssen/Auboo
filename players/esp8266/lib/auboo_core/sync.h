// When to save the place on the Listener's account, and when to follow another Player.
#pragma once
#include <cstdint>
#include <optional>
#include "book.h"

struct Progress {
  Place place;
  int64_t savedAt = 0;  // Unix seconds, when the Player reached the place
};

class ProgressSync {
 public:
  static constexpr uint32_t everyMs = 30000;

  // A book was opened at the account's place (savedAt 0 when it had none).
  void open(const Progress& remote, uint32_t nowMs);
  // The Device reached a new place at Unix time now.
  void moved(Place place, int64_t now);
  void pause() { now_ = true; }
  // A finished skip, a Track change or leaving the book.
  void urgent() { now_ = true; }
  // The Progress to send now, if any.
  std::optional<Progress> due(uint32_t nowMs);
  void sent(bool ok, uint32_t nowMs);
  // True when another Player saved a newer place that differs by more than 2 s.
  bool shouldJump(const Progress& remote) const;

 private:
  Progress latest_;
  bool unsent_ = false, now_ = false;
  uint32_t lastSendMs_ = 0;
  uint32_t version_ = 0, inFlight_ = 0;
};
