// The Auboo service as the Device uses it. The Device implements it over HTTP;
// tests use a fake.
#pragma once
#include <optional>
#include <string>
#include <vector>
#include "api_types.h"

enum class Call { Ok, Pending, Expired, SlowDown, Unauthorized, Failed };

struct Service {
  virtual Call startPairing(const std::string& name, PairStart& out) = 0;
  virtual Call pollToken(const std::string& deviceCode, std::string& token, std::string& listener) = 0;
  virtual void setToken(const std::string& token) = 0;
  virtual Call libraries(std::vector<LibraryItem>& out) = 0;
  // An empty cursor asks for the first page; nextCursor is empty on the last.
  virtual Call books(const std::string& libraryId, const std::string& cursor, std::vector<BookItem>& out,
                     std::string& nextCursor) = 0;
  virtual Call audiobook(const std::string& id, Book& out) = 0;
  virtual Call progress(const std::string& id, std::optional<Progress>& out) = 0;
  virtual Call saveProgress(const std::string& id, const Progress& p) = 0;
  virtual Call continueFirst(std::optional<ContinueItem>& out) = 0;
  // Forgets this Device on the service (DELETE /session): it leaves the Listener's Players.
  virtual Call signOut() = 0;
  virtual ~Service() = default;
};

struct TokenStore {
  virtual std::string load() = 0;
  virtual void save(const std::string& token) = 0;
  virtual void clear() = 0;
  virtual ~TokenStore() = default;
};
