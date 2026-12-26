import { searchBook, type Match } from "../api/reader";

/** The search in the open book. */
export class Search {
  query = $state("");
  matches = $state.raw<Match[]>([]);
  hasMore = $state(false);
  status = $state<"idle" | "done" | "failed">("idle");
  /** The match that the reader went to. */
  current = $state.raw<Match>();
  readonly #bookId: string;

  constructor(bookId: string) {
    this.#bookId = bookId;
  }

  async run(): Promise<void> {
    const query = this.query;
    try {
      const { matches, hasMore } = await searchBook(this.#bookId, query);
      // The reader can type faster than the answers come.
      if (query === this.query) {
        this.#show(matches ?? [], hasMore, query.trim().length < 2 ? "idle" : "done");
      }
    } catch (error) {
      console.error("search", error);
      this.#show([], false, "failed");
    }
  }

  clear(): void {
    this.query = "";
    this.#show([], false, "idle");
  }

  /** Returns the match after the current one. After the last one comes the first. */
  next(): Match | undefined {
    const index = this.current ? this.matches.indexOf(this.current) : -1;
    return this.matches[(index + 1) % this.matches.length];
  }

  #show(matches: Match[], hasMore: boolean, status: "idle" | "done" | "failed") {
    this.matches = matches;
    this.hasMore = hasMore;
    this.status = status;
    this.current = undefined;
  }
}
