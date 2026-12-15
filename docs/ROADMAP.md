# Roadmap

## ✅ Milestone 1: web service
Library scanning, the REST API, streaming (original and transcoded), downloads and the Web Player. Done in PRs #1–#5.

## Milestone 2: Web Player polish

### Precision scrubbing for long Audiobooks (built in PR #7)
Moving the playhead in a 20-hour Audiobook must be easy and exact, on touch and with a mouse.

- Press and drag on the playhead to scrub. Nothing seeks until release, so playback doesn't stutter.
- **Distance from the bar sets the speed.** Close to the bar, scrubbing is fine (one step = 3 s). Moving the finger or cursor farther from the bar, up or down, switches to coarser steps:

  | Distance from the bar | Step | Use |
  |---|---|---|
  | 0–40 px | 3 s | the sentence you missed |
  | 40–100 px | 15 s | a paragraph |
  | 100–180 px | 1 min | a page or scene |
  | 180 px or more | 5 min | across Chapters |

  Exact bands and steps get tuned by trying them on a phone.
- While scrubbing, a bubble above the finger shows the target time, the Chapter title there and the current speed ("Fine · 3 s"). On phones, a short vibration marks each change of speed.
- The steps are relative to where the drag started, so the playhead doesn't jump to the finger on touch. A plain tap on the bar still seeks directly.
- Keyboard: ←/→ (or ↓/↑) = 15 s, Shift = 1 min, Page Up/Down = previous/next Chapter, Home/End = start/end.
- Chapter marks are drawn on the bar (up to 80 Chapters).
- Accessible: the scrubber stays a slider with `aria-valuetext` such as "2 h 14 min, Chapter 12".

## Milestone 3: Listeners and Pairing
- Listeners are created in the Web Player; an Admin grants Library Access (CONTEXT.md).
- Apps and Devices pair without a keyboard: they show a code or QR code, the Listener confirms it in the Web Player, and the App or Device gets its own token (ADR 0003). Paired Players can be listed and Unpaired.
- Playback position moves from `localStorage` to the Listener's account, so it follows them between Players.

## Milestone 4: Playlist Import
- A Web Player page where a Listener pastes a YouTube playlist URL.
- metube (github.com/alexta69/metube) downloads it into a Library Folder, and the next Scan turns it into an Audiobook.

## Later: Players
Each is its own git submodule (see README): iOS and Android Apps, a PWA, the LILYGO T5 e-paper Device, and the ESP8266 Device.
