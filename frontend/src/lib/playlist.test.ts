import { describe, expect, it } from "vitest";
import { looksLikePlaylist } from "./api.ts";

describe("looksLikePlaylist", () => {
  it("accepts YouTube links with a playlist", () => {
    for (const u of [
      "https://www.youtube.com/playlist?list=PLabc_-1",
      " https://youtube.com/watch?v=x&list=PLx&index=2 ",
      "https://music.youtube.com/playlist?list=OLAK5uy_a",
      "https://youtu.be/x?list=PLshare",
    ])
      expect(looksLikePlaylist(u), u).toBe(true);
  });
  it("refuses anything else", () => {
    for (const u of [
      "",
      "PLabc",
      "https://www.youtube.com/watch?v=x",
      "https://evil.example/playlist?list=PLabc",
      "https://youtube.com.evil.example/playlist?list=PLabc",
    ])
      expect(looksLikePlaylist(u), u).toBe(false);
  });
});
