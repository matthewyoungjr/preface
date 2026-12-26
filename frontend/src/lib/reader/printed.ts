// Relative imports need the ending, because Node also runs this file in the tests.
import { gap, type Pages, type Place } from "./pages.ts";

export interface Size {
  width: number;
  height: number;
}

/** A block of the section, with the printed page where it starts. */
export interface PrintedBlock {
  number: number;
  page: number;
  /** The offsets where the block continues on the next pages. */
  pageStarts: number[] | null;
}

/** The first and the last printed page of a section. */
export interface PageRange {
  firstPage: number;
  lastPage: number;
}

/** The width of the line around a page, in pixels. */
export const border = 1;

/** The space for one page, inside its border. */
export function pageSpace(area: Size, visible: number): Size {
  const width = (area.width - gap * (visible - 1)) / visible;
  return { width: width - 2 * border, height: area.height - 2 * border };
}

/** Makes a page as large as its space allows, in whole pixels. */
export function fit(page: Size, space: Size): Size {
  const scale = Math.min(space.width / page.width, space.height / page.height);
  return { width: Math.max(1, Math.round(page.width * scale)), height: Math.max(1, Math.round(page.height * scale)) };
}

/** Lays out the page images of a section. The track is the element that holds them. */
export function layOutPrinted(
  track: HTMLElement,
  blocks: PrintedBlock[],
  { firstPage, lastPage }: PageRange,
  width: number,
  visible: 1 | 2,
): Pages {
  const step = (width + gap) / visible;
  const count = lastPage - firstPage + 1;

  return {
    count,
    visible,

    pageOf({ block: number, offset }: Place): number {
      const block = blocks.find((block) => block.number >= number);
      if (!block) {
        return count - 1;
      }
      const turned = block.number === number ? startsOf(block).filter((start) => start <= offset).length : 0;
      return block.page - firstPage + turned;
    },

    placeAt(page: number): Place {
      const printed = firstPage + page;
      const block = blocks.find((block) => block.page + startsOf(block).length >= printed) ?? blocks[blocks.length - 1];
      const starts = startsOf(block);
      const offset = block.page >= printed ? 0 : (starts[printed - block.page - 1] ?? starts.at(-1) ?? 0);
      return { block: block.number, offset };
    },

    linesOn: () => [],

    show(page: number, animate: boolean): void {
      track.style.transitionProperty = animate ? "transform" : "none";
      track.style.transform = `translateX(${-page * step}px)`;
    },
  };
}

function startsOf(block: PrintedBlock): number[] {
  return block.pageStarts ?? [];
}
