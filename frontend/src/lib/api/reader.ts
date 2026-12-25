import * as Service from "../../../bindings/bookreader/internal/app/service";
import type { OpenedBook, OpenedEntry, PageBlock } from "../../../bindings/bookreader/internal/library";

export type { OpenedBook, OpenedEntry, PageBlock };

export function openBook(id: string): Promise<OpenedBook> {
  return Service.OpenBook(id);
}

export async function getBlocks(sectionId: string): Promise<PageBlock[]> {
  return (await Service.GetSection(sectionId)).blocks ?? [];
}

export function openLink(address: string): Promise<void> {
  return Service.OpenLink(address);
}
