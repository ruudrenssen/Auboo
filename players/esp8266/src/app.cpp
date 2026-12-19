#include "app.h"
#include <Wire.h>
#include "config.h"
#include "log.h"
#include "net.h"
#include "secrets_guard.h"
#include "text.h"

static constexpr uint32_t kDrawMs = 100, kDrawPlayingMs = 1000, kRetryMs = 3000, kRetryMaxMs = 60000;

static std::string deviceName() {
  char hex[5];
  snprintf(hex, sizeof hex, "%04X", static_cast<unsigned>(ESP.getChipId() & 0xFFFF));
  return std::string("Auboo Monster ") + hex;
}

App::App() : service_(AUBOO_URL), pairing_(service_, tokens_, deviceName()) {}

void App::setup() {
  LOG_BEGIN();
  pinMode(PIN_UP, INPUT_PULLUP);
  pinMode(PIN_DOWN, INPUT_PULLUP);
  pinMode(PIN_A, INPUT_PULLUP);
  Wire.begin(PIN_SDA, PIN_SCL);
  display_.begin();
  tokens_.begin();
  audio_.begin();
  net::begin();
  nav_.showConnecting();
}

bool App::check(Call c) {
  if (c != Call::Unauthorized) return true;
  if (unpairing_) return false;
  // The token is gone, so nothing can be saved: drop the book without another request.
  unpairing_ = true;
  audio_.stop();
  open_ = paused_ = false;
  skip_.clear();
  pairing_.onUnauthorized();
  nav_.setNowPlaying(std::nullopt);
  nav_.setContinue(std::nullopt);
  nav_.showPairing();
  unpairing_ = false;
  return false;
}

void App::loadHome() {
  std::optional<ContinueItem> c;
  if (check(service_.continueFirst(c))) nav_.setContinue(c);
}

float App::bookSeconds() const { return toBookSeconds(book_, place_); }

void App::startAt(Place place) {
  place_ = place;
  float trackLen = place.track < (int)book_.trackSeconds.size() ? book_.trackSeconds[place.track] : 0;
  float start = place.position < trackLen - 1 ? place.position : (trackLen > 1 ? trackLen - 1 : 0);
  loading_ = true;
  draw(millis());
  bool ok = audio_.play(service_.streamUrl(book_.id, place.track, start), service_.token(), start);
  loading_ = false;
  paused_ = false;
  if (ok) {
    problem_.clear();
    retryDelay_ = kRetryMs;
    return;
  }
  int status = audio_.status();
  if (status == 401) {
    check(Call::Unauthorized);
  } else if (status >= 400 && status < 500) {
    // The service refuses this Track (removed, or a bad request): retrying won't help.
    problem_ = "Can't play (" + std::to_string(status) + ")";
    paused_ = true;
  } else {
    problem_ = "Reconnecting...";
    retryAt_ = millis() + retryDelay_;
    retryDelay_ = retryDelay_ * 2 > kRetryMaxMs ? kRetryMaxMs : retryDelay_ * 2;
  }
}

void App::openBook(const std::string& id, uint32_t nowMs) {
  closeBook(nowMs);
  display_.message("Opening...", "");
  display_.flush([] {});
  Book b;
  if (!check(service_.audiobook(id, b))) return;
  std::optional<Progress> p;
  Call got = service_.progress(id, p);
  if (!check(got)) return;
  if (got != Call::Ok || b.trackSeconds.empty()) {
    // Without the account's place the Device would start over and later save that.
    display_.message("Can't open this book", "Check the connection");
    display_.flush([] {});
    delay(1500);
    nav_.showHome();
    return;
  }
  book_ = std::move(b);
  open_ = true;
  problem_.clear();
  Progress at = p ? *p : Progress{};
  at.place = clampToBook(book_, at.place);
  sync_.open(at, nowMs);
  nav_.setNowPlaying(BookItem{book_.id, book_.title});
  nav_.showPlaying();
  startAt(at.place);
}

void App::closeBook(uint32_t nowMs) {
  if (!open_) return;
  audio_.stop();
  sync_.urgent();  // sends only a place the Device itself reached and hasn't saved yet
  save(nowMs);
  open_ = false;
  skip_.clear();
  nav_.setNowPlaying(std::nullopt);
}

void App::pause(uint32_t nowMs) {
  if (audio_.running()) {
    place_.position = audio_.elapsed();
    sync_.moved(place_, net::now());
  }
  audio_.stop();
  paused_ = true;
  sync_.pause();
  save(nowMs);
}

void App::resume(uint32_t nowMs) {
  // Another Player may have moved on while the Device was paused.
  std::optional<Progress> remote;
  if (!check(service_.progress(book_.id, remote))) return;
  if (remote && sync_.shouldJump(*remote)) {
    remote->place = clampToBook(book_, remote->place);
    sync_.open(*remote, nowMs);
    place_ = remote->place;
  }
  startAt(place_);
}

void App::act(const Action& a, uint32_t nowMs) {
  switch (a.kind) {
    case Action::LoadLibraries: {
      std::vector<LibraryItem> libs;
      if (check(service_.libraries(libs))) nav_.setLibraries(libs);
      break;
    }
    case Action::LoadBooks:
    case Action::LoadMoreBooks: {
      if (a.kind == Action::LoadBooks) {
        library_ = a.id;
        nextCursor_.clear();
      }
      std::vector<BookItem> books;
      std::string next;
      if (check(service_.books(library_, nextCursor_, books, next))) {
        nextCursor_ = next;
        nav_.setBooks(books, !next.empty(), a.kind == Action::LoadMoreBooks);
      }
      break;
    }
    case Action::Play:
    case Action::Resume:
      openBook(a.id, nowMs);
      break;
    case Action::TogglePause:
      if (!open_ || skip_.active()) break;
      if (paused_) resume(nowMs);
      else pause(nowMs);
      break;
    case Action::Skip:
      if (!open_) break;
      if (!skip_.active()) {
        skipFrom_ = bookSeconds();
        audio_.stop();
      }
      skip_.step(a.dir, nowMs);
      break;
    case Action::Unpair:
      closeBook(nowMs);  // save the place first
      service_.signOut();
      check(Call::Unauthorized);
      break;
    case Action::None:
      break;
  }
}

