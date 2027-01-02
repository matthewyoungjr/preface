import { getBlocks, type OpenedBook, type PageBlock } from "../api/reader";
import { sectionIndex } from "./chapters";
import type { Reading } from "./reading.svelte";

/** The listing that stays beside the page while the reader goes on. */
export class Pinned {
  listing = $state.raw<{ sectionId: string; block: PageBlock }>();
  readonly #book: OpenedBook;
  readonly #reading: Reading;

  constructor(book: OpenedBook, reading: Reading) {
    this.#book = book;
    this.#reading = reading;
  }

  /** The number of the pinned block, when it is in the open section. */
  readonly blockHere = $derived.by(() =>
    this.listing?.sectionId === this.#reading.sectionId ? this.listing.block.number : undefined,
  );

  toggle(block: PageBlock): void {
    this.listing = block.number === this.blockHere ? undefined : { sectionId: this.#reading.sectionId, block };
  }

  unpin(): void {
    this.listing = undefined;
  }

  showInBook(): void {
    const { sectionId, block } = this.listing!;
    void this.#reading.visit(sectionIndex(this.#book, sectionId), { block: block.number, offset: 0 });
  }

  /** Gets the listing again, with its new colours. It can be in another section than the page. */
  async reload(): Promise<void> {
    if (this.listing) {
      const { sectionId, block } = this.listing;
      const blocks = await getBlocks(sectionId);
      this.listing = { sectionId, block: blocks.find(({ number }) => number === block.number) ?? block };
    }
  }
}
