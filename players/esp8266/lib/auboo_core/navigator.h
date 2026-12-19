// Which screen is showing and what each key does there. It asks the app to load
// or play things through Actions and never talks to the service itself.
#pragma once
#include <optional>
#include <string>
#include <vector>
#include "api_types.h"
#include "buttons.h"

enum class Screen { Connecting, Pairing, Home, Libraries, Books, Playing, Info };

struct Action {
  enum Kind { None, LoadLibraries, LoadBooks, LoadMoreBooks, Play, Resume, TogglePause, Skip, Unpair } kind = None;
  std::string id;
  int dir = 0;
};

class Navigator {
 public:
  // At most this many books are kept; older pages are let go (memory).
  static constexpr size_t kMaxBooks = 40, kDropBooks = 20;

  Screen screen() const { return screen_; }
  int selected() const { return selected_; }
  Action handle(Key key);

  void setContinue(std::optional<ContinueItem> item) { continue_ = std::move(item); }
  const std::optional<ContinueItem>& continueItem() const { return continue_; }
  void setLibraries(std::vector<LibraryItem> libraries);
  void setBooks(std::vector<BookItem> books, bool hasMore, bool append);
  void setNowPlaying(std::optional<BookItem> book) { nowPlaying_ = std::move(book); }
  const std::optional<BookItem>& nowPlaying() const { return nowPlaying_; }

  void showConnecting() { go(Screen::Connecting); }
  void showPairing() { go(Screen::Pairing); }
  void showHome() { go(Screen::Home); }
  void showPlaying() { go(Screen::Playing); }

  std::vector<std::string> homeItems() const;
  // The rows of the list on the current screen (Home, Libraries, Books or Info).
  std::vector<std::string> listItems() const;
  // The title for the current list screen.
  std::string listTitle() const;

 private:
  void go(Screen s);
  void back();  // one level up: Books -> Libraries -> Home
  int rows() const { return static_cast<int>(listItems().size()); }

  Screen screen_ = Screen::Connecting;
  int selected_ = 0, librarySelected_ = 0;
  std::optional<ContinueItem> continue_;
  std::optional<BookItem> nowPlaying_;
  std::vector<LibraryItem> libraries_;
  std::vector<BookItem> books_;
  bool hasMore_ = false, dropped_ = false;  // dropped_: earlier pages were let go
};
