// The Service interface over plain HTTP to AUBOO_URL/api/v1.
#pragma once
#include <ESP8266HTTPClient.h>
#include <WiFiClient.h>
#include "service.h"

class HttpService : public Service {
 public:
  explicit HttpService(const char* baseUrl) : base_(String(baseUrl) + "/api/v1") {}

  Call startPairing(const std::string& name, PairStart& out) override;
  Call pollToken(const std::string& deviceCode, std::string& token, std::string& listener) override;
  void setToken(const std::string& token) override { token_ = token.c_str(); }
  Call libraries(std::vector<LibraryItem>& out) override;
  Call books(const std::string& libraryId, const std::string& cursor, std::vector<BookItem>& out,
             std::string& nextCursor) override;
  Call audiobook(const std::string& id, Book& out) override;
  Call progress(const std::string& id, std::optional<Progress>& out) override;
  Call saveProgress(const std::string& id, const Progress& p) override;
  Call continueFirst(std::optional<ContinueItem>& out) override;
  Call signOut() override;
  // Shorter timeout for saves made while audio plays (the stream buffer holds ~1 s).
  void setQuick(bool quick) { timeoutMs_ = quick ? 1500 : 8000; }

  // The stream URL for a Track, for the audio player.
  String streamUrl(const std::string& id, int track, float startSeconds) const;
  const String& token() const { return token_; }

 private:
  // Sends a request; on the expected status runs parse(stream) and returns Ok if it parsed.
  template <class Parse>
  Call request(const char* method, const String& path, const String& body, int okStatus, Parse parse);
  static Call fromStatus(int status);

  WiFiClient client_;
  String base_, token_;
  uint16_t timeoutMs_ = 8000;
};
