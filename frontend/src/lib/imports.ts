import { importActive, type PlaylistImport } from "./api.ts";

export type TotalProgress = {
  /** Running Imports. */
  running: number;
  /** Tracks finished (downloaded or failed) and Tracks in all running Imports. */
  finished: number;
  tracks: number;
  /** 0 to 1, weighted by Tracks so a long playlist counts for more. */
  progress: number;
};

/** Sums up every running Import, or null when none is running. */
export function totalProgress(imports: PlaylistImport[]): TotalProgress | null {
  const running = imports.filter(importActive);
  if (running.length === 0) return null;
  let finished = 0;
  let tracks = 0;
  let weighted = 0;
  for (const i of running) {
    finished += i.done + i.failed;
    tracks += i.total;
    weighted += i.progress * i.total;
  }
  return {
    running: running.length,
    finished,
    tracks,
    progress: tracks > 0 ? Math.min(1, weighted / tracks) : 0,
  };
}

/** A fraction as a whole percentage, such as "42%". */
export const percent = (p: number) => `${Math.floor(p * 100)}%`;
