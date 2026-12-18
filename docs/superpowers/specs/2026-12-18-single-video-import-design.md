# Single-video import: design

Date: 2026-12-18. Approved by Rudy in the project thread.

## Intent

Playlist Import only takes YouTube playlists. Many audiobooks are uploaded to
YouTube as one long video, so a Listener should be able to import a single
video too, and keep the chapters YouTube shows for it.

## Goals

- The Import page (renamed "Import from YouTube") accepts a link to one video
  (`watch?v=…`, `youtu.be/…`, and similar YouTube hosts) as well as a playlist.
- A link to only a video imports that video. A link to only a playlist imports
  the playlist, as today.
- A link with both a video and a list asks first, under the field, before the
  import can start: "This video is part of a playlist. [Only this video]
  [Whole playlist]". (Rudy's rule.)
- A single video becomes its own new Audiobook with one Track, in a folder
  named after the video's title (Rudy's rule).
- If a video has YouTube chapters, they are embedded in the m4a, so the Scan
  shows them as Chapters (Rudy's rule). This holds for single videos and for
  every video of a playlist. Videos without chapters stay one Chapter per
  Track, as today.
- Library picker, Importer permission (ADR 0010) and the progress list stay
  the same; a video shows as one Track in the list.

## Non-goals

- Adding a video to an Audiobook that already exists.
- Splitting a video into one file per chapter.

## Constraints

- The service accepts the new link kinds itself (not only the page) and stores
  which kind each Import is (video or playlist).
- metube needs a file-name template for single videos (`OUTPUT_TEMPLATE`),
  since `OUTPUT_TEMPLATE_PLAYLIST` uses the playlist position.
- Chapters: metube's audio downloads already run yt-dlp's `FFmpegMetadata`
  step when `audio_tags` is on (its default, `with_cover`; metube
  `app/dl_formats.py`), and that step embeds chapters by default. So Auboo
  sends `audio_tags: "with_cover"` explicitly rather than relying on the
  default, and no `YTDL_OPTIONS` are needed. Still to check against a real
  download that the m4a carries the chapter marks.
- metube's `/browse` refuses single videos ("video only"), so a video's title
  for the folder name has to come from elsewhere (see Left to the builder).
- The scanner already lets a file's own chapter marks win
  (`backend/internal/library/build.go`); no scanner change expected.

## Approaches

1. **Decide from the link in the page (picked).** The link itself says whether
   it is a video, a playlist or both, so the page asks at once and sends the
   choice to the service. No wait.
2. Ask metube first (browse the link) and let the service return the choice.
   Rejected: a slow round trip for an answer the link already gives.

## Left to the builder

- API shape for the kind (e.g. a `kind` field on `POST /imports`), the stored
  column and its migration, normalized video URL form.
- How the title of a single video is read. Planner's call: YouTube's public
  oEmbed endpoint (no key), falling back to "YouTube video <id>".
- Wording of statuses for a video ("Reading the video…").
- Updating CONTEXT.md (Playlist Import → covers videos), README and ROADMAP.
