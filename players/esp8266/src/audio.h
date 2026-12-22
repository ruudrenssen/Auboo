// Plays one Track's MP3 stream to an I2S DAC, or with AUBOO_RX_OUT to the RX-pin line-out.
#pragma once
#include <Arduino.h>

class Audio {
 public:
  void begin();
  // Starts the Track's stream; startSeconds is where the stream begins in the Track.
  bool play(const String& url, const String& token, float startSeconds);
  void stop();
  // Call as often as possible. Returns false once the Track ended or the stream failed.
  bool loop();
  bool running() const { return running_; }
  // True when the stream could not be opened or the decoder gave up.
  bool failed() const { return failed_; }
  // HTTP status of the last stream request (< 0 when the connection failed).
  int status() const;
  // Seconds into the Track that the listener has heard (from the MP3's constant bitrate).
  // Kept after the stream stops, so the end of a Track can be told from a drop.
  float elapsed() const;

 private:
  float heard() const;
  bool running_ = false, failed_ = false;
  float start_ = 0, last_ = 0;
};
