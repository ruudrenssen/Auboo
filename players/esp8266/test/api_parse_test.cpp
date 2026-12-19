#include <doctest.h>
#include <sstream>
#include "api_parse.h"

static std::istringstream in(const char* s) { return std::istringstream(s); }

TEST_CASE("pairing request") {
  auto s = in(R"({"deviceCode":"d","userCode":"KDTW-MBQZ","verificationUri":"/pair","verificationUriComplete":"/pair?code=KDTW-MBQZ","expiresIn":600,"interval":5})");
  PairStart p;
  REQUIRE(parsePairStart(s, p));
  CHECK(p.deviceCode == "d");
  CHECK(p.userCode == "KDTW-MBQZ");
  CHECK(p.expiresIn == 600);
  CHECK(p.interval == 5);
}

TEST_CASE("pairing token") {
  auto s = in(R"({"token":"tok","player":{"id":"p1","kind":"device","name":"Auboo Monster 3F2A"},"listener":{"id":"l1","name":"Rudy","admin":true}})");
  std::string token, listener;
  REQUIRE(parsePairToken(s, token, listener));
  CHECK(token == "tok");
  CHECK(listener == "Rudy");
}

TEST_CASE("libraries") {
  auto s = in(R"({"libraries":[{"id":"a","name":"Fiction","audiobookCount":3,"scanning":false},{"id":"b","name":"Kids","audiobookCount":1,"scanning":true}]})");
  std::vector<LibraryItem> libs;
  REQUIRE(parseLibraries(s, libs));
  REQUIRE(libs.size() == 2);
  CHECK(libs[1].id == "b");
  CHECK(libs[1].name == "Kids");
}

TEST_CASE("a page of books") {
  auto s = in(R"({"audiobooks":[{"id":"x","libraryId":"a","title":"The Hobbit","authors":["Tolkien"],"durationSeconds":1,"hasCover":true},{"id":"y","libraryId":"a","title":"Dune","authors":[],"durationSeconds":2,"hasCover":false}],"nextCursor":"c2"})");
  std::vector<BookItem> books;
  std::string next;
  REQUIRE(parseBooksPage(s, books, next));
  REQUIRE(books.size() == 2);
  CHECK(books[0].title == "The Hobbit");
  CHECK(next == "c2");
  auto last = in(R"({"audiobooks":[],"nextCursor":null})");
  REQUIRE(parseBooksPage(last, books, next));
  CHECK(books.empty());
  CHECK(next.empty());
}

TEST_CASE("one audiobook with Tracks and Chapters") {
  auto s = in(R"({"id":"x","libraryId":"a","title":"The Hobbit","authors":["Tolkien"],"durationSeconds":350,"hasCover":true,
    "description":"Long text","series":{"id":"s","name":"Middle-earth"},"sizeBytes":123,
    "tracks":[{"index":0,"fileName":"1.mp3","durationSeconds":100,"sizeBytes":1,"mimeType":"audio/mpeg","browserPlayable":true},
              {"index":1,"fileName":"2.mp3","durationSeconds":200,"sizeBytes":1,"mimeType":"audio/mpeg","browserPlayable":true},
              {"index":2,"fileName":"3.mp3","durationSeconds":50,"sizeBytes":1,"mimeType":"audio/mpeg","browserPlayable":true}],
    "chapters":[{"index":0,"title":"A","trackIndex":0,"startSeconds":0,"durationSeconds":100},
                {"index":1,"title":"B","trackIndex":1,"startSeconds":0,"durationSeconds":120},
                {"index":2,"title":"Caf\u00e9","trackIndex":1,"startSeconds":120,"durationSeconds":80},
                {"index":3,"title":"D","trackIndex":2,"startSeconds":0,"durationSeconds":50}]})");
  Book b;
  REQUIRE(parseAudiobook(s, b));
  CHECK(b.id == "x");
  CHECK(b.title == "The Hobbit");
  REQUIRE(b.trackSeconds.size() == 3);
  CHECK(b.trackSeconds[1] == doctest::Approx(200));
  REQUIRE(b.chapters.size() == 4);
  CHECK(b.chapters[2].track == 1);
  CHECK(b.chapters[2].start == doctest::Approx(120));
  CHECK(b.chapters[2].title == "Caf\xE9");
}

