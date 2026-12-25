import * as Service from "../../../bindings/bookreader/internal/app/service";
import type { OpenedBook, OpenedEntry, PageBlock } from "../../../bindings/bookreader/internal/library";

export type { OpenedBook, OpenedEntry, PageBlock };

export function openBook(id: string): Promise<OpenedBook> {
  return Service.OpenBook(id);
}

export async function getBlocks(sectionId: string): Promise<PageBlock[]> {
  return (await Service.GetSection(sectionId)).blocks ?? [];
}

/** Go adds the quote from the stored text and saves a moment later. */
export function savePosition(bookId: string, sectionId: string, block: number, offset: number): Promise<void> {
  return Service.SavePosition(bookId, { sectionId, block, offset, quote: "" });
}

/** The image of a printed page. Width is in pixels of the screen. */
export function pageAddress(bookId: string, page: number, width: number): string {
  return `/books/${encodeURIComponent(bookId)}/pages/${page}?width=${width}`;
}

export function openLink(address: string): Promise<void> {
  return Service.OpenLink(address);
}
