// Pairing with a code on the screen (ADR 0003, RFC 8628 device authorization).
#pragma once
#include <cstdint>
#include <string>
#include "service.h"

class PairingFlow {
 public:
  enum class State { Paired, Requesting, ShowingCode, Error };

  PairingFlow(Service& service, TokenStore& tokens, std::string name);
  State tick(uint32_t nowMs);
  const std::string& userCode() const { return start_.userCode; }
  const std::string& listener() const { return listener_; }
  // The service answered 401: the Device was Unpaired.
  void onUnauthorized();

 private:
  void request(uint32_t nowMs);

  Service& service_;
  TokenStore& tokens_;
  std::string name_, listener_;
  PairStart start_;
  State state_ = State::Requesting;
  bool checkedStore_ = false;
  uint32_t nextMs_ = 0, intervalMs_ = 5000;
};
