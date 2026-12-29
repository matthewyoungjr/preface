import {
  addBookmark,
  addHighlight,
  changeHighlight,
  keepHighlight,
  removeBookmark,
  removeHighlight,
  type Bookmark,
  type Highlight,
  type OpenedBook,
} from "../api/reader";
import type { Place } from "./pages";
import type { Span } from "./span";

export const colors = ["blue", "amber", "rose"] as const;

/** The highlights and bookmarks of the open book. A change shows after Go has saved it. */
export class Marks {
  highlights = $state.raw<Highlight[]>([]);
  bookmarks = $state.raw<Bookmark[]>([]);
  readonly #bookId: string;

  constructor(book: OpenedBook) {
    this.#bookId = book.id;
    this.highlights = book.highlights ?? [];
    this.bookmarks = book.bookmarks ?? [];
  }

  async highlight(sectionId: string, span: Span, color: string, note: string): Promise<void> {
    const added = await addHighlight(this.#bookId, sectionId, span, color, note);
    this.highlights = [...this.highlights, added];
  }

  /** Go adds this highlight only if the app quits before the pop-up closes. An empty note forgets it. */
  keepNew(sectionId: string, span: Span, color: string, note: string): void {
    keepHighlight(this.#bookId, sectionId, span, color, note);
  }

  async change(id: string, color: string, note: string): Promise<void> {
    await changeHighlight(id, color, note);
    this.highlights = this.highlights.map((h) => (h.id === id ? { ...h, color, note } : h));
  }

  async removeHighlight(id: string): Promise<void> {
    await removeHighlight(id);
    this.highlights = this.highlights.filter((h) => h.id !== id);
  }

  async bookmark(sectionId: string, { block, offset }: Place): Promise<void> {
    const added = await addBookmark(this.#bookId, sectionId, block, offset);
    this.bookmarks = [...this.bookmarks, added];
  }

  async removeBookmark(id: string): Promise<void> {
    await removeBookmark(id);
    this.bookmarks = this.bookmarks.filter((b) => b.id !== id);
  }
}
