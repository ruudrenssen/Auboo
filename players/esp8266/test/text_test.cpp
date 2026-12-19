#include <doctest.h>
#include "text.h"

TEST_CASE("UTF-8 becomes Latin-1 with ? for the rest") {
  CHECK(toLatin1("Caf\xC3\xA9") == "Caf\xE9");
  CHECK(toLatin1("\xC5\x8Ckami \xF0\x9F\x90\xBA") == "?kami ?");
  CHECK(toLatin1("plain") == "plain");
  CHECK(toLatin1("bad \xC3") == "bad ?");
}

TEST_CASE("clip keeps whole characters") {
  std::string title(60, 'x');
  CHECK(clip(title, 48).size() == 48);
  CHECK(clip("short", 48) == "short");
}
