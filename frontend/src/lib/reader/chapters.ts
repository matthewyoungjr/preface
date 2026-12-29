export interface Entry {
  depth: number;
  start: number;
}

/** A part of the footer line. Both numbers count characters. */
interface Chapter {
  start: number;
  length: number;
}

export const wordsPerMinute = 230;
// An average for European languages, with the space.
const charactersPerWord = 6;

/** Cuts the book at its top-level contents entries. Text before the first entry is a part of its own. */
export function findChapters(contents: Entry[], bookLength: number): Chapter[] {
  const top = Math.min(...contents.map((entry) => entry.depth));
  const starts = contents.filter((entry) => entry.depth === top).map((entry) => entry.start);
  const cuts = [...new Set([0, ...starts, bookLength])].sort((a, b) => a - b);
  return cuts.slice(0, -1).map((start, i) => ({ start, length: cuts[i + 1] - start }));
}

export function chapterAt(chapters: Chapter[], character: number): Chapter | undefined {
  return chapters.findLast((chapter) => chapter.start <= character);
}

/** How much of the chapter is before the character, from 0 to 1. */
export function shareRead(chapter: Chapter, character: number): number {
  return Math.min(Math.max((character - chapter.start) / chapter.length, 0), 1);
}

export function minutesLeft(chapter: Chapter, character: number): number {
  return minutesToRead(chapter.start + chapter.length - character);
}

export function minutesToRead(characters: number): number {
  return Math.max(1, Math.ceil(characters / charactersPerWord / wordsPerMinute));
}

/** Returns the index of a section, or -1. */
export function sectionIndex(book: { sections: { id: string }[] | null }, id: string): number {
  return (book.sections ?? []).findIndex((section) => section.id === id);
}

/** Returns the title of the contents entry that a place belongs to. Section is an index. */
export function chapterTitle(
  contents: (Entry & { section: number; block: number; title: string })[],
  section: number,
  block: number,
): string {
  const entry = contents.findLast((entry) => entry.section < section || (entry.section === section && entry.block <= block));
  return entry?.title ?? "";
}

/** Returns the index of the contents entry that the character belongs to, or -1 before the first one. */
export function entryAt(contents: Entry[], character: number): number {
  return contents.findLastIndex((entry) => entry.start <= character);
}
