import assert from "node:assert/strict";
import { test } from "node:test";
import { pagesInWidth, sectionEnd } from "./pages.ts";
import { fit, layOutPrinted, pageSpace } from "./printed.ts";

test("shows two pages only when there is room and the reader wants them", () => {
  assert.equal(pagesInWidth(700, 2), 2);
  assert.equal(pagesInWidth(700, 1), 1);
  assert.equal(pagesInWidth(699, 2), 1);
});

test("shares the area between the pages", () => {
  assert.deepEqual(pageSpace({ width: 1120, height: 690 }, 2), { width: 514, height: 688 });
  assert.deepEqual(pageSpace({ width: 560, height: 690 }, 1), { width: 558, height: 688 });
});

test("fits a page without changing its shape", () => {
  const space = { width: 500, height: 600 };
  assert.deepEqual(fit({ width: 400, height: 600 }, space), { width: 400, height: 600 });
  assert.deepEqual(fit({ width: 1000, height: 500 }, space), { width: 500, height: 250 });
  assert.deepEqual(fit({ width: 100_000, height: 1 }, space), { width: 500, height: 1 });
});

test("changes places to pages and back", () => {
  const track = { style: {} } as HTMLElement;
  // Block 1 continues on pages 12 and 13. Page 14 has two blocks, and page 15 is empty.
  const blocks = [
    { number: 0, page: 10, pageStarts: null },
    { number: 1, page: 11, pageStarts: [40, 90] },
    { number: 2, page: 14, pageStarts: [] },
    { number: 4, page: 14, pageStarts: [] },
  ];
  const pages = layOutPrinted(track, blocks, { firstPage: 10, lastPage: 15 }, 1120, 2);
  assert.equal(pages.count, 6);
  const pageOf = (block: number, offset: number) => pages.pageOf({ block, offset });
  assert.deepEqual([pageOf(0, 5), pageOf(1, 39), pageOf(1, 40), pageOf(1, 200), pageOf(3, 7)], [0, 1, 2, 3, 4]);
  assert.equal(pages.pageOf(sectionEnd), 5);
  assert.deepEqual(pages.placeAt(0), { block: 0, offset: 0 });
  assert.deepEqual(pages.placeAt(3), { block: 1, offset: 90 });
  assert.deepEqual(pages.placeAt(4), { block: 2, offset: 0 });
  assert.deepEqual(pages.placeAt(5), { block: 4, offset: 0 });
  pages.show(2, false);
  assert.equal(track.style.transform, "translateX(-1208px)");
});
