import { describe, expect, it } from "vitest";
import { GRACE_POLLS, scanOver } from "./scanwatch";

const idle = { scanning: false, lastScanAt: "2026-12-15T10:00:00Z" };

describe("scanOver", () => {
  it("waits while the Library is scanning", () => {
    expect(scanOver(idle, { ...idle, scanning: true }, true, 10)).toBe(false);
  });

  it("is over once lastScanAt moves", () => {
    expect(
      scanOver(
        idle,
        { scanning: false, lastScanAt: "2026-12-15T10:05:00Z" },
        false,
        1,
      ),
    ).toBe(true);
  });

  it("is over once a running Scan was seen and has stopped", () => {
    expect(scanOver(idle, idle, true, 2)).toBe(true);
  });

  it("gives a Scan that has not started yet a few polls", () => {
    expect(scanOver(idle, idle, false, 1)).toBe(false);
    expect(scanOver(idle, idle, false, GRACE_POLLS)).toBe(true);
  });

  it("treats a first Scan of a new Library as done when it gets a time", () => {
    expect(
      scanOver({ scanning: false, lastScanAt: null }, idle, false, 1),
    ).toBe(true);
  });
});
