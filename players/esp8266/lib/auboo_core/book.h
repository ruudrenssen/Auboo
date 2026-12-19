// An Audiobook as the Device needs it: Track lengths and Chapters.
#pragma once
#include <string>
#include <vector>

struct Chapter {
  std::string title;
  int track = 0;
  float start = 0;     // seconds into the Track
  float duration = 0;  // seconds
};

struct Book {
  std::string id, title;
  std::vector<float> trackSeconds;
  std::vector<Chapter> chapters;  // in play order; may be empty
};

// A place in a book: a Track and seconds into it.
struct Place {
  int track = 0;
  float position = 0;
};
