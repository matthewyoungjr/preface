import { getNote, keepNote, type Highlight, type PageBlock } from "../api/reader";
import { settings } from "../ui/settings.svelte";
import type HighlightPopup from "./HighlightPopup.svelte";
import type { Picked } from "./MarkedText.svelte";
import type { Marks } from "./marks.svelte";
import type { Reading } from "./reading.svelte";

/** The footnote, the language menu and the highlight pop-up. Only one of them is open at a time. */
export class Popups {
  footnote = $state.raw<{ html: string; anchor: DOMRect }>();
  languageMenu = $state.raw<{ sectionId: string; block: number }>();
  picked = $state.raw<Picked>();
  /** The component that shows the picked text. It holds the note that the reader writes. */
  highlightPopup = $state<HighlightPopup>();
  /** The focus goes back to the element that opened the pop-up. */
  opener = $state.raw<HTMLElement>();
  /** The highlight that the Notes list wants to edit. */
  wanted = $state.raw<Highlight>();
  readonly isOpen = $derived(Boolean(this.footnote || this.picked || this.languageMenu));

  readonly #bookId: string;
  readonly #reading: Reading;
  readonly #marks: Marks;
  readonly #tryToSave: (change: Promise<unknown>) => Promise<void>;

  constructor(bookId: string, reading: Reading, marks: Marks, tryToSave: (change: Promise<unknown>) => Promise<void>) {
    this.#bookId = bookId;
    this.#reading = reading;
    this.#marks = marks;
    this.#tryToSave = tryToSave;
  }

  async openNote(key: string, mark: HTMLElement): Promise<void> {
    try {
      const html = await getNote(this.#bookId, key);
      this.close();
      this.footnote = { html, anchor: mark.getBoundingClientRect() };
      this.opener = mark;
    } catch (error) {
      console.error("open note", error);
    }
  }

  /** A second press on the label closes the menu. */
  toggleLanguageMenu(block: PageBlock, label: HTMLElement): void {
    const isOpen = this.languageMenu !== undefined && this.opener === label;
    this.close();
    this.opener = label;
    this.languageMenu = isOpen ? undefined : { sectionId: this.#reading.sectionId, block: block.number };
  }

  openHighlight(next: Picked): void {
    this.footnote = this.languageMenu = undefined;
    this.picked = next;
    this.opener = this.wanted && this.opener;
    this.wanted = undefined;
  }

  /** The highlight opens when the page shows it. */
  openWhenShown(highlight: Highlight): void {
    this.close();
    this.opener = document.activeElement as HTMLElement;
    this.wanted = highlight;
  }

  /** A changed or a new note is saved. */
  close(): void {
    if (this.picked && this.highlightPopup?.hasNewNote()) {
      this.highlightPopup.save();
    }
    this.footnote = this.picked = this.languageMenu = undefined;
  }

  closeWithKeyboard(): void {
    this.#returnFocus();
    if (this.picked && !this.picked.highlight) {
      // Escape drops a new note.
      this.keepUnfinished(settings.highlightColor, "");
      this.picked = undefined;
      return;
    }
    this.close();
  }

  /** Without this, quitting the app loses the note that the reader writes. */
  keepUnfinished(color: string, note: string): void {
    const { span, highlight } = this.picked!;
    if (highlight) {
      keepNote(highlight.id, color, note);
    } else {
      this.#marks.keepNew(this.#reading.sectionId, span, color, note);
    }
  }

  async saveHighlight(color: string, note: string): Promise<void> {
    const { span, highlight } = this.picked!;
    const { sectionId } = this.#reading;
    this.picked = undefined;
    this.#returnFocus();
    await this.#tryToSave(
      highlight ? this.#marks.change(highlight.id, color, note) : this.#marks.highlight(sectionId, span, color, note),
    );
  }

  removeHighlight(): void {
    const { highlight } = this.picked!;
    this.picked = undefined;
    void this.#tryToSave(this.#marks.removeHighlight(highlight!.id));
  }

  #returnFocus() {
    this.opener?.focus({ preventScroll: true });
    getSelection()?.removeAllRanges();
  }
}
