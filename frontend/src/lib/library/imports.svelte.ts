import { importBook, ImportStatus, type ImportProgress } from "../api/library";
import { library } from "./library.svelte";

export interface ImportRow {
  id: number;
  path: string;
  state: "waiting" | "converting" | "added" | "failed";
  message: string;
  /** The book in the library. It is empty until the file is added. */
  bookId: string;
}

/** Imports files one at a time, so that each file has its own result and its own Stop button. */
class Imports {
  rows = $state<ImportRow[]>([]);
  #nextId = 0;
  #running = false;
  #stopCurrent: (() => void) | undefined;

  add(paths: string[]): void {
    for (const path of paths) {
      this.rows.push({ id: this.#nextId++, path, state: "waiting", message: "Waiting", bookId: "" });
    }
    void this.#run();
  }

  showProgress({ path, unit, done, total }: ImportProgress): void {
    const row = this.rows.find((row) => row.state === "converting" && row.path === path);
    if (row) {
      row.message = `Converting, ${unit} ${done} of ${total}`;
    }
  }

  stop(row: ImportRow): void {
    if (row.state === "converting") {
      this.#stopCurrent?.();
    }
    this.dismiss(row);
  }

  dismiss(row: ImportRow): void {
    this.rows = this.rows.filter((other) => other.id !== row.id);
  }

  async #run(): Promise<void> {
    if (this.#running) {
      return;
    }
    this.#running = true;
    const next = () => this.rows.find((row) => row.state === "waiting");
    for (let row = next(); row; row = next()) {
      await this.#import(row);
    }
    this.#running = false;
  }

  async #import(row: ImportRow): Promise<void> {
    row.state = "converting";
    row.message = "Converting";
    const call = importBook(row.path);
    this.#stopCurrent = () => void call.cancel();
    try {
      const result = (await call)?.[0];
      row.state = hasBook(result?.status) ? "added" : "failed";
      row.message = result?.message ?? "";
      row.bookId = result?.bookId ?? "";
    } catch (error) {
      // A stopped import also ends here, but its row is already gone.
      row.state = "failed";
      row.message = "This file couldn't be added";
      console.error("import", error);
    }
    await library.load();
  }
}

function hasBook(status: ImportStatus | undefined): boolean {
  return status === ImportStatus.Added || status === ImportStatus.Duplicate;
}

export const imports = new Imports();
