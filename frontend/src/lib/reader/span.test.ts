import assert from "node:assert/strict";
import { test } from "node:test";
import { contains, isSameSpan, partInSpan } from "./span.ts";

const span = { startBlock: 2, startOffset: 4, endBlock: 4, endOffset: 3 };

test("a block shows only its part of a span", () => {
  assert.deepEqual(partInSpan({ block: 2, start: 0, text: "The harbour" }, span), [4, 11]);
  assert.deepEqual(partInSpan({ block: 3, start: 0, text: "whole" }, span), [0, 5]);
  assert.deepEqual(partInSpan({ block: 4, start: 0, text: "end of it" }, span), [0, 3]);
  assert.equal(partInSpan({ block: 1, start: 0, text: "before" }, span), undefined);
  assert.equal(partInSpan({ block: 5, start: 0, text: "after" }, span), undefined);
});

test("a word on a printed page starts inside its block", () => {
  assert.equal(partInSpan({ block: 2, start: 0, text: "The " }, span), undefined);
  assert.deepEqual(partInSpan({ block: 2, start: 4, text: "harbour" }, span), [0, 7]);
  assert.deepEqual(partInSpan({ block: 4, start: 1, text: "nd of" }, span), [0, 2]);
  assert.equal(partInSpan({ block: 4, start: 3, text: " of" }, span), undefined);
});

test("offsets count code points and indexes count UTF-16", () => {
  const smile = { startBlock: 0, startOffset: 1, endBlock: 0, endOffset: 2 };
  assert.deepEqual(partInSpan({ block: 0, start: 0, text: "a🙂b" }, smile), [1, 3]);
});

test("the end of a span is not part of it", () => {
  assert.equal(contains(span, 2, 4), true);
  assert.equal(contains(span, 3, 0), true);
  assert.equal(contains(span, 4, 2), true);
  assert.equal(contains(span, 4, 3), false);
  assert.equal(contains(span, 2, 3), false);
  assert.equal(isSameSpan(span, { ...span }), true);
  assert.equal(isSameSpan(span, { ...span, endOffset: 4 }), false);
});
