// Keeps the pairing token in flash (LittleFS /token).
#pragma once
#include "service.h"

class FsTokenStore : public TokenStore {
 public:
  void begin();
  std::string load() override;
  void save(const std::string& token) override;
  void clear() override;
};
