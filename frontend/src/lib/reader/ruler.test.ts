import assert from "node:assert/strict";
import { test } from "node:test";
import { clearPart, firstClearLine, joinLines, lineAt } from "./ruler.ts";

const lines = [0, 30, 60, 90, 120].map((top) => ({ top, bottom: top + 24 }));

test("joins boxes that stand on the same line", () => {
  const word = { top: 30, bottom: 54 };
  const raised = { top: 26, bottom: 40 };
  const code = { top: 33, bottom: 52 };
  assert.deepEqual(joinLines([word, code, raised]), [{ top: 26, bottom: 54 }]);
});

test("keeps lines apart that touch a little", () => {
  const tight = [0, 27, 54].map((top) => ({ top, bottom: top + 29 }));
  assert.deepEqual(joinLines(tight), tight);
});

test("shows three lines, and stops at the edges of the page", () => {
  assert.equal(firstClearLine(lines, -1), 0);
  assert.equal(firstClearLine(lines, 1), 1);
  assert.equal(firstClearLine(lines, Infinity), 2);
  assert.equal(firstClearLine(lines.slice(0, 2), 1), 0);
});

test("the edges are between two lines", () => {
  assert.deepEqual(clearPart(lines, 1), { top: 27, bottom: 117 });
  assert.deepEqual(clearPart(lines, 2), { top: 57, bottom: 148 });
  assert.deepEqual(clearPart(lines.slice(0, 1), 0), { top: -4, bottom: 28 });
  const tight = [0, 27, 54, 81].map((top) => ({ top, bottom: top + 29 }));
  assert.deepEqual(clearPart(tight, 0), { top: -4, bottom: 82 });
});

test("finds the line closest to the pointer", () => {
  assert.equal(lineAt(lines, -50), 0);
  assert.equal(lineAt(lines, 40), 1);
  assert.equal(lineAt(lines, 55), 1);
  assert.equal(lineAt(lines, 59), 2);
  assert.equal(lineAt(lines, 900), 4);
});
