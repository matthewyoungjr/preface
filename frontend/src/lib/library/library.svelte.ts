import { listBooks, removeBook, type BookSummary } from "../api/library";

class Library {
  books = $state<BookSummary[]>([]);
  status = $state<"loading" | "ready" | "failed">("loading");

  async load(): Promise<void> {
    try {
      this.books = await listBooks();
      this.status = "ready";
    } catch (error) {
      console.error("load library", error);
      this.status = "failed";
    }
  }

  async remove(id: string, withHighlights: boolean): Promise<void> {
    try {
      await removeBook(id, withHighlights);
    } finally {
      await this.load();
    }
  }
}

export const library = new Library();
