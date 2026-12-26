// Relative imports need the ending, because Node also runs this file in the tests.
import { countCodePoints, toCodePoints, toIndex } from "./characters.ts";

/** A piece of text in the current section. The offsets count code points, and the end is not part of it. */
export interface Span {
  startBlock: number;
  startOffset: number;
  endBlock: number;
  endOffset: number;
}

/** Orders two places in the same section. */
export function comparePlaces(blockA: number, offsetA: number, blockB: number, offsetB: number): number {
  return blockA - blockB || offsetA - offsetB;
}

export function contains(span: Span, block: number, offset: number): boolean {
  return (
    comparePlaces(span.startBlock, span.startOffset, block, offset) <= 0 &&
    comparePlaces(block, offset, span.endBlock, span.endOffset) < 0
  );
}

export function isSameSpan(a: Span, b: Span): boolean {
  return (
    comparePlaces(a.startBlock, a.startOffset, b.startBlock, b.startOffset) === 0 &&
    comparePlaces(a.endBlock, a.endOffset, b.endBlock, b.endOffset) === 0
  );
}

/** An element holds the text of a block from this offset on. A printed page has one for each word. */
interface Piece {
  block: number;
  start: number;
  text: string;
}

/** Returns which part of the piece is in the span, as indexes in its text. */
export function partInSpan({ block, start, text }: Piece, span: Span): [from: number, to: number] | undefined {
  if (block < span.startBlock || block > span.endBlock) {
    return undefined;
  }
  const from = block === span.startBlock ? toIndex(text, span.startOffset - start) : 0;
  const to = block === span.endBlock ? toIndex(text, span.endOffset - start) : text.length;
  return from < to ? [from, to] : undefined;
}

function pieceOf(element: HTMLElement): Piece {
  return { block: Number(element.dataset.block), start: Number(element.dataset.start ?? 0), text: element.textContent };
}

function piecesIn(root: HTMLElement): HTMLElement[] {
  return [...root.querySelectorAll<HTMLElement>("[data-block]")];
}

/** Returns the parts of the page that show a span. Each part is inside one element with book text. */
export function rangesOf(root: HTMLElement, span: Span): Range[] {
  return piecesIn(root).flatMap((element) => {
    const part = partInSpan(pieceOf(element), span);
    return part ? [rangeIn(element, ...part)] : [];
  });
}

function rangeIn(element: HTMLElement, from: number, to: number): Range {
  const range = document.createRange();
  const walker = document.createTreeWalker(element, NodeFilter.SHOW_TEXT);
  let start = 0;
  for (let node = walker.nextNode() as Text | null; node; node = walker.nextNode() as Text | null) {
    const end = start + node.length;
    if (from >= start && from < end) {
      range.setStart(node, from - start);
    }
    if (to <= end) {
      range.setEnd(node, to - start);
      break;
    }
    start = end;
  }
  return range;
}

/** Returns the book text in a selection. Labels and buttons between the blocks do not count. */
export function spanOf(root: HTMLElement, selection: Range): Span | undefined {
  const selected = piecesIn(root).filter((element) => selection.intersectsNode(element));
  const first = selected[0];
  const last = selected.at(-1);
  if (!first || !last) {
    return undefined;
  }
  const { block: startBlock, start: firstStart } = pieceOf(first);
  const { block: endBlock, start: lastStart, text } = pieceOf(last);
  const startOffset = firstStart + (offsetIn(first, selection.startContainer, selection.startOffset) ?? 0);
  const endOffset = lastStart + (offsetIn(last, selection.endContainer, selection.endOffset) ?? countCodePoints(text));
  const span = { startBlock, startOffset, endBlock, endOffset };
  return comparePlaces(startBlock, startOffset, endBlock, endOffset) < 0 ? span : undefined;
}

/** Returns the code points before a point in the text of an element, or nothing when the point is outside. */
function offsetIn(element: HTMLElement, node: Node, offset: number): number | undefined {
  if (!element.contains(node)) {
    return undefined;
  }
  const before = document.createRange();
  before.setStart(element, 0);
  before.setEnd(node, offset);
  const text = before.toString();
  return toCodePoints(text, text.length);
}

/** Returns the text of a span. Two blocks get a line break between them. */
export function textOf(root: HTMLElement, span: Span): string {
  let text = "";
  let previous: number | undefined;
  for (const element of piecesIn(root)) {
    const piece = pieceOf(element);
    const part = partInSpan(piece, span);
    if (part) {
      text += (previous === undefined || previous === piece.block ? "" : "\n") + piece.text.slice(...part);
      previous = piece.block;
    }
  }
  return text;
}

/** Returns the place of the character under the pointer. */
export function placeAt(root: HTMLElement, x: number, y: number): { block: number; offset: number } | undefined {
  const caret = document.caretRangeFromPoint(x, y);
  const element = caret?.startContainer.parentElement?.closest<HTMLElement>("[data-block]");
  if (!caret || !element || !root.contains(element)) {
    return undefined;
  }
  const { block, start } = pieceOf(element);
  return { block, offset: start + (offsetIn(element, caret.startContainer, caret.startOffset) ?? 0) };
}
