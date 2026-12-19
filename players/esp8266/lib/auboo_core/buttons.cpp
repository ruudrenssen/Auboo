#include "buttons.h"

bool ButtonDecoder::settle(Button& b, bool pressed, uint32_t nowMs) {
  if (pressed != b.raw) {
    b.raw = pressed;
    b.rawSince = nowMs;
  }
  if (b.raw != b.stable && nowMs - b.rawSince >= debounceMs) {
    b.stable = b.raw;
    b.stableSince = nowMs;
    return true;
  }
  return false;
}

void ButtonDecoder::direction(Button& b, bool pressed, Key key, uint32_t nowMs, std::vector<Key>& out) {
  if (settle(b, pressed, nowMs) && b.stable) {
    out.push_back(key);
    b.nextRepeat = nowMs + repeatFirstMs;
  } else if (b.stable && static_cast<int32_t>(nowMs - b.nextRepeat) >= 0) {
    out.push_back(key);
    b.nextRepeat += repeatEveryMs;
  }
}

std::vector<Key> ButtonDecoder::update(bool up, bool down, bool a, uint32_t nowMs) {
  std::vector<Key> out;
  direction(up_, up, Key::Up, nowMs, out);
  direction(down_, down, Key::Down, nowMs, out);
  if (settle(a_, a, nowMs)) {
    if (a_.stable) a_.held = false;
    else if (!a_.held) out.push_back(Key::Press);
  } else if (a_.stable && !a_.held && nowMs - a_.stableSince >= holdMs) {
    a_.held = true;
    out.push_back(Key::Hold);
  }
  return out;
}
