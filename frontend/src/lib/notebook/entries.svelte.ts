import { searchNotebook, type NotebookBook, type NotebookEntry } from "../api/notebook";
import { changeHighlight, removeHighlight } from "../api/reader";

/** The highlights of all books. */
export class NotebookEntries {
  query = $state("");
  /** The id of the book to show. It is empty for all books. */
  bookId: string;
  books = $state.raw<NotebookBook[]>([]);
  status = $state<"loading" | "ready" | "failed">("loading");
  #entries = $state.raw<NotebookEntry[]>([]);

  constructor(bookId: string) {
    this.bookId = $state(bookId);
  }

  get entries(): NotebookEntry[] {
    return this.bookId ? this.#entries.filter((entry) => entry.bookId === this.bookId) : this.#entries;
  }

  async load(): Promise<void> {
    const query = this.query;
    try {
      const { books, entries } = await searchNotebook(query);
      // The reader can type faster than the answers come.
      if (query === this.query) {
        this.#show(books ?? [], entries ?? []);
      }
    } catch (error) {
      console.error("load notebook", error);
      this.status = "failed";
    }
  }

  async change(id: string, color: string, note: string): Promise<void> {
    await changeHighlight(id, color, note);
    await this.load();
  }

  async remove(id: string): Promise<void> {
    await removeHighlight(id);
    await this.load();
  }

  #show(books: NotebookBook[], entries: NotebookEntry[]): void {
    this.books = books;
    this.#entries = entries;
    this.status = "ready";
    // The last highlight of the book can be gone.
    if (!books.some((book) => book.id === this.bookId)) {
      this.bookId = "";
    }
  }
}
