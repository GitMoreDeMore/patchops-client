import { describe, it, expect } from "vitest";
import { formatRelativeTime } from "./useSyncRefresh";

describe("formatRelativeTime", () => {
  it("returns 'just now' for timestamps less than 60s ago", () => {
    const now = new Date().toISOString();
    expect(formatRelativeTime(now)).toBe("just now");
  });

  it("returns minutes ago for recent timestamps", () => {
    const fiveMinAgo = new Date(Date.now() - 5 * 60 * 1000).toISOString();
    expect(formatRelativeTime(fiveMinAgo)).toBe("5m ago");
  });

  it("returns hours ago for older timestamps", () => {
    const twoHoursAgo = new Date(Date.now() - 2 * 60 * 60 * 1000).toISOString();
    expect(formatRelativeTime(twoHoursAgo)).toBe("2h ago");
  });

  it("returns NaN-based string for invalid input (no exception thrown)", () => {
    // new Date("not-a-date") returns Invalid Date (NaN), doesn't throw
    const result = formatRelativeTime("not-a-date");
    expect(result).toContain("NaN");
  });

  it("handles edge case at exactly 60 seconds", () => {
    const sixtySecAgo = new Date(Date.now() - 60 * 1000).toISOString();
    expect(formatRelativeTime(sixtySecAgo)).toBe("1m ago");
  });

  it("handles edge case at exactly 60 minutes", () => {
    const sixtyMinAgo = new Date(Date.now() - 60 * 60 * 1000).toISOString();
    expect(formatRelativeTime(sixtyMinAgo)).toBe("1h ago");
  });
});
