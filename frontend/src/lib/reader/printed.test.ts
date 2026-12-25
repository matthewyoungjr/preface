import assert from "node:assert/strict";
import { test } from "node:test";
import { sectionEnd } from "./pages.ts";
import { fit, layOutPrinted, pageSpace } from "./printed.ts";

test("shares the area between two pages when it is wide", () => {
  assert.deepEqual(pageSpace({ width: 1120, height: 690 }), { width: 514, height: 688 });
  assert.deepEqual(pageSpace({ width: 560, height: 690 }), { width: 558, height: 688 });
});

test("fits a page without changing its shape", () => {
  const space = { width: 500, height: 600 };
  assert.deepEqual(fit({ width: 400, height: 600 }, space), { width: 400, height: 600 });
  assert.deepEqual(fit({ width: 1000, height: 500 }, space), { width: 500, height: 250 });
  assert.deepEqual(fit({ width: 100_000, height: 1 }, space), { width: 500, height: 1 });
});

test("changes places to pages and back", () => {
  const track = { style: {} } as HTMLElement;
  // Page 12 is empty, and page 13 has two blocks.
  const blocks = [{ number: 0, page: 10 }, { number: 1, page: 11 }, { number: 2, page: 13 }, { number: 3, page: 13 }];
  const pages = layOutPrinted(track, blocks, { width: 1120, height: 690 });
  assert.equal(pages.count, 4);
  assert.deepEqual([0, 1, 2, 3].map((block) => pages.pageOf({ block, offset: 0 })), [0, 1, 3, 3]);
  assert.equal(pages.pageOf(sectionEnd), 3);
  assert.deepEqual([0, 1, 2, 3].map((page) => pages.placeAt(page).block), [0, 1, 2, 2]);
  pages.show(2, false);
  assert.equal(track.style.transform, "translateX(-1208px)");
});
