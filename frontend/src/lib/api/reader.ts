import { Clipboard } from "@wailsio/runtime";
import * as Service from "../../../bindings/github.com/matthewyoungjr/preface/internal/app/service";
import { Layout } from "../../../bindings/github.com/matthewyoungjr/preface/internal/library";
import type { Word } from "../../../bindings/github.com/matthewyoungjr/preface/internal/importer/pdf";
import type { Highlight, LanguageMenu, Match, OpenedBook, OpenedEntry, PageBlock, SearchResult } from "../../../bindings/github.com/matthewyoungjr/preface/internal/library";
import { Status, type Bookmark } from "../../../bindings/github.com/matthewyoungjr/preface/internal/store";
import type { Span } from "../reader/span";
import { inTurn } from "./turns";

export { Layout };
export type { Bookmark, Highlight, LanguageMenu, Match, OpenedBook, OpenedEntry, PageBlock, Word };

export function saveLayout(bookId: string, layout: string): Promise<void> {
  return Service.SetLayout(bookId, layout as Layout);
}

export function copyText(text: string): Promise<void> {
  return Clipboard.SetText(text);
}

export function openBook(id: string): Promise<OpenedBook> {
  return Service.OpenBook(id);
}

/** Go does not change the text of an open book. This call lets it go on, after everything from the book is saved. */
export function closeBook(id: string): void {
  inTurn(() => Service.CloseBook(id)).catch((error) => console.error("close book", error));
}

export async function getBlocks(sectionId: string): Promise<PageBlock[]> {
  return (await Service.Section(sectionId)).blocks ?? [];
}

export function getLanguageMenu(bookId: string, sectionId: string, block: number): Promise<LanguageMenu> {
  return Service.LanguageMenu(bookId, sectionId, block);
}

/** Corrects one listing, or all with the same label. An empty language is plain text, and null lets Go find it again. */
export function chooseLanguage(bookId: string, sectionId: string, block: number, forAll: boolean, language: string | null): Promise<void> {
  return Service.ChooseLanguage(bookId, sectionId, block, forAll, language);
}

/** The HTML of a footnote. Go has cleaned it. */
export function getNote(bookId: string, key: string): Promise<string> {
  return Service.Note(bookId, key);
}

/** Go takes the quote from the stored text, and leaves out the spaces around it. */
export function addHighlight(bookId: string, sectionId: string, span: Span, color: string, note: string): Promise<Highlight> {
  return inTurn(() => Service.AddHighlight(bookId, { ...span, sectionId, quote: "" }, color, note));
}

/** Go adds this highlight only if the app quits before addHighlight. An empty note adds nothing. */
export function keepHighlight(bookId: string, sectionId: string, span: Span, color: string, note: string): void {
  inTurn(() => Service.KeepHighlight(bookId, { ...span, sectionId, quote: "" }, color, note)).catch((error) =>
    console.error("keep highlight", error),
  );
}

export function changeHighlight(id: string, color: string, note: string): Promise<void> {
  return inTurn(() => Service.ChangeHighlight(id, color, note));
}

/** Go saves this note only if the app quits before changeHighlight. */
export function keepNote(id: string, color: string, note: string): void {
  inTurn(() => Service.KeepNote(id, color, note)).catch((error) => console.error("keep note", error));
}

export function removeHighlight(id: string): Promise<void> {
  return Service.RemoveHighlight(id);
}

export function addBookmark(bookId: string, sectionId: string, block: number, offset: number): Promise<Bookmark> {
  return Service.AddBookmark(bookId, { sectionId, block, offset, quote: "" });
}

export function removeBookmark(id: string): Promise<void> {
  return Service.RemoveBookmark(id);
}

/** Returns the matches in reading order. */
export function searchBook(bookId: string, query: string): Promise<SearchResult> {
  return Service.Search(bookId, query);
}

/** The words of a section on a printed page, with their places on it. */
export async function getPageText(sectionId: string, page: number): Promise<Word[]> {
  return (await Service.PageText(sectionId, page)) ?? [];
}

/** Go adds the quote from the stored text and saves a moment later. */
export function savePosition(bookId: string, sectionId: string, block: number, offset: number): Promise<void> {
  return inTurn(() => Service.SavePosition(bookId, { sectionId, block, offset, quote: "" }));
}

export function finishBook(bookId: string): Promise<void> {
  return Service.SetStatus(bookId, Status.Finished);
}

/** Returns true when the Finishing screen is due. Go remembers that it showed, so the next answer is false. */
export function takeFinishing(bookId: string): Promise<boolean> {
  return Service.TakeFinishing(bookId);
}

/** The image of a printed page. Width is in pixels of the screen. */
export function pageAddress(bookId: string, page: number, width: number): string {
  return `/books/${encodeURIComponent(bookId)}/pages/${page}?width=${width}`;
}

export function openLink(address: string): Promise<void> {
  return Service.OpenLink(address);
}
