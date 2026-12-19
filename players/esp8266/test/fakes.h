// Test doubles for the service and the token store.
#pragma once
#include <deque>
#include "service.h"

struct FakeService : Service {
  int starts = 0, polls = 0;
  std::deque<Call> pollReplies;
  std::string nextCode = "KDTW-MBQZ";
  Call startReply = Call::Ok;

  Call startPairing(const std::string&, PairStart& out) override {
    starts++;
    out = {"dev" + std::to_string(starts), nextCode, 600, 5};
    return startReply;
  }
  Call pollToken(const std::string&, std::string& token, std::string& listener) override {
    polls++;
    Call c = pollReplies.empty() ? Call::Pending : pollReplies.front();
    if (!pollReplies.empty()) pollReplies.pop_front();
    if (c == Call::Ok) {
      token = "tok";
      listener = "Rudy";
    }
    return c;
  }
  void setToken(const std::string&) override {}
  Call libraries(std::vector<LibraryItem>&) override { return Call::Failed; }
  Call books(const std::string&, const std::string&, std::vector<BookItem>&, std::string&) override { return Call::Failed; }
  Call audiobook(const std::string&, Book&) override { return Call::Failed; }
  Call progress(const std::string&, std::optional<Progress>&) override { return Call::Failed; }
  Call saveProgress(const std::string&, const Progress&) override { return Call::Failed; }
  Call continueFirst(std::optional<ContinueItem>&) override { return Call::Failed; }
  Call signOut() override { return Call::Ok; }
};

struct FakeTokens : TokenStore {
  std::string token;
  std::string load() override { return token; }
  void save(const std::string& t) override { token = t; }
  void clear() override { token.clear(); }
};
