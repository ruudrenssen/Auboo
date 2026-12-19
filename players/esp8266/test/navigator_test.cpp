#include <doctest.h>
#include "navigator.h"

using K = Action::Kind;

static std::optional<ContinueItem> hobbit() { return ContinueItem{{"h", "The Hobbit"}, {{0, 5}, 1}}; }

static void down(Navigator& n, int times) {
  for (int i = 0; i < times; i++) n.handle(Key::Down);
}

TEST_CASE("home lists Resume only when there is something to resume") {
  Navigator n;
  n.showHome();
  CHECK(n.homeItems() == std::vector<std::string>{"Libraries", "Pairing / Wi-Fi info"});
  n.setContinue(hobbit());
  CHECK(n.homeItems() == std::vector<std::string>{"Resume", "Libraries", "Pairing / Wi-Fi info"});
}

TEST_CASE("Now playing goes back without restarting the stream") {
  Navigator n;
  n.showHome();
  n.setContinue(hobbit());
  n.setNowPlaying(BookItem{"h", "The Hobbit"});
  CHECK(n.homeItems().front() == "Now playing");
  CHECK(n.handle(Key::Press).kind == K::None);
  CHECK(n.screen() == Screen::Playing);
}

TEST_CASE("Resume, Libraries, a library and a book") {
  Navigator n;
  n.showHome();
  n.setContinue(hobbit());
  CHECK(n.handle(Key::Press).kind == K::Resume);
  CHECK(n.screen() == Screen::Playing);
  n.handle(Key::Hold);
  CHECK(n.screen() == Screen::Home);
  down(n, 1);
  CHECK(n.handle(Key::Press).kind == K::LoadLibraries);
  CHECK(n.screen() == Screen::Libraries);
  n.setLibraries({{"a", "Fiction"}, {"b", "Kids"}});
  down(n, 1);
  Action a = n.handle(Key::Press);
  CHECK(a.kind == K::LoadBooks);
  CHECK(a.id == "b");
  CHECK(n.screen() == Screen::Books);
  n.setBooks({{"x", "Dune"}}, false, false);
  a = n.handle(Key::Press);
  CHECK(a.kind == K::Play);
  CHECK(a.id == "x");
  CHECK(n.screen() == Screen::Playing);
}

TEST_CASE("playing controls") {
  Navigator n;
  n.setNowPlaying(BookItem{"x", "Dune"});
  n.showPlaying();
  CHECK(n.handle(Key::Press).kind == K::TogglePause);
  Action a = n.handle(Key::Down);
  CHECK(a.kind == K::Skip);
  CHECK(a.dir == 1);
  CHECK(n.handle(Key::Up).dir == -1);
  n.handle(Key::Hold);
  CHECK(n.screen() == Screen::Home);
}

TEST_CASE("hold goes back one level in lists") {
  Navigator n;
  n.showHome();
  n.handle(Key::Press);  // Libraries
  n.setLibraries({{"a", "Fiction"}});
  n.handle(Key::Press);
  CHECK(n.screen() == Screen::Books);
  n.handle(Key::Hold);
  CHECK(n.screen() == Screen::Libraries);
  n.handle(Key::Hold);
  CHECK(n.screen() == Screen::Home);
}

TEST_CASE("more books load at the end of the list") {
  Navigator n;
  n.showHome();
  n.handle(Key::Press);
  n.setLibraries({{"a", "Fiction"}});
  n.handle(Key::Press);
  n.setBooks({{"1", "One"}, {"2", "Two"}}, true, false);
  CHECK(n.handle(Key::Down).kind == K::None);
  CHECK(n.handle(Key::Down).kind == K::LoadMoreBooks);
  n.setBooks({{"3", "Three"}}, false, true);
  CHECK(n.selected() == 2);  // row 0 is Back
  n.handle(Key::Down);
  CHECK(n.selected() == 3);
  CHECK(n.handle(Key::Down).kind == K::None);
}

TEST_CASE("pairing and unpairing") {
  Navigator n;
  n.showHome();
  n.showPairing();
  CHECK(n.screen() == Screen::Pairing);
  CHECK(n.handle(Key::Press).kind == K::None);
  n.showHome();
  down(n, 1);
  n.handle(Key::Press);
  CHECK(n.screen() == Screen::Info);
  CHECK(n.listItems() == std::vector<std::string>{"< Back", "Unpair this Device"});
  CHECK(n.selected() == 0);  // starts on Back, not on Unpair
  CHECK(n.handle(Key::Press).kind == K::None);
  CHECK(n.screen() == Screen::Home);
  down(n, 1);
  n.handle(Key::Press);
  down(n, 1);
  CHECK(n.handle(Key::Press).kind == K::Unpair);
}

static std::vector<BookItem> page(int from, int n) {
  std::vector<BookItem> v;
  for (int i = from; i < from + n; i++) v.push_back({std::to_string(i), "Book " + std::to_string(i)});
  return v;
}

TEST_CASE("only two pages of books are kept; going above them starts over") {
  Navigator n;
  n.showHome();
  n.handle(Key::Press);
  n.setLibraries({{"a", "Fiction"}});
  n.handle(Key::Press);
  n.setBooks(page(0, 20), true, false);
  down(n, 19);
  CHECK(n.handle(Key::Down).kind == K::LoadMoreBooks);
  n.setBooks(page(20, 20), true, true);
  down(n, 20);
  CHECK(n.handle(Key::Down).kind == K::LoadMoreBooks);
  n.setBooks(page(40, 20), true, true);
  CHECK(n.listItems().size() == 41);  // Back + 40 books
  CHECK(n.listItems()[1] == "Book 20");
  CHECK(n.listItems()[n.selected()] == "Book 39");
  down(n, 1);
  CHECK(n.listItems()[n.selected()] == "Book 40");
  for (int i = 0; i < 20; i++) n.handle(Key::Up);
  CHECK(n.listItems()[n.selected()] == "Book 20");
  Action a = n.handle(Key::Up);
  CHECK(a.kind == K::LoadBooks);
  CHECK(a.id == "a");
}

TEST_CASE("Libraries and book lists start with a Back row") {
  Navigator n;
  n.showHome();
  n.handle(Key::Press);  // Libraries
  n.setLibraries({{"a", "Fiction"}, {"b", "Kids"}});
  CHECK(n.listItems() == std::vector<std::string>{"< Back", "Fiction", "Kids"});
  CHECK(n.selected() == 1);  // the first Library, Back just above it
  n.handle(Key::Down);
  n.handle(Key::Press);  // Kids
  n.setBooks({{"x", "Dune"}}, false, false);
  CHECK(n.listItems() == std::vector<std::string>{"< Back", "Dune"});
  CHECK(n.selected() == 1);
  n.handle(Key::Up);
  CHECK(n.selected() == 0);
  CHECK(n.handle(Key::Press).kind == K::None);
  CHECK(n.screen() == Screen::Libraries);
  CHECK(n.listItems()[n.selected()] == "Kids");  // back on the Library you came from
  n.handle(Key::Up);
  n.handle(Key::Up);
  CHECK(n.selected() == 0);
  n.handle(Key::Press);
  CHECK(n.screen() == Screen::Home);
}
