import { settings } from "../ui/settings.svelte";
import type { Reading } from "./reading.svelte";
import { clearPart, firstClearLine, lineAt } from "./ruler";

/** The reading ruler. It leaves three lines of one column clear. */
export class Ruler {
  readonly #reading: Reading;
  #wantedColumn = $state(0);
  #wantedLine = $state(0);

  constructor(reading: Reading) {
    this.#reading = reading;
  }

  /** The lines of each column on screen. */
  readonly #columns = $derived.by(() => {
    const { pages, page } = this.#reading;
    if (!settings.readingRuler || !pages) {
      return [];
    }
    return Array.from({ length: pages.visible }, (_, i) => pages.linesOn(page + i));
  });

  // The last page of a chapter can leave the second column empty.
  readonly #column = $derived(
    this.#columns[this.#wantedColumn]?.length ? this.#wantedColumn : this.#columns.findLastIndex((lines) => lines.length > 0),
  );
  readonly #lines = $derived(this.#columns[this.#column] ?? []);
  readonly #line = $derived(firstClearLine(this.#lines, this.#wantedLine));

  readonly clear = $derived(
    this.#lines.length > 0 ? { column: this.#column, ...clearPart(this.#lines, this.#line) } : undefined,
  );

  /** Puts the line under the pointer in the middle. */
  follow(column: number, y: number): void {
    const lines = this.#columns[column];
    if (lines?.length) {
      this.#wantedColumn = column;
      this.#wantedLine = lineAt(lines, y) - 1;
    }
  }

  /** Moves one line. Returns false when the next line is on another page. */
  move(step: 1 | -1): boolean {
    const line = this.#line + step;
    if (line === firstClearLine(this.#lines, line)) {
      this.#wantedLine = line;
      return true;
    }
    if (!this.#columns[this.#column + step]?.length) {
      return false;
    }
    this.#wantedColumn = this.#column + step;
    this.#wantedLine = step === 1 ? 0 : Infinity;
    return true;
  }

  /** Goes to the first lines on screen, or to the last ones when step is -1. */
  start(step: 1 | -1): void {
    this.#wantedColumn = step === 1 ? 0 : 1;
    this.#wantedLine = step === 1 ? 0 : Infinity;
  }
}
