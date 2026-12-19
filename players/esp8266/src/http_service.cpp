#include "http_service.h"
#include <ArduinoJson.h>
#include "api_parse.h"
#include "config.h"
#include "log.h"

Call HttpService::fromStatus(int status) {
  switch (status) {
    case 202:
      return Call::Pending;
    case 401:
      return Call::Unauthorized;
    case 410:
      return Call::Expired;
    case 429:
      return Call::SlowDown;
    default:
      return Call::Failed;
  }
}

template <class Parse>
Call HttpService::request(const char* method, const String& path, const String& body, int okStatus, Parse parse) {
  HTTPClient http;
  http.useHTTP10(true);  // no chunked replies, so the JSON can be read straight from the socket
  http.setTimeout(timeoutMs_);
  if (!http.begin(client_, base_ + path)) return Call::Failed;
  if (token_.length()) http.addHeader("Authorization", "Bearer " + token_);
  if (body.length()) http.addHeader("Content-Type", "application/json");
  int status = http.sendRequest(method, body);
  LOG("%s %s -> %d\n", method, path.c_str(), status);
  Call result;
  if (status == okStatus) result = parse(http.getStream()) ? Call::Ok : Call::Failed;
  else result = fromStatus(status);
  http.end();
  return result;
}

Call HttpService::startPairing(const std::string& name, PairStart& out) {
  JsonDocument doc;
  doc["name"] = name;
  doc["kind"] = "device";
  doc["hasScreen"] = true;
  String body;
  serializeJson(doc, body);
  return request("POST", "/pair", body, 201, [&](Stream& s) { return parsePairStart(s, out); });
}

Call HttpService::pollToken(const std::string& deviceCode, std::string& token, std::string& listener) {
  JsonDocument doc;
  doc["deviceCode"] = deviceCode;
  String body;
  serializeJson(doc, body);
  return request("POST", "/pair/token", body, 200, [&](Stream& s) { return parsePairToken(s, token, listener); });
}

Call HttpService::libraries(std::vector<LibraryItem>& out) {
  return request("GET", "/libraries", "", 200, [&](Stream& s) { return parseLibraries(s, out); });
}

Call HttpService::books(const std::string& libraryId, const std::string& cursor, std::vector<BookItem>& out,
                        std::string& nextCursor) {
  String path = "/libraries/" + String(urlEncode(libraryId).c_str()) + "/audiobooks?limit=" + String(PAGE_LIMIT);
  if (!cursor.empty()) path += "&cursor=" + String(urlEncode(cursor).c_str());
  return request("GET", path, "", 200, [&](Stream& s) { return parseBooksPage(s, out, nextCursor); });
}

Call HttpService::audiobook(const std::string& id, Book& out) {
  return request("GET", "/audiobooks/" + String(urlEncode(id).c_str()), "", 200,
                 [&](Stream& s) { return parseAudiobook(s, out); });
}

Call HttpService::progress(const std::string& id, std::optional<Progress>& out) {
  return request("GET", "/audiobooks/" + String(urlEncode(id).c_str()) + "/progress", "", 200,
                 [&](Stream& s) { return parseProgress(s, out); });
}

Call HttpService::saveProgress(const std::string& id, const Progress& p) {
  return request("PUT", "/audiobooks/" + String(urlEncode(id).c_str()) + "/progress", progressBody(p).c_str(), 200,
                 [](Stream&) { return true; });
}

Call HttpService::continueFirst(std::optional<ContinueItem>& out) {
  return request("GET", "/me/continue", "", 200, [&](Stream& s) { return parseContinueFirst(s, out); });
}

Call HttpService::signOut() {
  Call c = request("DELETE", "/session", "", 204, [](Stream&) { return true; });
  return c == Call::Unauthorized ? Call::Ok : c;  // already gone is fine
}

String HttpService::streamUrl(const std::string& id, int track, float startSeconds) const {
  return base_ + "/audiobooks/" + urlEncode(id).c_str() + "/tracks/" + String(track) +
         "/stream?format=mp3&bitrate=" + String(STREAM_KBPS) + "&start=" + String(startSeconds, 1);
}
