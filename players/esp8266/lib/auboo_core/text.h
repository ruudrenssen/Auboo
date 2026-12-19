// Text and time helpers for a Latin-1 screen and the service's ISO 8601 times.
#pragma once
#include <cstddef>
#include <cstdint>
#include <string>

// Decodes UTF-8; characters outside Latin-1 (and broken bytes) become '?'.
std::string toLatin1(const std::string& utf8);
// At most maxChars characters of a Latin-1 string.
std::string clip(const std::string& latin1, size_t maxChars);

// "2026-12-19T17:00:00Z", with optional fraction and +hh:mm offset. 0 if unreadable.
int64_t parseIsoUtc(const char* text);
std::string toIsoUtc(int64_t unixSeconds);

// "4:12:07" (whole seconds, negative shown as 0).
std::string formatClock(float seconds);
// Percent-encodes everything except A-Z a-z 0-9 - _ . ~
std::string urlEncode(const std::string& value);
