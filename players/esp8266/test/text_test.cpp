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

TEST_CASE("clock times for the screen") {
  CHECK(formatClock(0) == "0:00:00");
  CHECK(formatClock(15127.9f) == "4:12:07");
  CHECK(formatClock(-3) == "0:00:00");
  CHECK(formatClock(36000) == "10:00:00");
}

TEST_CASE("query values are percent-encoded") {
  CHECK(urlEncode("abc-_.~09") == "abc-_.~09");
  CHECK(urlEncode("a b+c=/") == "a%20b%2Bc%3D%2F");
}
