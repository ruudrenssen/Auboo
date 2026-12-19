// Parsers for the service's JSON replies. Each reads from a std::istream (host tests)
// or an Arduino Stream (the Device), keeping only the fields the Device uses.
#pragma once
#include <ArduinoJson.h>
#include <optional>
#include <string>
#include <vector>
#include "api_types.h"
#include "text.h"

// Books with more Chapters than this show no chapter line (they would not fit in memory).
constexpr size_t kMaxChapters = 100;

namespace apiparse {
constexpr size_t titleChars = 48, chapterChars = 32;

inline std::string str(JsonVariantConst v) { return v.is<const char*>() ? v.as<const char*>() : ""; }
inline std::string title(JsonVariantConst v) { return clip(toLatin1(str(v)), titleChars); }

template <class In>
bool read(In& in, JsonDocument& doc, JsonDocument& filter) {
  return !deserializeJson(doc, in, DeserializationOption::Filter(filter));
}

inline Progress progress(JsonObjectConst p) {
  return {{p["track"] | 0, p["position"] | 0.0f}, parseIsoUtc(p["savedAt"] | "")};
}
}  // namespace apiparse

template <class In>
bool parsePairStart(In& in, PairStart& out) {
  JsonDocument filter, doc;
  filter["deviceCode"] = filter["userCode"] = filter["expiresIn"] = filter["interval"] = true;
  if (!apiparse::read(in, doc, filter) || !doc["deviceCode"].is<const char*>()) return false;
  out = {apiparse::str(doc["deviceCode"]), apiparse::str(doc["userCode"]), doc["expiresIn"] | 600, doc["interval"] | 5};
  return true;
}

template <class In>
bool parsePairToken(In& in, std::string& token, std::string& listenerName) {
  JsonDocument filter, doc;
  filter["token"] = true;
  filter["listener"]["name"] = true;
  if (!apiparse::read(in, doc, filter) || !doc["token"].is<const char*>()) return false;
  token = apiparse::str(doc["token"]);
  listenerName = apiparse::title(doc["listener"]["name"]);
  return true;
}

template <class In>
bool parseLibraries(In& in, std::vector<LibraryItem>& out) {
  JsonDocument filter, doc;
  filter["libraries"][0]["id"] = filter["libraries"][0]["name"] = true;
  if (!apiparse::read(in, doc, filter) || !doc["libraries"].is<JsonArrayConst>()) return false;
  out.clear();
  for (JsonObjectConst l : doc["libraries"].as<JsonArrayConst>())
    out.push_back({apiparse::str(l["id"]), apiparse::title(l["name"])});
  return true;
}

template <class In>
bool parseBooksPage(In& in, std::vector<BookItem>& out, std::string& nextCursor) {
  JsonDocument filter, doc;
  filter["audiobooks"][0]["id"] = filter["audiobooks"][0]["title"] = true;
  filter["nextCursor"] = true;
  if (!apiparse::read(in, doc, filter) || !doc["audiobooks"].is<JsonArrayConst>()) return false;
  out.clear();
  for (JsonObjectConst b : doc["audiobooks"].as<JsonArrayConst>())
    out.push_back({apiparse::str(b["id"]), apiparse::title(b["title"])});
  nextCursor = apiparse::str(doc["nextCursor"]);
  return true;
}

template <class In>
bool parseAudiobook(In& in, Book& out) {
  JsonDocument filter, doc;
  filter["id"] = filter["title"] = true;
  filter["tracks"][0]["durationSeconds"] = true;
  JsonObject c = filter["chapters"][0].to<JsonObject>();
  c["title"] = c["trackIndex"] = c["startSeconds"] = c["durationSeconds"] = true;
  if (!apiparse::read(in, doc, filter) || !doc["tracks"].is<JsonArrayConst>()) return false;
  out = Book{};
  out.id = apiparse::str(doc["id"]);
  out.title = apiparse::title(doc["title"]);
  for (JsonObjectConst t : doc["tracks"].as<JsonArrayConst>()) out.trackSeconds.push_back(t["durationSeconds"] | 0.0f);
  JsonArrayConst chapters = doc["chapters"];
  if (chapters.size() <= kMaxChapters) {
    out.chapters.reserve(chapters.size());
    for (JsonObjectConst ch : chapters)
      out.chapters.push_back({clip(toLatin1(apiparse::str(ch["title"])), apiparse::chapterChars), ch["trackIndex"] | 0,
                              ch["startSeconds"] | 0.0f, ch["durationSeconds"] | 0.0f});
  }
  return true;
}

template <class In>
bool parseProgress(In& in, std::optional<Progress>& out) {
  JsonDocument filter, doc;
  filter["progress"] = true;
  if (!apiparse::read(in, doc, filter) || !doc.is<JsonObjectConst>()) return false;
  if (!doc["progress"].is<JsonObjectConst>()) {
    out.reset();  // null: not started yet
    return true;
  }
  out = apiparse::progress(doc["progress"]);
  return true;
}

template <class In>
bool parseContinueFirst(In& in, std::optional<ContinueItem>& out) {
  JsonDocument filter, doc;
  JsonObject f = filter["audiobooks"][0].to<JsonObject>();
  f["audiobook"]["id"] = f["audiobook"]["title"] = true;
  f["progress"] = true;
  if (!apiparse::read(in, doc, filter) || !doc["audiobooks"].is<JsonArrayConst>()) return false;
  JsonArrayConst list = doc["audiobooks"];
  if (list.size() == 0) {
    out.reset();
    return true;
  }
  JsonObjectConst first = list[0];
  out = ContinueItem{{apiparse::str(first["audiobook"]["id"]), apiparse::title(first["audiobook"]["title"])},
                     apiparse::progress(first["progress"])};
  return true;
}

inline std::string progressBody(const Progress& p) {
  JsonDocument doc;
  doc["track"] = p.place.track;
  doc["position"] = p.place.position;
  if (p.savedAt > 0) doc["savedAt"] = toIsoUtc(p.savedAt);  // else the service uses its own clock
  std::string out;
  serializeJson(doc, out);
  return out;
}
