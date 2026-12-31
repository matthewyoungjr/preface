import assert from "node:assert/strict";
import { test } from "node:test";
import { stepFrom } from "./steps.ts";

test("the arrow keys move in two columns", () => {
  const from = (index: number) => ["ArrowLeft", "ArrowRight", "ArrowUp", "ArrowDown"].map((key) => stepFrom(index, key, 5));
  assert.deepEqual(from(0), [undefined, 1, undefined, 2]);
  assert.deepEqual(from(2), [1, 3, 0, 4]);
  assert.deepEqual(from(4), [3, undefined, 2, undefined]);
  // The focus is not in the list.
  assert.deepEqual(from(-1), [undefined, undefined, undefined, undefined]);
});
