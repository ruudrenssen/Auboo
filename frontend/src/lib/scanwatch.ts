// Watching a Scan: after Rescan (or when a page opens mid-Scan) the Web Player
// polls the Library until the Scan is over, then reloads the page data.

/** How often to ask the service whether the Scan is over, in milliseconds. */
export const POLL_MS = 2000;

/** Polls that may show "not scanning" before we stop waiting for a Scan that never showed up. */
export const GRACE_POLLS = 3;

export type ScanState = { scanning: boolean; lastScanAt: string | null };

/**
 * Reports whether a watched Scan is over. `before` is the Library as it was
 * when watching began, `now` is the latest poll, and `polls` counts polls so
 * far, this one included. A Scan is over once the Library is no longer
 * scanning and either its lastScanAt moved, a Scan was seen running, or a few
 * polls passed (a Scan that failed leaves lastScanAt as it was).
 */
export function scanOver(
  before: ScanState,
  now: ScanState,
  sawScanning: boolean,
  polls: number,
): boolean {
  if (now.scanning) return false;
  return (
    now.lastScanAt !== before.lastScanAt || sawScanning || polls >= GRACE_POLLS
  );
}
