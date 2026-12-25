import assert from "node:assert/strict";
import { test } from "node:test";
import { chapterAt, entryAt, findChapters, minutesLeft, shareRead } from "./chapters.ts";

const contents = [
  { depth: 0, start: 100 },
  { depth: 1, start: 150 },
  { depth: 0, start: 400 },
];

test("cuts the book at the top-level entries", () => {
  assert.deepEqual(findChapters(contents, 1000), [
    { start: 0, length: 100 },
    { start: 100, length: 300 },
    { start: 400, length: 600 },
  ]);
});

test("handles unusual contents", () => {
  assert.deepEqual(findChapters([], 50), [{ start: 0, length: 50 }], "no contents");
  assert.deepEqual(findChapters([], 0), [], "a book of images");
  assert.deepEqual(findChapters([{ depth: 2, start: 0 }, { depth: 2, start: 0 }], 9), [{ start: 0, length: 9 }], "two entries at one place");
  assert.deepEqual(findChapters([{ depth: 0, start: 30 }, { depth: 0, start: 10 }], 40).map((c) => c.start), [0, 10, 30], "wrong order");
});

test("finds the chapter and the entry of a character", () => {
  const chapters = findChapters(contents, 1000);
  assert.equal(chapterAt(chapters, 399)?.start, 100);
  assert.equal(chapterAt(chapters, 400)?.start, 400);
  assert.equal(entryAt(contents, 99), -1);
  assert.equal(entryAt(contents, 200), 1);
});

test("measures progress and time", () => {
  const chapter = { start: 1000, length: 13800 };
  assert.equal(shareRead(chapter, 0), 0);
  assert.equal(shareRead(chapter, 7900), 0.5);
  assert.equal(shareRead(chapter, 99999), 1);
  assert.equal(minutesLeft(chapter, 1000), 10);
  assert.equal(minutesLeft(chapter, 14800), 1);
});
