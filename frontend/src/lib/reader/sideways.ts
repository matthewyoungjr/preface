// Long code and wide tables move sideways inside their block. A CSS scroll box cannot do this:
// WebKit paints only the first page of a scroll box that continues on the next page.

export const wideBlocks = "[data-kind='code'], [data-kind='table']";

function contentOf(block: HTMLElement): HTMLElement | null {
  return block.querySelector<HTMLElement>("pre, table");
}

/** Returns how far the content of a block is moved to the left, in pixels. */
export function sidewaysShift(block: HTMLElement): number {
  return -parseFloat(contentOf(block)?.style.left || "0");
}

function maxShift(block: HTMLElement): number {
  const content = contentOf(block);
  if (!content) {
    return 0;
  }
  const { paddingLeft, paddingRight } = getComputedStyle(block);
  const room = block.clientWidth - parseFloat(paddingLeft) - parseFloat(paddingRight);
  return Math.max(0, content.scrollWidth - room);
}

export function moveSideways(block: HTMLElement, by: number): void {
  moveWithin(block, by, maxShift(block));
}

function moveWithin(block: HTMLElement, by: number, max: number): void {
  const content = contentOf(block);
  if (content) {
    const shift = Math.min(Math.max(sidewaysShift(block) + by, 0), max);
    content.style.left = `${-shift}px`;
  }
}

/** Lets the keyboard reach the blocks that are too wide, and only those. */
export function updateWideBlocks(flow: HTMLElement): void {
  const blocks = [...flow.querySelectorAll<HTMLElement>(wideBlocks)];
  // A change between two measurements makes WebKit lay out the whole chapter again.
  const shifts = blocks.map(maxShift);
  blocks.forEach((block, i) => {
    moveWithin(block, 0, shifts[i]);
    if (shifts[i] > 0) {
      block.tabIndex = 0;
    } else {
      block.removeAttribute("tabindex");
    }
  });
}
