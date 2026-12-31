import { minutesToRead } from "../reader/chapters.ts";

/** What the library needs to know of a book to filter and sort it. */
export interface ShelfBook {
  title: string;
  author: string;
  status: string;
  percent: number;
  /** Empty for a book that was never opened. */
  openedAt: string;
  /** The ids of its collections. */
  collections: string[] | null;
}

type Progress = Pick<ShelfBook, "status" | "percent">;

interface NamedCollection {
  id: string;
  name: string;
}

/** The groups that every library has. All but the first have the name of a status. */
export const groups = [
  { id: "all", name: "All books" },
  { id: "reading", name: "Reading" },
  { id: "unread", name: "Unread" },
  { id: "finished", name: "Finished" },
];

/** Returns the books of a group or a collection. */
export function booksIn<Book extends ShelfBook>(books: Book[], group: string): Book[] {
  if (group === "all") {
    return books;
  }
  return books.filter((book) => book.status === group || book.collections?.includes(group));
}

/** The book that the reader read last and did not finish. The books come with the last opened first. */
export function bookToContinue<Book extends { id: string; status: string }>(books: Book[], finishedId: string): Book | undefined {
  return books.find(({ id, status }) => status === "reading" && id !== finishedId);
}

/** What the reader can mark a book as. */
export function marksFor(status: string): { status: string; name: string }[] {
  if (status !== "finished") {
    return [{ status: "finished", name: "Mark as finished" }];
  }
  return [
    { status: "unread", name: "Mark as unread" },
    { status: "reading", name: "Mark as reading" },
  ];
}

/** An unread book can keep a saved place, and a finished one is rarely saved at 100%. */
export function percentRead({ status, percent }: Progress): number {
  return { unread: 0, finished: 100 }[status] ?? percent;
}

/** How long the rest of a book takes. It is empty for a finished book and for one without text. */
export function timeLeftText({ status, percent }: Progress, charCount: number): string {
  if (status === "finished" || charCount === 0) {
    return "";
  }
  const minutes = minutesToRead(charCount * (1 - percentRead({ status, percent }) / 100));
  return minutes < 60 ? `About ${minutes} min left` : `About ${Math.round(minutes / 60)} h left`;
}

export function progressText({ status, percent }: ShelfBook): string {
  switch (status) {
    case "finished":
      return "Finished";
    case "unread":
      return "Not started";
    default:
      return `${percent}%`;
  }
}

/** The names of the collections of a book, in the order of the left column. */
export function collectionText(book: ShelfBook, collections: NamedCollection[]): string {
  const own = collections.filter(({ id }) => book.collections?.includes(id));
  return own.map(({ name }) => name).join(", ");
}

function progressOf({ status, percent }: ShelfBook): number {
  return { unread: -1, finished: 101 }[status] ?? percent;
}

const inOrder = new Intl.Collator("en", { numeric: true, sensitivity: "base" });

/** Books without a value stay at the end, in both directions. */
export function sortBooks<Book extends ShelfBook>(
  books: Book[],
  column: string,
  descending: boolean,
  collections: NamedCollection[],
): Book[] {
  const direction = descending ? -1 : 1;
  if (column === "progress") {
    return books.toSorted((a, b) => direction * (progressOf(a) - progressOf(b)));
  }
  const values = new Map(books.map((book) => [book, textIn(column, book, collections)]));
  return books.toSorted((a, b) => {
    const [first, second] = [values.get(a)!, values.get(b)!];
    if (first === "" || second === "") {
      return Number(first === "") - Number(second === "");
    }
    return direction * inOrder.compare(first, second);
  });
}

function textIn(column: string, book: ShelfBook, collections: NamedCollection[]): string {
  switch (column) {
    case "title":
      return book.title;
    case "author":
      return book.author;
    case "collection":
      return collectionText(book, collections);
    default:
      return book.openedAt;
  }
}

/** Returns "Today", "Yesterday", "22 Dec", or "22 Dec 2025" when the year is not this one. */
export function dayText(time: string, now: Date): string {
  if (time === "") {
    return "Never";
  }
  const day = new Date(time);
  const yesterday = new Date(now.getFullYear(), now.getMonth(), now.getDate() - 1);
  switch (day.toDateString()) {
    case now.toDateString():
      return "Today";
    case yesterday.toDateString():
      return "Yesterday";
  }
  const year = day.getFullYear() === now.getFullYear() ? undefined : "numeric";
  return day.toLocaleDateString("en-GB", { day: "numeric", month: "short", year });
}
