import { toCodePoints, toIndex } from "./characters";
import { gap, type Pages, type Place } from "./pages";
import { joinLines, type Line } from "./ruler";
import { findFirst } from "./search";
import { sidewaysShift } from "./sideways";

/** Lays out a section in CSS columns, one column for each page. The flow holds one element per block. */
export function layOutColumns(flow: HTMLElement, width: number, height: number, visible: 1 | 2): Pages {
  const lineHeight = parseFloat(getComputedStyle(flow).lineHeight);
  const pageHeight = Math.max(1, Math.floor(height / lineHeight)) * lineHeight;
  flow.style.width = `${width}px`;
  flow.style.columnCount = String(visible);
  flow.style.columnGap = `${gap}px`;
  flow.style.setProperty("--page-height", `${pageHeight}px`);

  const step = (width + gap) / visible;
  const blocks = [...flow.querySelectorAll<HTMLElement>("[data-block]")];
  // One pixel absorbs rounding.
  const columnAt = (left: number) => Math.floor((left - flow.getBoundingClientRect().left + 1) / step);

  function firstColumn(block: HTMLElement): number {
    const image = block.dataset.kind === "image" ? block.querySelector("img") : null;
    return image ? columnAt(image.getBoundingClientRect().left) : columnOfText(block, 0);
  }

  function lastColumn(block: HTMLElement): number {
    const parts = block.getClientRects();
    return columnAt(parts[parts.length - 1]?.left ?? 0);
  }

  /** Returns the column of a character. Collapsed spaces have no box, so it can use a later character. */
  function columnOfText(block: HTMLElement, index: number): number {
    for (const box of boxesFrom(block, rowStart(block, index))) {
      return columnAt(box.left + sidewaysShift(block));
    }
    return lastColumn(block);
  }

  return {
    count: Math.max(1, Math.round((flow.scrollWidth + gap) / step)),
    visible,

    pageOf({ block: number, offset }: Place): number {
      const block = blocks.find((block) => Number(block.dataset.block) >= number);
      if (!block) {
        return this.count - 1;
      }
      if (offset === 0 || Number(block.dataset.block) !== number) {
        return firstColumn(block);
      }
      return columnOfText(block, toIndex(block.textContent, offset));
    },

    placeAt(page: number): Place {
      const block = blocks[findFirst(blocks.length, (i) => lastColumn(blocks[i]) >= page)] ?? blocks.at(-1);
      if (!block) {
        return { block: 0, offset: 0 };
      }
      const number = Number(block.dataset.block);
      if (firstColumn(block) >= page) {
        return { block: number, offset: 0 };
      }
      const text = block.textContent;
      const index = findFirst(text.length, (i) => columnOfText(block, i) >= page);
      return { block: number, offset: toCodePoints(text, index) };
    },

    linesOn(page: number): Line[] {
      const { top } = flow.getBoundingClientRect();
      const boxes: Line[] = [];
      for (let i = findFirst(blocks.length, (i) => lastColumn(blocks[i]) >= page); i < blocks.length; i++) {
        if (firstColumn(blocks[i]) > page) {
          break;
        }
        const shift = sidewaysShift(blocks[i]);
        for (const box of lineBoxes(blocks[i])) {
          if (columnAt(box.left + shift) === page) {
            boxes.push({ top: box.top - top, bottom: box.bottom - top });
          }
        }
      }
      return joinLines(boxes);
    },

    show(page: number, animate: boolean): void {
      // The Tab key would turn to the first link of the chapter, and lose the place.
      // "inert" does this too, but then WebKit draws the highlights on other text.
      const controls = [...flow.querySelectorAll<HTMLElement>("a, button, [tabindex]")];
      const isOnScreen = controls.map((control) => {
        const parts = control.getClientRects();
        return parts.length > 0 && columnAt(parts[0].left) < page + visible && columnAt(parts[parts.length - 1].left) >= page;
      });
      controls.forEach((control, i) => (control.tabIndex = isOnScreen[i] ? 0 : -1));
      flow.style.transitionProperty = animate ? "transform" : "none";
      flow.style.transform = `translateX(${-page * step}px)`;
    },
  };
}

/** A long line of code or a wide row can reach into the next column. Its start cannot. */
function rowStart(block: HTMLElement, index: number): number {
  const listing = block.querySelector("pre");
  if (!listing || index === 0 || getComputedStyle(listing).whiteSpace !== "pre") {
    return index;
  }
  return block.textContent.lastIndexOf("\n", index - 1) + 1;
}

/** Yields the box of each visible character from an index on. In a table it yields the box of the row. */
function* boxesFrom(block: HTMLElement, index: number): Generator<DOMRect> {
  const range = document.createRange();
  const walker = document.createTreeWalker(block, NodeFilter.SHOW_TEXT);
  let skipped = 0;
  for (let node = walker.nextNode() as Text | null; node; node = walker.nextNode() as Text | null) {
    const row = node.parentElement?.closest("tr");
    for (let i = Math.max(0, index - skipped); i < node.length; i++) {
      range.setStart(node, i);
      range.setEnd(node, i + 1);
      const box = (row ?? range).getClientRects()[0];
      if (box) {
        yield box;
      }
    }
    skipped += node.length;
  }
}

/** Returns the boxes of the text and images in a block. A line of code or a row of a table is one box, because it can be wider than the page. */
function lineBoxes(block: HTMLElement): DOMRect[] {
  const rows = [...block.querySelectorAll(".line, tr")];
  if (rows.length > 0) {
    return rows.flatMap((row) => [...row.getClientRects()]).filter((box) => box.height > 0);
  }
  const boxes = [...block.querySelectorAll("img")].map((image) => image.getBoundingClientRect());
  const range = document.createRange();
  const walker = document.createTreeWalker(block, NodeFilter.SHOW_TEXT);
  for (let node = walker.nextNode(); node; node = walker.nextNode()) {
    range.selectNodeContents(node);
    boxes.push(...range.getClientRects());
  }
  return boxes.filter((box) => box.width > 0 && box.height > 0);
}

/** Returns the place where an element of the text starts. */
export function placeOf(element: Element): Place | undefined {
  const block = element.closest<HTMLElement>("[data-block]");
  if (!block) {
    // The buttons of a listing or a figure are next to its block.
    const beside = element.closest("[data-frame]")?.querySelector<HTMLElement>("[data-block]");
    return beside ? { block: Number(beside.dataset.block), offset: 0 } : undefined;
  }
  const before = document.createRange();
  before.setStart(block, 0);
  before.setEnd(element, 0);
  const text = before.toString();
  return { block: Number(block.dataset.block), offset: toCodePoints(text, text.length) };
}
