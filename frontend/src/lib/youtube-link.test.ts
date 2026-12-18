import { describe, expect, it } from "vitest";
import { youtubeLink } from "./api.ts";

describe("youtubeLink", () => {
  it("finds the video and the list", () => {
    expect(youtubeLink("https://www.youtube.com/playlist?list=PLabc_-1")).toEqual({ video: false, playlist: true });
    expect(youtubeLink(" https://youtube.com/watch?v=dQw4w9WgXcQ&list=PLx&index=2 ")).toEqual({
      video: true,
      playlist: true,
    });
    expect(youtubeLink("https://youtu.be/dQw4w9WgXcQ?list=PLshare")).toEqual({ video: true, playlist: true });
    expect(youtubeLink("https://youtu.be/dQw4w9WgXcQ")).toEqual({ video: true, playlist: false });
    expect(youtubeLink("https://www.youtube.com/shorts/dQw4w9WgXcQ")).toEqual({ video: true, playlist: false });
    expect(youtubeLink("https://www.youtube.com/live/dQw4w9WgXcQ?si=x")).toEqual({ video: true, playlist: false });
    expect(youtubeLink("https://music.youtube.com/watch?v=dQw4w9WgXcQ")).toEqual({ video: true, playlist: false });
  });
  it("refuses anything else", () => {
    for (const u of [
      "",
      "PLabc",
      "dQw4w9WgXcQ",
      "https://www.youtube.com/watch?v=short",
      "https://evil.example/watch?v=dQw4w9WgXcQ",
      "https://youtube.com.evil.example/playlist?list=PLabc",
      "ftp://youtube.com/watch?v=dQw4w9WgXcQ",
    ])
      expect(youtubeLink(u), u).toBeNull();
  });
});
