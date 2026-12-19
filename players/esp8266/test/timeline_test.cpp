#include <doctest.h>
#include "timeline.h"

static Book sample() {
  Book b;
  b.id = "b1";
  b.title = "Sample";
  b.trackSeconds = {100, 200, 50};
  b.chapters = {{"A", 0, 0, 100}, {"B", 1, 0, 120}, {"C", 1, 120, 80}, {"D", 2, 0, 50}};
  return b;
}

static void checkPlace(Place p, int track, float position) {
  CHECK(p.track == track);
  CHECK(p.position == doctest::Approx(position));
}

TEST_CASE("book seconds and places convert both ways") {
  Book b = sample();
  CHECK(totalSeconds(b) == doctest::Approx(350));
  CHECK(toBookSeconds(b, {1, 30}) == doctest::Approx(130));
  checkPlace(toPlace(b, 130), 1, 30);
  checkPlace(toPlace(b, 100), 1, 0);
}

TEST_CASE("places are clamped to the book") {
  Book b = sample();
  checkPlace(toPlace(b, -5), 0, 0);
  checkPlace(toPlace(b, 999), 2, 50);
}

TEST_CASE("chapter at a time") {
  Book b = sample();
  CHECK(chapterAt(b, 0) == 0);
  CHECK(chapterAt(b, 219.9f) == 1);
  CHECK(chapterAt(b, 220) == 2);
  CHECK(chapterAt(b, 349) == 3);
}

TEST_CASE("no chapter when there are none or before the first") {
  Book b = sample();
  b.chapters.clear();
  CHECK(chapterAt(b, 10) == -1);
  b.chapters = {{"Late", 0, 20, 80}};
  CHECK(chapterAt(b, 5) == -1);
  CHECK(chapterAt(b, 25) == 0);
}

TEST_CASE("a saved place that doesn't fit the book is brought inside it") {
  Book b = sample();
  checkPlace(clampToBook(b, {7, 10}), 2, 50);
  checkPlace(clampToBook(b, {1, 999}), 1, 200);
  checkPlace(clampToBook(b, {-1, 5}), 0, 0);
  checkPlace(clampToBook(b, {0, -3}), 0, 0);
  checkPlace(clampToBook(b, {1, 30}), 1, 30);
}
