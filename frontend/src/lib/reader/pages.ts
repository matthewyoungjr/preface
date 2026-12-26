import type { Line } from "./ruler.ts";

/** The space between two pages, in pixels. */
export const gap = 88;

const onePageBelow = 700;

/** Two pages need a wide window. The reader can also ask for one. */
export function pagesInWidth(width: number, wanted: number): 1 | 2 {
  return width < onePageBelow || wanted === 1 ? 1 : 2;
}

/** A place in the current section. The offset counts code points in the text of the block. */
export interface Place {
  block: number;
  offset: number;
}

/** A place after the last block. It is on the last page. */
export const sectionEnd: Place = { block: Number.MAX_SAFE_INTEGER, offset: 0 };

/**
 * One section, laid out as pages. The reader knows only this, and not how a page is made.
 * Pages are numbered from 0.
 */
export interface Pages {
  count: number;
  /** How many pages are on screen at the same time. */
  visible: number;
  pageOf(place: Place): number;
  /** Returns the first place on a page. */
  placeAt(page: number): Place;
  /** Returns the lines of text on a page, or nothing for an image. */
  linesOn(page: number): Line[];
  show(page: number, animate: boolean): void;
}
