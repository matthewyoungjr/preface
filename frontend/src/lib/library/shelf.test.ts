import assert from "node:assert/strict";
import { test } from "node:test";
import { booksIn, bookToContinue, collectionText, dayText, marksFor, progressText, sortBooks, timeLeftText, type ShelfBook } from "./shelf.ts";

const collections = [
  { id: "p", name: "Programming" },
  { id: "c", name: "Classics" },
];

function book(title: string, more: Partial<ShelfBook> = {}): ShelfBook {
  return { title, author: "", status: "unread", percent: 0, openedAt: "", collections: [], ...more };
}

const books = [
  book("Éclair 10", { author: "Bell", status: "reading", percent: 40, openedAt: "2026-12-20T10:00:00Z", collections: ["c", "p"] }),
  book("eclair 9", { author: "adams", status: "finished", percent: 12, openedAt: "2026-12-22T10:00:00Z", collections: ["c"] }),
  book("Walden"),
];
const [ten, nine, walden] = books;

test("booksIn", () => {
  assert.deepEqual(booksIn(books, "all"), books);
  assert.deepEqual(booksIn(books, "finished"), [nine]);
  assert.deepEqual(booksIn(books, "unread"), [walden]);
  assert.deepEqual(booksIn(books, "p"), [ten]);
});

test("bookToContinue", () => {
  const opened = [
    { id: "now", status: "finished" },
    { id: "done", status: "finished" },
    { id: "last", status: "reading" },
    { id: "older", status: "reading" },
  ];
  assert.equal(bookToContinue(opened, "now")?.id, "last");
  assert.equal(bookToContinue(opened, "last")?.id, "older");
  assert.equal(bookToContinue(opened.slice(0, 3), "last"), undefined);
});

test("sortBooks", () => {
  const sorted = (column: string, descending: boolean) => sortBooks(books, column, descending, collections);
  assert.deepEqual(sorted("title", false), [nine, ten, walden]);
  assert.deepEqual(sorted("title", true), [walden, ten, nine]);
  assert.deepEqual(sorted("author", false), [nine, ten, walden]);
  assert.deepEqual(sorted("author", true), [ten, nine, walden]);
  assert.deepEqual(sorted("collection", false), [nine, ten, walden]);
  assert.deepEqual(sorted("progress", true), [nine, ten, walden]);
  assert.deepEqual(sorted("progress", false), [walden, ten, nine]);
  assert.deepEqual(sorted("lastRead", true), [nine, ten, walden]);
  assert.deepEqual(sorted("lastRead", false), [ten, nine, walden]);
});

test("texts of a book", () => {
  assert.deepEqual(books.map(progressText), ["40%", "Finished", "Not started"]);
  assert.equal(collectionText(ten, collections), "Programming, Classics");
  assert.equal(collectionText(book("x", { collections: null }), collections), "");
});

test("marksFor", () => {
  const names = (status: string) => marksFor(status).map(({ name }) => name);
  assert.deepEqual(names("finished"), ["Mark as unread", "Mark as reading"]);
  assert.deepEqual(names("reading"), ["Mark as finished"]);
  assert.deepEqual(names("unread"), ["Mark as finished"]);
});

test("timeLeftText", () => {
  // 1380 characters take one minute.
  assert.equal(timeLeftText(ten, 1380 * 100), "About 1 h left");
  assert.equal(timeLeftText(ten, 1380 * 50), "About 30 min left");
  assert.equal(timeLeftText(book("x", { percent: 90 }), 1380 * 600), "About 10 h left");
  assert.equal(timeLeftText(nine, 1380 * 100), "");
  assert.equal(timeLeftText(ten, 0), "");
});

test("dayText", () => {
  const now = new Date(2026, 0, 1, 0, 30);
  const text = (...parts: [number, number, number, number]) => dayText(new Date(...parts).toISOString(), now);
  assert.equal(dayText("", now), "Never");
  assert.equal(text(2026, 0, 1, 0), "Today");
  assert.equal(text(2025, 11, 31, 1), "Yesterday");
  assert.equal(text(2025, 11, 22, 9), "22 Dec 2025");
  assert.equal(dayText(new Date(2026, 1, 3).toISOString(), new Date(2026, 4, 1)), "3 Feb");
});
