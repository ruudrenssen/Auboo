#include <doctest.h>
#include "skip.h"

static uint32_t walk(SkipStepper& s, int dir, int steps, uint32_t t) {
  for (int i = 0; i < steps; i++, t += 100) s.step(dir, t);
  return t - 100;
}

TEST_CASE("forward steps grow 10 s, 1 min, 15 min, then 1 h") {
  SkipStepper s;
  uint32_t t = walk(s, +1, 6, 0);
  CHECK(s.offset() == doctest::Approx(60));
  s.step(+1, t + 100);
  CHECK(s.offset() == doctest::Approx(120));
  SkipStepper s2;
  t = walk(s2, +1, 14, 0);
  CHECK(s2.offset() == doctest::Approx(3900));
  s2.step(+1, t + 100);
  CHECK(s2.offset() == doctest::Approx(7500));
}

TEST_CASE("changing direction restarts the steps but keeps the offset") {
  SkipStepper s;
  uint32_t t = walk(s, -1, 3, 0);
  CHECK(s.offset() == doctest::Approx(-30));
  s.step(+1, t + 100);
  CHECK(s.offset() == doctest::Approx(-20));
}

TEST_CASE("a skip settles after 1 s of rest") {
  SkipStepper s;
  CHECK_FALSE(s.active());
  CHECK_FALSE(s.settled(5000));
  uint32_t t = walk(s, +1, 7, 0);
  CHECK(s.active());
  CHECK_FALSE(s.settled(t + 999));
  CHECK(s.settled(t + 1000));
  s.clear();
  CHECK_FALSE(s.active());
  s.step(+1, t + 2000);
  CHECK(s.offset() == doctest::Approx(10));
}
