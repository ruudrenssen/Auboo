#include <doctest.h>
#include "sync.h"

static const int64_t T0 = 1797699600;  // 2026-12-19T17:00:00Z

TEST_CASE("nothing is saved when the place never changed") {
  ProgressSync s;
  s.open({{0, 5}, T0}, 0);
  s.pause();
  CHECK_FALSE(s.due(60000).has_value());
}

TEST_CASE("while playing, the place is saved every 30 s") {
  ProgressSync s;
  s.open({{0, 0}, T0}, 0);
  s.moved({0, 5}, T0 + 5);
  CHECK_FALSE(s.due(29999).has_value());
  auto p = s.due(30000);
  REQUIRE(p.has_value());
  CHECK(p->place.track == 0);
  CHECK(p->place.position == doctest::Approx(5));
  CHECK(p->savedAt == T0 + 5);
  s.sent(true, 30000);
  CHECK_FALSE(s.due(90000).has_value());
}

TEST_CASE("pause and urgent moments save at once") {
  ProgressSync s;
  s.open({{0, 0}, T0}, 0);
  s.moved({0, 8}, T0 + 8);
  s.pause();
  CHECK(s.due(100).has_value());
  s.sent(true, 100);
  s.moved({1, 0}, T0 + 9);
  s.urgent();
  CHECK(s.due(200).has_value());
}

TEST_CASE("a failed save keeps the newest place for the next moment") {
  ProgressSync s;
  s.open({{0, 0}, T0}, 0);
  s.moved({0, 20}, T0 + 20);
  s.urgent();
  REQUIRE(s.due(100).has_value());
  s.sent(false, 100);
  CHECK_FALSE(s.due(200).has_value());  // waits for the next save moment
  s.moved({0, 40}, T0 + 40);
  s.urgent();
  auto p = s.due(300);
  REQUIRE(p.has_value());
  CHECK(p->place.position == doctest::Approx(40));
  CHECK(p->savedAt == T0 + 40);
}

TEST_CASE("a place that moved while a save was on its way stays unsent") {
  ProgressSync s;
  s.open({{0, 0}, T0}, 0);
  s.moved({0, 10}, T0 + 10);
  s.urgent();
  REQUIRE(s.due(100).has_value());
  s.moved({0, 11}, T0 + 11);
  s.sent(true, 150);
  s.urgent();
  auto p = s.due(200);
  REQUIRE(p.has_value());
  CHECK(p->place.position == doctest::Approx(11));
}

TEST_CASE("jump to another Player's newer place") {
  ProgressSync s;
  s.open({{0, 0}, T0}, 0);
  s.moved({0, 100}, T0 + 100);
  CHECK(s.shouldJump({{0, 400}, T0 + 120}));
  CHECK(s.shouldJump({{1, 100}, T0 + 120}));
  CHECK_FALSE(s.shouldJump({{0, 400}, T0 + 50}));
  CHECK_FALSE(s.shouldJump({{0, 101}, T0 + 120}));
}
