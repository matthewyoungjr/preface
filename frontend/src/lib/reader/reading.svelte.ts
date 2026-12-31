import { finishBook, getBlocks, savePosition, type Highlight, type OpenedBook, type PageBlock } from "../api/reader";
import { sectionEnd, type Pages, type Place } from "./pages";

interface SectionPlace {
  section: number;
  place: Place;
}

/** The book that is open, and the place in it. */
export class Reading {
  readonly book: OpenedBook;
  blocks = $state.raw<PageBlock[]>([]);
  /** The layout of the current section. It is missing while a section loads. */
  pages = $state.raw<Pages>();
  /** The first page on screen. */
  page = $state(0);
  section = $state(0);
  failed = $state(false);

  // The first character on screen, or the place that the reader asked for.
  // A new layout starts from it, so many changes of size do not move the text.
  #place = $state.raw<Place>({ block: 0, offset: 0 });
  #sections = new Map<number, Promise<PageBlock[]>>();
  #loading = false;
  // A look at a highlight does not change the saved place. The next page turn does.
  #isVisit = false;
  // A turn to the last page finishes the book. A jump to it does not.
  #isTurn = false;
  // The place of the turn to the last page. Each other move changes the place.
  #ending?: Place;
  #jump = $state.raw<{ from: SectionPlace; to: Place }>();

  constructor(book: OpenedBook) {
    this.book = book;
  }

  get sectionId(): string {
    return this.#ids[this.section];
  }

  /** The first place on screen, or the one that the reader went to. */
  get place(): Place {
    return this.#place;
  }

  isOnScreen(sectionId: string, place: Place): boolean {
    if (!this.pages || sectionId !== this.sectionId) {
      return false;
    }
    const page = this.pages.pageOf(place);
    return page >= this.page && page < this.page + this.pages.visible;
  }

  /** The number of characters before the current place, in the whole book. */
  get character(): number {
    return this.#characterAt(this.#place);
  }

