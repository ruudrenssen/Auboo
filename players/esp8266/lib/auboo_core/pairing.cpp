#include "pairing.h"

static constexpr uint32_t retryMs = 10000;

PairingFlow::PairingFlow(Service& service, TokenStore& tokens, std::string name)
    : service_(service), tokens_(tokens), name_(std::move(name)) {}

void PairingFlow::request(uint32_t nowMs) {
  if (service_.startPairing(name_, start_) == Call::Ok) {
    state_ = State::ShowingCode;
    intervalMs_ = static_cast<uint32_t>(start_.interval) * 1000;
    nextMs_ = nowMs + intervalMs_;
  } else {
    state_ = State::Error;
    nextMs_ = nowMs + retryMs;
  }
}

PairingFlow::State PairingFlow::tick(uint32_t nowMs) {
  if (!checkedStore_) {
    checkedStore_ = true;
    std::string token = tokens_.load();
    if (!token.empty()) {
      service_.setToken(token);
      state_ = State::Paired;
    }
  }
  switch (state_) {
    case State::Paired:
      break;
    case State::Requesting:
      request(nowMs);
      break;
    case State::Error:
      if (static_cast<int32_t>(nowMs - nextMs_) >= 0) request(nowMs);
      break;
    case State::ShowingCode: {
      if (static_cast<int32_t>(nowMs - nextMs_) < 0) break;
      std::string token;
      switch (service_.pollToken(start_.deviceCode, token, listener_)) {
        case Call::Ok:
          tokens_.save(token);
          service_.setToken(token);
          state_ = State::Paired;
          break;
        case Call::SlowDown:
          intervalMs_ += 5000;
          nextMs_ = nowMs + intervalMs_;
          break;
        case Call::Expired:
          request(nowMs);
          break;
        case Call::Failed:
          nextMs_ = nowMs + retryMs;
          break;
        default:
          nextMs_ = nowMs + intervalMs_;
      }
      break;
    }
  }
  return state_;
}

void PairingFlow::onUnauthorized() {
  tokens_.clear();
  service_.setToken("");
  listener_.clear();
  state_ = State::Requesting;
}
