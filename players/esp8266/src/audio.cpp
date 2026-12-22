#include "audio.h"
#include <AudioFileSourceBuffer.h>
#include <AudioGeneratorMP3.h>
#include "auth_http_source.h"
#include "config.h"
#include "log.h"
#ifdef AUBOO_RX_OUT
#include <AudioOutputI2SNoDAC.h>
#else
#include <AudioOutputI2S.h>
#endif

static constexpr uint32_t kBufferBytes = 8192;

static AuthHttpSource source;
static AudioFileSourceBuffer* buffer;
static AudioGeneratorMP3 mp3;
#ifdef AUBOO_RX_OUT
static AudioOutputI2SNoDAC out;  // 1-bit audio on RX
#else
static AudioOutputI2S out;  // DAC: BCK GPIO15, LRCK GPIO2, DIN GPIO3 (RX)
#endif

void Audio::begin() { out.SetGain(1.0); }

bool Audio::play(const String& url, const String& token, float startSeconds) {
  stop();
  failed_ = false;
  start_ = last_ = startSeconds;
  source.setToken(token);
  if (!source.open(url.c_str())) {
    failed_ = true;
    return false;
  }
  buffer = new AudioFileSourceBuffer(&source, kBufferBytes);
  if (!mp3.begin(buffer, &out)) {
    stop();
    failed_ = true;
    return false;
  }
  running_ = true;
  return true;
}

void Audio::stop() {
  if (buffer) last_ = heard();
  if (mp3.isRunning()) mp3.stop();
  source.close();
  delete buffer;
  buffer = nullptr;
  running_ = false;
}

bool Audio::loop() {
  if (!running_) return false;
  if (mp3.isRunning() && mp3.loop()) {
    last_ = heard();
    return true;
  }
  last_ = heard();
  failed_ = source.broken();
  LOG("track stopped, failed=%d\n", failed_);
  stop();
  return false;
}

int Audio::status() const { return source.status(); }

float Audio::elapsed() const { return buffer ? heard() : last_; }

float Audio::heard() const {
  if (!buffer) return last_;
  uint32_t fill = buffer->getFillLevel();
  uint32_t heard = source.getPos() > fill ? source.getPos() - fill : 0;
  return start_ + heard * 8.0f / (STREAM_KBPS * 1000.0f);
}
