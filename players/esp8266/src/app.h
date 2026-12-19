// Wires the core logic (lib/auboo_core) to the Monster's hardware and the service.
#pragma once
#include <Arduino.h>
#include "audio.h"
#include "buttons.h"
#include "display.h"
#include "http_service.h"
#include "navigator.h"
#include "pairing.h"
#include "skip.h"
#include "sync.h"
#include "timeline.h"
#include "token_store_fs.h"

class App {
 public:
  App();
  void setup();
  void loop();

 private:
  void act(const Action& a, uint32_t nowMs);
  bool check(Call c);  // false (and back to pairing) on Unauthorized
  void loadHome();
  void openBook(const std::string& id, uint32_t nowMs);
  void closeBook(uint32_t nowMs);
  void startAt(Place place);
  void pause(uint32_t nowMs);
  void resume(uint32_t nowMs);
  void playback(uint32_t nowMs);
  void save(uint32_t nowMs);
  float bookSeconds() const;
  void draw(uint32_t nowMs);

  HttpService service_;
  FsTokenStore tokens_;
  PairingFlow pairing_;
  Navigator nav_;
  ButtonDecoder buttons_;
  SkipStepper skip_;
  ProgressSync sync_;
  Audio audio_;
  Display display_;

  Book book_;
  bool open_ = false, paused_ = false, loading_ = false, unpairing_ = false;
  std::string problem_;  // shown instead of the chapter line when a book can't play
  uint32_t retryDelay_ = 3000;
  Place place_;        // where the listener is in the open book
  float skipFrom_ = 0;  // book seconds when the current skip began
  uint32_t retryAt_ = 0, lastMoved_ = 0, lastDraw_ = 0;
  std::string library_, nextCursor_;
  Screen lastScreen_ = Screen::Connecting;
  PairingFlow::State pairState_ = PairingFlow::State::Requesting;
};
