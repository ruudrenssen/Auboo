// An ESP8266Audio file source that streams over HTTP with an Authorization header
// (the library's own HTTP source can't send one).
#pragma once
#include <AudioFileSource.h>
#include <ESP8266HTTPClient.h>
#include <WiFiClient.h>

class AuthHttpSource : public AudioFileSource {
 public:
  void setToken(const String& token) { token_ = token; }
  bool open(const char* url) override;
  uint32_t read(void* data, uint32_t len) override;
  uint32_t readNonBlock(void* data, uint32_t len) override;
  bool seek(int32_t, int) override { return false; }
  bool close() override;
  bool isOpen() override { return open_; }
  uint32_t getSize() override { return size_; }
  uint32_t getPos() override { return pos_; }
  // True when the stream could not be opened; status() says why (HTTP status, or < 0).
  bool broken() const { return broken_; }
  int status() const { return status_; }

 private:
  WiFiClient client_;
  HTTPClient http_;
  String token_;
  bool open_ = false, broken_ = false;
  uint32_t size_ = 0, pos_ = 0;
  int status_ = 0;
};
