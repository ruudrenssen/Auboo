#include <doctest.h>
#include "buttons.h"

struct Timed {
  uint32_t at;
  Key key;
};

// Runs the decoder every 10 ms from `from` to `to` with the given switch state.
static void run(ButtonDecoder& d, std::vector<Timed>& got, uint32_t from, uint32_t to, bool up, bool down, bool a) {
  for (uint32_t t = from; t < to; t += 10)
    for (Key k : d.update(up, down, a, t)) got.push_back({t, k});
}

TEST_CASE("a short press gives Press on release") {
  ButtonDecoder d;
  std::vector<Timed> got;
  run(d, got, 0, 100, false, false, true);
  CHECK(got.empty());
  run(d, got, 100, 200, false, false, false);
  REQUIRE(got.size() == 1);
  CHECK(got[0].key == Key::Press);
}

TEST_CASE("holding the press gives one Hold and nothing on release") {
  ButtonDecoder d;
  std::vector<Timed> got;
  run(d, got, 0, 700, false, false, true);
  REQUIRE(got.size() == 1);
  CHECK(got[0].key == Key::Hold);
  CHECK(got[0].at == 630);  // 30 ms debounce + 600 ms
  run(d, got, 700, 800, false, false, false);
  CHECK(got.size() == 1);
}

TEST_CASE("holding up repeats after 400 ms, then every 250 ms") {
  ButtonDecoder d;
  std::vector<Timed> got;
  run(d, got, 0, 1000, true, false, false);
  REQUIRE(got.size() == 4);
  CHECK(got[0].at == 30);
  CHECK(got[1].at == 430);
  CHECK(got[2].at == 680);
  CHECK(got[3].at == 930);
  for (auto& g : got) CHECK(g.key == Key::Up);
}

TEST_CASE("a 10 ms bounce is ignored") {
  ButtonDecoder d;
  std::vector<Timed> got;
  run(d, got, 0, 10, false, true, false);
  run(d, got, 10, 200, false, false, false);
  CHECK(got.empty());
}
