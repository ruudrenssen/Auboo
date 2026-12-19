// What the Device keeps from the service's replies.
#pragma once
#include <string>
#include "book.h"
#include "sync.h"

struct PairStart {
  std::string deviceCode, userCode;
  int expiresIn = 0, interval = 5;
};

struct LibraryItem {
  std::string id, name;
};

struct BookItem {
  std::string id, title;
};

struct ContinueItem {
  BookItem book;
  Progress progress;
};
