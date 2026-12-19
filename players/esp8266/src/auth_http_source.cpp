#include "auth_http_source.h"
#include "log.h"

bool AuthHttpSource::open(const char* url) {
  close();
  broken_ = false;
  pos_ = size_ = 0;
  http_.useHTTP10(true);
  http_.setTimeout(8000);
  if (!http_.begin(client_, url)) {
    status_ = -1;
    broken_ = true;
    return false;
  }
  if (token_.length()) http_.addHeader("Authorization", "Bearer " + token_);
  int status = http_.GET();
  status_ = status;
  LOG("stream -> %d\n", status);
  if (status != 200) {
    http_.end();
    broken_ = true;
    return false;
  }
  int len = http_.getSize();  // -1 for a transcoded stream
  size_ = len > 0 ? len : 0;
  open_ = true;
  return true;
}

uint32_t AuthHttpSource::readNonBlock(void* data, uint32_t len) {
  if (!open_) return 0;
  WiFiClient* s = http_.getStreamPtr();
  if (!s) return 0;
  int avail = s->available();
  if (avail <= 0) {
    // The service closes a transcoded stream at the end of the Track. The app tells
    // an early close (a drop) from the end by comparing the time heard with the Track.
    if (!s->connected()) close();
    return 0;
  }
  uint32_t n = s->read(static_cast<uint8_t*>(data), static_cast<size_t>(avail) < len ? avail : len);
  pos_ += n;
  return n;
}

uint32_t AuthHttpSource::read(void* data, uint32_t len) {
  uint32_t got = 0;
  uint32_t start = millis();
  while (got < len && open_ && millis() - start < 2000) {
    uint32_t n = readNonBlock(static_cast<uint8_t*>(data) + got, len - got);
    got += n;
    if (n == 0) yield();
  }
  return got;
}

bool AuthHttpSource::close() {
  if (open_) http_.end();
  open_ = false;
  return true;
}
