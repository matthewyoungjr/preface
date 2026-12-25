// Relative imports need the ending, because Node also runs this file in the tests.
import { gap, pagesInWidth, type Pages, type Place } from "./pages.ts";

export interface Size {
  width: number;
  height: number;
}

/** A block of the section, with the printed page that it comes from. */
export interface PrintedBlock {
  number: number;
  page: number;
}

/** The width of the line around a page, in pixels. */
export const border = 1;

/** The space for one page, inside its border. Two of them are side by side in a wide window. */
export function pageSpace(area: Size): Size {
  const visible = pagesInWidth(area.width);
  const width = (area.width - gap * (visible - 1)) / visible;
  return { width: width - 2 * border, height: area.height - 2 * border };
}

/** Makes a page as large as its space allows, in whole pixels. */
export function fit(page: Size, space: Size): Size {
  const scale = Math.min(space.width / page.width, space.height / page.height);
  return { width: Math.max(1, Math.round(page.width * scale)), height: Math.max(1, Math.round(page.height * scale)) };
}

/** Lays out the page images of a section. The track is the element that holds them. */
export function layOutPrinted(track: HTMLElement, blocks: PrintedBlock[], area: Size): Pages {
  const visible = pagesInWidth(area.width);
  const step = (area.width + gap) / visible;
  const first = blocks[0].page;
  const count = blocks[blocks.length - 1].page - first + 1;

  return {
    count,
    visible,

    pageOf({ block: number }: Place): number {
      const block = blocks.find((block) => block.number >= number);
      return block ? block.page - first : count - 1;
    },

    placeAt(page: number): Place {
      const block = blocks.find((block) => block.page >= first + page) ?? blocks[blocks.length - 1];
      return { block: block.number, offset: 0 };
    },

    show(page: number, animate: boolean): void {
      track.style.transitionProperty = animate ? "transform" : "none";
      track.style.transform = `translateX(${-page * step}px)`;
    },
  };
}
