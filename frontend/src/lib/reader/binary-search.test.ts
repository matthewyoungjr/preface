import assert from "node:assert/strict";
import { test } from "node:test";
import { findFirst } from "./binary-search.ts";

test("finds the first number that passes", () => {
  for (const count of [0, 1, 2, 7, 100]) {
    for (let want = 0; want <= count; want++) {
      assert.equal(findFirst(count, (i) => i >= want), want, `${want} of ${count}`);
    }
  }
});
