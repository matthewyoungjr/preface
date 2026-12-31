import { getBookInfo, keepDetails, type BookInfo, type Details } from "../api/library";
import { notSaved } from "../ui/messages";
import { library } from "./library.svelte";

/** The details of one book, while the reader changes them. */
export class EditedDetails {
  info = $state.raw<BookInfo>();
  /** What went wrong, or an empty text. */
  problem = $state("");
  readonly #bookId: string;
  // One save at a time, so the last change also arrives last.
  #saving = Promise.resolve();

  constructor(bookId: string) {
    this.#bookId = bookId;
  }

  async load(): Promise<void> {
    try {
      this.info = await getBookInfo(this.#bookId);
    } catch (error) {
      console.error("load book details", error);
      this.problem = "The details of this book couldn’t be loaded. Go back and try again.";
    }
  }

  async tryTo(change: Promise<void>, message = notSaved): Promise<void> {
    this.problem = "";
    try {
      await change;
    } catch (error) {
      console.error("change book details", error);
      this.problem = message;
      await this.load();
    }
  }

  change(changed: Partial<Details>): void {
    const details = { ...this.info!.details, ...changed };
    this.info = { ...this.info!, details };
    this.#saving = this.#saving.then(() => this.tryTo(library.saveDetails(this.#bookId, details)));
  }

  /** Go saves this text only if the app quits before change. */
  keep(unfinished: Partial<Details>): void {
    keepDetails(this.#bookId, { ...this.info!.details, ...unfinished });
  }
}
