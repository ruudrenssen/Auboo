// Converting between a place (Track + seconds) and seconds into the whole book.
#pragma once
#include "book.h"

float totalSeconds(const Book& book);
float toBookSeconds(const Book& book, Place place);
// Clamped to [0, total]; the end maps to the end of the last Track.
Place toPlace(const Book& book, float bookSeconds);
// Index of the Chapter playing at bookSeconds, or -1 when none covers it.
int chapterAt(const Book& book, float bookSeconds);
// A saved place moved inside the book (a rescan can change its Tracks).
Place clampToBook(const Book& book, Place place);
