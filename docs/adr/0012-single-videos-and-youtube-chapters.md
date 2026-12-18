---
status: accepted
---
# Single YouTube videos, and YouTube chapters

Playlist Import took only playlists, but many audiobooks are uploaded to YouTube as one long video. Rudy asked (2026-12-18) for single videos too, and that the chapters YouTube shows for a video end up in the file.

- **The link decides the kind.** A link names a video (`watch?v=`, `youtu.be/`, `/shorts/`, `/live/`), a playlist (`list=`) or both (a video opened from a playlist). For both, the Import page asks "Only this video" or "Whole playlist" before it starts, and the API refuses such a link without a `kind` (400 `choose_kind`) rather than guess. Each Import stores its kind; older Imports are playlists.
- **A video is its own new Audiobook** with one Track, in a folder named after the video's title (Rudy's choice). Adding a video to an Audiobook that already exists is not part of this.
- **The title comes from YouTube's oEmbed endpoint**, because metube's browse refuses single videos. If that lookup fails, the folder is "YouTube video <id>" and the import goes on.
- **Chapters:** metube's audio downloads run yt-dlp's metadata step when `audio_tags` is on, and that step embeds chapters. The service always asks for `audio_tags: with_cover`, so the m4a carries tags, cover and chapters, and the Scan's rule that a file's own chapter marks win (`library/build.go`) shows them as Chapters. A playlist's videos keep their chapters too.

## Considered Options

- **Ask metube what the link is** before showing the choice: a slow round trip for an answer the link already gives.
- **Turn on chapters through `YTDL_OPTIONS`**: not needed, since metube's own metadata step already does it, and extra postprocessors could clash with metube's.
