/** The top and the bottom of a line of text, in pixels from the top of the page. */
export interface Line {
  top: number;
  bottom: number;
}

const clearLines = 3;
const largestMargin = 4;

/** Joins the boxes of words, small raised numbers and images that stand on the same line. */
export function joinLines(boxes: Line[]): Line[] {
  const lines: Line[] = [];
  for (const { top, bottom } of boxes.toSorted((a, b) => a.top - b.top || b.bottom - a.bottom)) {
    const last = lines.at(-1);
    const shared = last ? Math.min(last.bottom, bottom) - top : 0;
    if (last && shared > Math.min(last.bottom - last.top, bottom - top) / 2) {
      last.bottom = Math.max(last.bottom, bottom);
    } else {
      lines.push({ top, bottom });
    }
  }
  return lines;
}

/** Keeps three lines on the page. A page can also have fewer. */
export function firstClearLine(lines: Line[], wanted: number): number {
  return Math.max(0, Math.min(wanted, lines.length - clearLines));
}

/** Returns the clear part of a page. Its edges are between two lines, so they never cut one. */
export function clearPart(lines: Line[], first: number): Line {
  const last = Math.min(first + clearLines, lines.length) - 1;
  return {
    top: lines[first].top - marginBetween(lines[first - 1], lines[first]),
    bottom: lines[last].bottom + marginBetween(lines[last], lines[last + 1]),
  };
}

function marginBetween(above: Line | undefined, below: Line | undefined): number {
  return above && below ? Math.min((below.top - above.bottom) / 2, largestMargin) : largestMargin;
}

/** Returns the line closest to a height on the page. */
export function lineAt(lines: Line[], y: number): number {
  const below = lines.findIndex((line) => y < line.bottom);
  if (below < 1) {
    return below === 0 ? 0 : lines.length - 1;
  }
  return y - lines[below - 1].bottom < lines[below].top - y ? below - 1 : below;
}
