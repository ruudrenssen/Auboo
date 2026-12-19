#include "token_store_fs.h"
#include <LittleFS.h>

static const char* kPath = "/token";

void FsTokenStore::begin() {
  if (!LittleFS.begin()) {
    LittleFS.format();
    LittleFS.begin();
  }
}

std::string FsTokenStore::load() {
  File f = LittleFS.open(kPath, "r");
  if (!f) return "";
  String s = f.readString();
  f.close();
  s.trim();
  return s.c_str();
}

void FsTokenStore::save(const std::string& token) {
  File f = LittleFS.open(kPath, "w");
  if (!f) return;
  f.print(token.c_str());
  f.close();
}

void FsTokenStore::clear() { LittleFS.remove(kPath); }