  #characterAt(place: Place): number {
    const block = this.blocks.find((block) => block.number >= place.block);
    return (this.book.sections?.[this.section]?.start ?? 0) + (block?.start ?? 0) + place.offset;
  }

  /** The number of characters before the first one after the pages on screen. */
  get screenEnd(): number {
    const { sections, charCount } = this.book;
    const after = this.page + (this.pages?.visible ?? 1);
    if (!this.pages || after >= this.pages.count) {
      return sections?.[this.section + 1]?.start ?? charCount;
    }
    return this.#characterAt(this.pages.placeAt(after));
  }

  /** True on the last page, after a turn to it, or when the whole last chapter is on screen from its start. */
  get isOver(): boolean {
    const isRead = this.#ending === this.#place || this.#isAtSectionStart;
    return this.pages !== undefined && isRead && this.#isAtEnd;
  }

  get #isAtSectionStart(): boolean {
    return this.character === this.book.sections?.[this.section]?.start;
  }

  get #isAtEnd(): boolean {
    return this.screenEnd >= this.book.charCount;
  }

  /** Opens the saved place, or a highlight. */
  open(highlight?: Highlight): Promise<void> {
    const { position } = this.book;
    this.#isVisit = highlight !== undefined;
    const sectionId = highlight?.sectionId ?? position.sectionId;
    const block = highlight?.startBlock ?? position.block;
    const offset = highlight?.startOffset ?? position.offset;
    const section = this.#ids.indexOf(sectionId);
    return this.#load(Math.max(section, 0), { block, offset }, 1);
  }

  /** The view calls this when it has laid out the blocks, and after each change of size. */
  arrange(pages: Pages): void {
    const isNew = !this.pages;
    this.pages = pages;
    this.#show(pages.pageOf(this.#place), false);
    if (this.#place === sectionEnd) {
      this.#place = pages.placeAt(this.page);
    }
    if (isNew) {
      this.#loading = false;
      if (!this.#isVisit) {
        this.#save();
      }
      this.#isVisit = false;
      if (this.#isTurn) {
        this.#finishAtEnd();
      }
    }
  }

  /** Loads the blocks again after their colours change. The text and the place stay. */
  async reload(): Promise<void> {
    const { section } = this;
    this.#sections.clear();
    const blocks = await this.#blocksOf(section);
    if (section === this.section) {
      this.blocks = blocks;
      this.#prepareNeighbours();
    }
  }

  /** Forgets the pages, because another view lays them out next. The place stays. */
  clearPages(): void {
    this.pages = undefined;
  }

  async goTo(section: number, place: Place): Promise<void> {
    if (section !== this.section) {
      await this.#load(section, place, 1);
    } else if (this.pages) {
      this.#place = place;
      this.#show(this.pages.pageOf(place), false);
      this.#save();
    }
  }

  /** Goes to a place that is not on screen, and remembers the way back. */
  async visit(section: number, place: Place): Promise<void> {
    if (this.isOnScreen(this.#ids[section], place)) {
      return;
    }
    this.#jump = { from: { section: this.section, place: this.#place }, to: place };
    await this.goTo(section, place);
  }

  /** The place before a visit. Each other move changes the place, and then there is no way back. */
  get wayBack(): SectionPlace | undefined {
    return this.#jump?.to === this.#place ? this.#jump.from : undefined;
  }

  /** Turns to a place in this section, unless it is already on screen. */
  showPlace(place: Place): void {
    if (!this.pages) {
      return;
    }
    if (!this.isOnScreen(this.sectionId, place)) {
      this.#turnTo(this.pages.pageOf(place));
    }
  }

  async next(): Promise<void> {
    if (!this.pages || this.#loading) {
      return;
    }
    const page = this.page + this.pages.visible;
    if (page < this.pages.count) {
      this.#turnTo(page);
      this.#finishAtEnd();
      return;
    }
    await this.#load(this.section + 1, { block: 0, offset: 0 }, 1, true);
  }

  async previous(): Promise<void> {
    if (!this.pages || this.#loading) {
      return;
    }
    if (this.page > 0) {
      this.#turnTo(this.page - this.pages.visible);
      return;
    }
    await this.#load(this.section - 1, sectionEnd, -1);
  }

  get #ids(): string[] {
    return (this.book.sections ?? []).map((section) => section.id);
  }

  /** Loads a section. When it has nothing to show, it tries the one after it, or before it when step is -1. */
  async #load(section: number, place: Place, step: 1 | -1, isTurn = false): Promise<void> {
    this.#loading = true;
    try {
      for (let i = section; this.#ids[i]; i += step) {
        const blocks = await this.#blocksOf(i);
        if (blocks.length > 0) {
          this.section = i;
          this.#place = place;
          this.pages = undefined;
          this.#isTurn = isTurn;
          this.blocks = blocks;
          this.#prepareNeighbours();
          return;
        }
      }
    } catch (error) {
      console.error("load section", error);
      this.failed = true;
    }
    this.#loading = false;
  }

  #blocksOf(section: number): Promise<PageBlock[]> {
    const blocks = this.#sections.get(section) ?? getBlocks(this.#ids[section]);
    this.#sections.set(section, blocks);
    return blocks;
  }

  /** Keeps the sections before and after this one in memory, and no others. */
  #prepareNeighbours(): void {
    const near = [this.section - 1, this.section, this.section + 1].filter((i) => this.#ids[i]);
    for (const section of this.#sections.keys()) {
      if (!near.includes(section)) {
        this.#sections.delete(section);
      }
    }
    for (const section of near) {
      // A failure shows when the reader gets there.
      this.#blocksOf(section).catch(() => this.#sections.delete(section));
    }
  }

  #turnTo(page: number): void {
    this.#show(page, true);
    this.#place = this.pages!.placeAt(this.page);
    this.#save();
  }

  /** Two pages on screen always start with an even one. */
  #show(page: number, animate: boolean): void {
    this.page = page - (page % this.pages!.visible);
    this.pages!.show(this.page, animate);
  }

  #finishAtEnd(): void {
    if (this.#isAtEnd) {
      this.#ending = this.#place;
      finishBook(this.book.id).catch((error) => console.error("finish book", error));
    }
  }

  #save(): void {
    const { block, offset } = this.#place;
    savePosition(this.book.id, this.#ids[this.section], block, offset).catch((error) => console.error("save position", error));
  }
}
