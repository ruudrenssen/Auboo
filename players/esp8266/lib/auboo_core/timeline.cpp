#include "timeline.h"

float totalSeconds(const Book& book) {
  float total = 0;
  for (float s : book.trackSeconds) total += s;
  return total;
}

static float trackStart(const Book& book, int track) {
  float start = 0;
  for (int i = 0; i < track && i < (int)book.trackSeconds.size(); i++) start += book.trackSeconds[i];
  return start;
}

float toBookSeconds(const Book& book, Place place) { return trackStart(book, place.track) + place.position; }

Place toPlace(const Book& book, float bookSeconds) {
  if (book.trackSeconds.empty()) return {};
  if (bookSeconds < 0) bookSeconds = 0;
  float start = 0;
  for (int i = 0; i < (int)book.trackSeconds.size(); i++) {
    float len = book.trackSeconds[i];
    if (bookSeconds < start + len) return {i, bookSeconds - start};
    start += len;
  }
  int last = (int)book.trackSeconds.size() - 1;
  return {last, book.trackSeconds[last]};
}

int chapterAt(const Book& book, float bookSeconds) {
  int found = -1;
  for (int i = 0; i < (int)book.chapters.size(); i++) {
    const Chapter& c = book.chapters[i];
    if (trackStart(book, c.track) + c.start <= bookSeconds) found = i;
    else break;
  }
  return found;
}

Place clampToBook(const Book& book, Place place) {
  if (book.trackSeconds.empty() || place.track < 0) return {};
  int last = (int)book.trackSeconds.size() - 1;
  if (place.track > last) return {last, book.trackSeconds[last]};
  float len = book.trackSeconds[place.track];
  if (place.position < 0) place.position = 0;
  if (place.position > len) place.position = len;
  return place;
}
