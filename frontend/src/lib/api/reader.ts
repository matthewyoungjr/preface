import { Clipboard } from "@wailsio/runtime";
import * as Service from "../../../bindings/bookreader/internal/app/service";
import { Layout } from "../../../bindings/bookreader/internal/library";
import type { OpenedBook, OpenedEntry, PageBlock } from "../../../bindings/bookreader/internal/library";

export { Layout };
export type { OpenedBook, OpenedEntry, PageBlock };

/** Remembers the layout for this book. */
export function saveLayout(bookId: string, layout: string): Promise<void> {
  return Service.SetLayout(bookId, layout as Layout);
}

export function copyText(text: string): Promise<void> {
  return Clipboard.SetText(text);
}

export function openBook(id: string): Promise<OpenedBook> {
  return Service.OpenBook(id);
}

export async function getBlocks(sectionId: string): Promise<PageBlock[]> {
  return (await Service.GetSection(sectionId)).blocks ?? [];
}

/** The HTML of a footnote. Go has cleaned it. */
export function getNote(bookId: string, key: string): Promise<string> {
  return Service.GetNote(bookId, key);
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
