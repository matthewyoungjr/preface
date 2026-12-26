import assert from "node:assert/strict";
import { test } from "node:test";
import { formatBytes } from "./bytes.ts";

test("writes a size with a unit that fits", () => {
  const sizes: [number, string][] = [
    [0, "0 bytes"],
    [999, "999 bytes"],
    [1000, "1 KB"],
    [999_600, "1 MB"],
    [15_790_080, "15.8 MB"],
    [323_000_000, "323 MB"],
    [1_250_000_000, "1.3 GB"],
  ];
  for (const [bytes, text] of sizes) {
    assert.equal(formatBytes(bytes), text);
  }
});
