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

## ✅ Milestone 3: Listeners and Pairing
Decisions: first Admin via Setup (ADR 0005), Web Player Sessions (ADR 0006), Pairing (ADR 0003) and screenless Devices (ADR 0007). One PR per step:

1. **Listeners and signing in** (built in PR #9). Setup, sign in and out, change password, `auboo reset-password`. Every API route needs a Session or a Player token. The Admin adds and removes Listeners and resets their passwords.
2. **Library Access** (built in PR #10). The Admin ticks Libraries per Listener, or turns on "All Libraries, including new ones". The API only lists and serves what the Listener may see; anything else is a 404.
3. **Pairing** (built in PR #11). Device authorization flow (RFC 8628) with a Pairing Code and QR code link, the Players waiting nearby list, and a "Your Players" page to rename, Unpair or sign out. Tests drive a fake App and Device. The mDNS announcement moved to the Device work below: inside Docker's default network, multicast doesn't reach the home network, so it needs host networking, which is best set up and tested together with a real Device.
4. **Position follows the Listener** (built in PR #12). Position is saved per Listener and Audiobook (latest save wins), with a "Continue listening" row. Positions in a browser's `localStorage` are uploaded on first sign-in. Playback speed stays per Player.

## Milestone 4: Playlist Import
Decisions: imports land in a Library the Listener picks (ADR 0008), metube runs as a Compose sidecar (ADR 0009), and the Admin decides who is an Importer (ADR 0010). One PR per step:

1. **Importers** (built in PR #15). A "May import playlists" tick on the Listeners page, stored per Listener and reported by `/api/me`. Admins always may.
2. **metube sidecar and the Import API** (built in PR #16). metube joins the Compose file, the library mount becomes writable for metube only, and the service gets `POST /api/imports` and `GET /api/imports`. The service sends the playlist to metube with the folder and file names from ADR 0008, follows its progress, and scans the Library when all Tracks are done. Tests run against a fake metube.
3. **Import page** (built in PR #17). An Import page in the Web Player: paste a playlist URL, pick a Library, then see each import's progress and a link to the Audiobook when it's ready.

4. **Single videos** (ADR 0012). The Import page also takes a link to one video, which becomes its own Audiobook with one Track. A link to a video inside a playlist asks "Only this video" or "Whole playlist". YouTube chapters are kept as Chapters.

## Managing Libraries
An Admin adds and removes Libraries on the **Libraries** page (ADR 0011). Add creates the empty Library Folder, or lists a removed one again. Remove only unlists: the folder and its books stay on disk.

## Later: Players
- Devices find the service by mDNS (`_auboo._tcp`, ADR 0007). This needs the service on the host network, or an mDNS reflector, so it is built and tested with the first Device.
- ESP8266 Device on the DSTIKE Deauther Monster V5: design in `docs/superpowers/specs/2026-12-19-esp8266-device-design.md`. To-dos for later:
  - Run it on two AA batteries. Two AAs give too little voltage for the ESP8266 on their own, so this needs a small step-up board wired into the battery input.
  - Mono stream: an optional mono 22.05 kHz MP3 on the stream route, lighter for the ESP8266 to decode than today's 44.1 kHz stereo.
Each is its own git submodule (see README): iOS and Android Apps, a PWA, the LILYGO T5 e-paper Device, and the ESP8266 Device.