void App::save(uint32_t nowMs) {
  if (!open_) return;
  if (auto p = sync_.due(nowMs)) {
    service_.setQuick(audio_.running());
    Call c = service_.saveProgress(book_.id, *p);
    service_.setQuick(false);
    sync_.sent(c == Call::Ok, nowMs);
    check(c);
  }
}

void App::playback(uint32_t nowMs) {
  if (!open_) return;
  if (skip_.active()) {
    if (!skip_.settled(nowMs)) return;
    float total = totalSeconds(book_);
    float target = skipFrom_ + skip_.offset();
    skip_.clear();
    Place to = toPlace(book_, target);
    sync_.moved(to, net::now());
    sync_.urgent();
    if (target >= total) {  // skipped to the end: stop there
      place_ = to;
      paused_ = true;
    } else {
      startAt(to);
    }
    return;
  }
  if (paused_) return;
  if (audio_.running()) {
    if (audio_.loop()) {
      place_.position = audio_.elapsed();
      if (nowMs - lastMoved_ >= 1000) {
        lastMoved_ = nowMs;
        sync_.moved(place_, net::now());
      }
      return;
    }
    float trackLen = book_.trackSeconds[place_.track];
    place_.position = audio_.elapsed();
    if (!audio_.failed() && place_.position >= trackLen - 5) {
      // End of the Track: on to the next one, or stop at the end of the book.
      if (place_.track + 1 < (int)book_.trackSeconds.size()) {
        Place next{place_.track + 1, 0};
        sync_.moved(next, net::now());
        sync_.urgent();
        startAt(next);
      } else {
        place_.position = trackLen;
        sync_.moved(place_, net::now());
        sync_.urgent();
        paused_ = true;
      }
      return;
    }
    LOG("stream dropped at %.1f\n", place_.position);
    retryAt_ = nowMs + kRetryMs;
    return;
  }
  // Not running and not paused: a failed start or a drop. Try again at the same place.
  if (static_cast<int32_t>(nowMs - retryAt_) >= 0 && net::connected()) startAt(place_);
}

void App::draw(uint32_t nowMs) {
  lastDraw_ = nowMs;
  switch (nav_.screen()) {
    case Screen::Connecting:
      display_.connecting(WIFI_SSID);
      break;
    case Screen::Pairing:
      display_.pairing(pairing_.userCode().c_str(), AUBOO_URL, pairState_ == PairingFlow::State::Error);
      break;
    case Screen::Playing: {
      int ch = chapterAt(book_, bookSeconds());
      float target = skip_.active() ? skipFrom_ + skip_.offset() : 0;
      float total = totalSeconds(book_);
      if (target < 0) target = 0;
      if (target > total) target = total;
      std::string line = !problem_.empty() ? problem_ : ch >= 0 ? book_.chapters[ch].title : "";
      display_.playing(book_.title, line, bookSeconds(), total,
                       paused_ || !open_, skip_.active(), target, loading_);
      break;
    }
    case Screen::Info: {
      std::vector<std::string> info{toLatin1(WIFI_SSID) + "  " + net::ip().c_str(), AUBOO_URL,
                                    pairing_.listener().empty() ? "Paired" : "Paired with " + pairing_.listener()};
      display_.list(nav_.listTitle(), nav_.listItems(), nav_.selected(), nowMs, info);
      break;
    }
    default: {
      auto items = nav_.listItems();
      if (nav_.screen() == Screen::Home && nav_.continueItem() && !nav_.nowPlaying() && !items.empty())
        items[0] = "Resume: " + nav_.continueItem()->book.title;
      display_.list(nav_.listTitle(), items, nav_.selected(), nowMs);
    }
  }
  display_.flush([this] {
    if (audio_.running()) audio_.loop();
  });
}

void App::loop() {
  uint32_t nowMs = millis();
  net::loop();

  if (!net::connected()) {
    if (nav_.screen() == Screen::Connecting || !open_) {
      nav_.showConnecting();
      if (nowMs - lastDraw_ >= 500) draw(nowMs);
      return;
    }
  } else if (nav_.screen() == Screen::Connecting) {
    nav_.showPairing();  // the pairing step below goes Home when a token is stored
  }

  if (nav_.screen() == Screen::Pairing) {
    pairState_ = pairing_.tick(nowMs);
    if (pairState_ == PairingFlow::State::Paired) nav_.showHome();
  }

  for (Key k : buttons_.update(!digitalRead(PIN_UP), !digitalRead(PIN_DOWN), !digitalRead(PIN_A), nowMs))
    act(nav_.handle(k), nowMs), draw(nowMs);

  if (nav_.screen() == Screen::Home && lastScreen_ != Screen::Home && !open_) loadHome();
  if (nav_.screen() != lastScreen_) draw(nowMs);
  lastScreen_ = nav_.screen();

  playback(nowMs);
  save(nowMs);

  bool busy = nav_.screen() == Screen::Playing && audio_.running();
  uint32_t every = busy ? kDrawPlayingMs : kDrawMs;
  if (nowMs - lastDraw_ >= every) draw(nowMs);
}
