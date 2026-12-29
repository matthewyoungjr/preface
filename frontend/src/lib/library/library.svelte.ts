import {
  addCollection,
  listBooks,
  listCollections,
  putInCollection,
  removeBook,
  removeCollection,
  removeCover,
  renameCollection,
  saveDetails,
  setCover,
  setStatus,
  type BookSummary,
  type Collection,
  type Details,
  type Status,
} from "../api/library";

class Library {
  books = $state.raw<BookSummary[]>([]);
  collections = $state.raw<Collection[]>([]);
  status = $state<"loading" | "ready" | "failed">("loading");
  /** The group or the collection that shows. It stays while a book is open. */
  group = $state("all");

  async load(): Promise<void> {
    try {
      [this.books, this.collections] = await Promise.all([listBooks(), listCollections()]);
      this.status = "ready";
    } catch (error) {
      console.error("load library", error);
      this.status = "failed";
    }
  }

  remove(id: string, withHighlights: boolean): Promise<void> {
    return this.#change(removeBook(id, withHighlights));
  }

  saveDetails(id: string, details: Details): Promise<void> {
    return this.#change(saveDetails(id, details));
  }

  /** Without a path, the cover of the book itself comes back. */
  setCover(id: string, path?: string): Promise<void> {
    return this.#change(path ? setCover(id, path) : removeCover(id));
  }

  setStatus(id: string, status: Status): Promise<void> {
    return this.#change(setStatus(id, status));
  }

  /** Returns why a collection cannot have this name, or nothing. */
  nameProblem(name: string, ownId = ""): string {
    const isTaken = this.collections.some((c) => c.id !== ownId && c.name.toLowerCase() === name.trim().toLowerCase());
    return isTaken ? "Another collection has this name." : "";
  }

  addCollection(name: string): Promise<void> {
    return this.#change(addCollection(name));
  }

  renameCollection(id: string, name: string): Promise<void> {
    return this.#change(renameCollection(id, name));
  }

  async removeCollection(id: string): Promise<void> {
    await this.#change(removeCollection(id));
    this.group = "all";
  }

  putInCollection(collectionId: string, bookId: string, isIn: boolean): Promise<void> {
    return this.#change(putInCollection(collectionId, bookId, isIn));
  }

  async #change(change: Promise<void>): Promise<void> {
    try {
      await change;
    } finally {
      await this.load();
    }
  }
}

export const library = new Library();
