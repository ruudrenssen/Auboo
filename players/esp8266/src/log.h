// Debug logging on Serial1 (GPIO2). RX carries audio, so Serial is never used.
#pragma once
#include <Arduino.h>
#if defined(AUBOO_DEBUG) && !defined(AUBOO_DAC)
#define LOG(...) Serial1.printf(__VA_ARGS__)
#define LOG_BEGIN() Serial1.begin(115200)
#else
#define LOG(...) \
  do {           \
  } while (0)
#define LOG_BEGIN() \
  do {              \
  } while (0)
#endif
