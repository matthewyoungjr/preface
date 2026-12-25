import assert from "node:assert/strict";
import { test } from "node:test";
import { countCodePoints, toCodePoints, toIndex } from "./characters.ts";

const text = "a🙂é𝒳z";

test("counts code points, not UTF-16 units", () => {
  assert.equal(text.length, 7);
  assert.equal(countCodePoints(text), 5);
});

test("changes a string index to code points", () => {
  const cases = [[0, 0], [1, 1], [2, 1], [3, 2], [4, 3], [5, 3], [6, 4], [7, 5], [99, 5]];
  for (const [index, want] of cases) {
    assert.equal(toCodePoints(text, index), want, `index ${index}`);
  }
});

test("changes code points to a string index", () => {
  const cases = [[0, 0], [1, 1], [2, 3], [3, 4], [4, 6], [5, 7], [99, 7]];
  for (const [codePoints, want] of cases) {
    assert.equal(toIndex(text, codePoints), want, `${codePoints} code points`);
  }
});
