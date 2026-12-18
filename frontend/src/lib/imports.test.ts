import { describe, expect, it } from "vitest";
import type { PlaylistImport } from "./api.ts";
import { percent, totalProgress } from "./imports.ts";

const imp = (p: Partial<PlaylistImport>): PlaylistImport => ({
  id: "x",
  kind: "playlist",
  url: "",
  libraryId: "",
  libraryName: "",
  listenerName: "",
  title: "",
  status: "downloading",
  total: 0,
  done: 0,
  failed: 0,
  progress: 0,
  createdAt: "",
  finishedAt: null,
  ...p,
});

describe("totalProgress", () => {
  it("is null when nothing runs", () => {
    expect(
      totalProgress([imp({ status: "done", total: 3, done: 3, progress: 1 })]),
    ).toBeNull();
  });
  it("weights running Imports by their Tracks", () => {
    const t = totalProgress([
      imp({ total: 12, done: 3, progress: 0.25 }),
      imp({ total: 4, done: 3, failed: 1, progress: 1, status: "downloading" }),
      imp({ status: "starting" }),
      imp({ status: "done", total: 100, done: 100, progress: 1 }),
    ]);
    expect(t).toEqual({
      running: 3,
      finished: 7,
      tracks: 16,
      progress: (3 + 4) / 16,
    });
  });
});

describe("percent", () => {
  it("rounds down, so 100% means done", () => {
    expect(percent(0.999)).toBe("99%");
    expect(percent(1)).toBe("100%");
  });
});
