#include "navigator.h"

static const char* const kNowPlaying = "Now playing";
static const char* const kResume = "Resume";
static const char* const kLibraries = "Libraries";
static const char* const kInfo = "Pairing / Wi-Fi info";
static const char* const kUnpair = "Unpair this Device";
static const char* const kBack = "< Back";

// Every list below Home starts with a Back row.
static bool hasBack(Screen s) { return s == Screen::Libraries || s == Screen::Books || s == Screen::Info; }

void Navigator::go(Screen s) {
  screen_ = s;
  // Lists open on their first real row; Info opens on Back so Unpair is never one press away.
  selected_ = hasBack(s) && s != Screen::Info ? 1 : 0;
}

void Navigator::back() {
  if (screen_ == Screen::Books) {
    go(Screen::Libraries);
    selected_ = librarySelected_ + 1;
  } else {
    go(Screen::Home);
  }
}

void Navigator::setLibraries(std::vector<LibraryItem> libraries) {
  libraries_ = std::move(libraries);
  if (screen_ == Screen::Libraries) selected_ = libraries_.empty() ? 0 : 1;
}

void Navigator::setBooks(std::vector<BookItem> books, bool hasMore, bool append) {
  if (append) {
    books_.insert(books_.end(), books.begin(), books.end());
    while (books_.size() > kMaxBooks) {
      books_.erase(books_.begin(), books_.begin() + kDropBooks);
      if (screen_ == Screen::Books) selected_ = selected_ > (int)kDropBooks + 1 ? selected_ - (int)kDropBooks : 1;
      dropped_ = true;
    }
  } else {
    dropped_ = false;
    books_ = std::move(books);
    if (screen_ == Screen::Books) selected_ = books_.empty() ? 0 : 1;
  }
  hasMore_ = hasMore;
}

std::vector<std::string> Navigator::homeItems() const {
  std::vector<std::string> items;
  if (nowPlaying_) items.push_back(kNowPlaying);
  else if (continue_) items.push_back(kResume);
  items.push_back(kLibraries);
  items.push_back(kInfo);
  return items;
}

std::vector<std::string> Navigator::listItems() const {
  std::vector<std::string> items;
  if (hasBack(screen_)) items.push_back(kBack);
  switch (screen_) {
    case Screen::Home:
      return homeItems();
    case Screen::Libraries:
      for (auto& l : libraries_) items.push_back(l.name);
      break;
    case Screen::Books:
      for (auto& b : books_) items.push_back(b.title);
      break;
    case Screen::Info:
      items.push_back(kUnpair);
      break;
    default:
      break;
  }
  return items;
}

std::string Navigator::listTitle() const {
  switch (screen_) {
    case Screen::Home:
      return "Auboo";
    case Screen::Libraries:
      return kLibraries;
    case Screen::Books:
      return librarySelected_ < (int)libraries_.size() ? libraries_[librarySelected_].name : "";
    case Screen::Info:
      return kInfo;
    default:
      return "";
  }
}

Action Navigator::handle(Key key) {
  Action a;
  if (screen_ == Screen::Connecting || screen_ == Screen::Pairing) return a;

  if (screen_ == Screen::Playing) {
    if (key == Key::Press) a.kind = Action::TogglePause;
    else if (key == Key::Up) a = {Action::Skip, "", -1};
    else if (key == Key::Down) a = {Action::Skip, "", +1};
    else if (key == Key::Hold) go(Screen::Home);
    return a;
  }

  int n = rows();
  if (key == Key::Up) {
    if (selected_ == 1 && screen_ == Screen::Books && dropped_) {
      // The pages above were let go and can't be fetched backwards: start the list over.
      a = {Action::LoadBooks, libraries_[librarySelected_].id, 0};
      books_.clear();
      hasMore_ = dropped_ = false;
      selected_ = 0;
    } else if (selected_ > 0) {
      selected_--;
    }
    return a;
  }
  if (key == Key::Down) {
    if (selected_ < n - 1) selected_++;
    else if (screen_ == Screen::Books && hasMore_) a.kind = Action::LoadMoreBooks;
    return a;
  }
  if (key == Key::Hold) {
    back();
    return a;
  }
  // Press
  if (n == 0) return a;
  if (hasBack(screen_) && selected_ == 0) {
    back();
    return a;
  }
  switch (screen_) {
    case Screen::Home: {
      std::string item = homeItems()[selected_];
      if (item == kNowPlaying) go(Screen::Playing);
      else if (item == kResume) {
        a.kind = Action::Resume;
        a.id = continue_->book.id;
        go(Screen::Playing);
      } else if (item == kLibraries) {
        a.kind = Action::LoadLibraries;
        go(Screen::Libraries);
      } else {
        go(Screen::Info);
      }
      break;
    }
    case Screen::Libraries:
      librarySelected_ = selected_ - 1;
      a = {Action::LoadBooks, libraries_[librarySelected_].id, 0};
      books_.clear();
      hasMore_ = false;
      go(Screen::Books);
      break;
    case Screen::Books:
      a = {Action::Play, books_[selected_ - 1].id, 0};
      go(Screen::Playing);
      break;
    case Screen::Info:
      a.kind = Action::Unpair;
      break;
    default:
      break;
  }
  return a;
}