TEST_CASE("progress") {
  std::optional<Progress> p;
  auto none = in(R"({"progress":null})");
  REQUIRE(parseProgress(none, p));
  CHECK_FALSE(p.has_value());
  auto some = in(R"({"progress":{"track":1,"position":30.5,"savedAt":"2026-12-19T17:00:00Z"}})");
  REQUIRE(parseProgress(some, p));
  REQUIRE(p.has_value());
  CHECK(p->place.track == 1);
  CHECK(p->place.position == doctest::Approx(30.5));
  CHECK(p->savedAt == 1797699600);
  CHECK(parseIsoUtc("2026-12-19T17:00:00Z") == 1797699600);
  CHECK(parseIsoUtc("2026-12-19T17:00:00.123456789Z") == 1797699600);
  CHECK(parseIsoUtc("2026-12-19T18:00:00+01:00") == 1797699600);
  CHECK(toIsoUtc(1797699600) == "2026-12-19T17:00:00Z");
}

TEST_CASE("continue listening") {
  std::optional<ContinueItem> c;
  auto empty = in(R"({"audiobooks":[]})");
  REQUIRE(parseContinueFirst(empty, c));
  CHECK_FALSE(c.has_value());
  auto one = in(R"({"audiobooks":[{"audiobook":{"id":"x","libraryId":"a","title":"The Hobbit","authors":[],"durationSeconds":9,"hasCover":false},
    "progress":{"track":2,"position":7,"savedAt":"2026-12-19T17:00:00Z"},"bookSeconds":307}]})");
  REQUIRE(parseContinueFirst(one, c));
  REQUIRE(c.has_value());
  CHECK(c->book.id == "x");
  CHECK(c->progress.place.track == 2);
}

TEST_CASE("progress body") {
  CHECK(progressBody({{1, 30.5f}, 1797699600}) == R"({"track":1,"position":30.5,"savedAt":"2026-12-19T17:00:00Z"})");
}

TEST_CASE("malformed replies are refused") {
  PairStart p;
  std::vector<LibraryItem> libs;
  Book b;
  std::optional<Progress> pr;
  auto a = in("{oops"), c = in("[1,2"), d = in(""), e = in("{\"progress\":");
  CHECK_FALSE(parsePairStart(a, p));
  CHECK_FALSE(parseLibraries(c, libs));
  CHECK_FALSE(parseAudiobook(d, b));
  CHECK_FALSE(parseProgress(e, pr));
}

TEST_CASE("without a clock the service picks the save time") {
  CHECK(progressBody({{0, 12}, 0}) == R"({"track":0,"position":12})");
}

TEST_CASE("too many Chapters to keep in memory are left out") {
  std::string json = R"({"id":"x","title":"Long","tracks":[{"durationSeconds":10000}],"chapters":[)";
  for (int i = 0; i <= (int)kMaxChapters; i++) {
    if (i) json += ",";
    json += R"({"title":"Chapter","trackIndex":0,"startSeconds":)" + std::to_string(i) + R"(,"durationSeconds":1})";
  }
  json += "]}";
  std::istringstream s(json);
  Book b;
  REQUIRE(parseAudiobook(s, b));
  CHECK(b.chapters.empty());
  CHECK(b.trackSeconds.size() == 1);
}

TEST_CASE("Chapter titles are kept short") {
  auto s = in(R"({"id":"x","title":"T","tracks":[{"durationSeconds":1}],"chapters":[{"title":"A very long chapter title that goes on and on","trackIndex":0,"startSeconds":0,"durationSeconds":1}]})");
  Book b;
  REQUIRE(parseAudiobook(s, b));
  CHECK(b.chapters[0].title.size() == 32);
}
