import { Dialogs, Events } from "@wailsio/runtime";
import * as Service from "../../../bindings/github.com/matthewyoungjr/preface/internal/app/service";
import { ImportStatus, type ImportProgress, type ImportResult, type Repair } from "../../../bindings/github.com/matthewyoungjr/preface/internal/library";
import { Status, type BookInfo, type BookSummary, type Collection, type Details, type LostHighlight } from "../../../bindings/github.com/matthewyoungjr/preface/internal/store";
import { inTurn } from "./turns";

export { ImportStatus, Status };
export type { BookInfo, BookSummary, Collection, Details, ImportProgress, ImportResult, LostHighlight, Repair };

export async function listBooks(): Promise<BookSummary[]> {
  return (await Service.ListBooks()) ?? [];
}

export function removeBook(id: string, withHighlights: boolean): Promise<void> {
  return Service.RemoveBook(id, withHighlights);
}

export function getBookInfo(bookId: string): Promise<BookInfo> {
  return Service.BookInfo(bookId);
}

export function saveDetails(bookId: string, details: Details): Promise<void> {
  return inTurn(() => Service.SaveDetails(bookId, details));
}

/** Go saves these details only if the app quits before saveDetails. */
export function keepDetails(bookId: string, details: Details): void {
  inTurn(() => Service.KeepDetails(bookId, details)).catch((error) => console.error("keep details", error));
}

/** Go copies the image, so the file can move away later. */
export function setCover(bookId: string, path: string): Promise<void> {
  return Service.SetCover(bookId, path);
}

/** Brings back the cover of the book itself. */
export function removeCover(bookId: string): Promise<void> {
  return Service.RemoveCover(bookId);
}

/** Returns nothing when the reader cancels. */
export function chooseImage(): Promise<string> {
  return Dialogs.OpenFile({
    CanChooseFiles: true,
    ButtonText: "Use as cover",
    Filters: [{ DisplayName: "Images", Pattern: "*.png;*.jpg;*.jpeg" }],
  });
}

/** Changes only what the library shows. The place, the highlights and the notes stay. */
export function setStatus(bookId: string, status: Status): Promise<void> {
  return Service.SetStatus(bookId, status);
}

export async function listCollections(): Promise<Collection[]> {
  return (await Service.ListCollections()) ?? [];
}

export function addCollection(name: string): Promise<void> {
  return Service.AddCollection(name);
}

export function renameCollection(id: string, name: string): Promise<void> {
  return Service.RenameCollection(id, name);
}

export function removeCollection(id: string): Promise<void> {
  return Service.RemoveCollection(id);
}

export function putInCollection(collectionId: string, bookId: string, isIn: boolean): Promise<void> {
  return Service.PutInCollection(collectionId, bookId, isIn);
}

/** The size of the library in bytes. */
export function getSpaceUsed(): Promise<number> {
  return Service.SpaceUsed();
}

export function showLibraryFolder(): Promise<void> {
  return Service.ShowLibraryFolder();
}

/** Starts the import of one file. Cancel the promise to stop it. */
export function importBook(path: string) {
  return Service.ImportBooks([path]);
}

export async function chooseFiles(): Promise<string[]> {
  const paths = await Dialogs.OpenFile({
    AllowsMultipleSelection: true,
    CanChooseFiles: true,
    ButtonText: "Add",
    Filters: [{ DisplayName: "Books", Pattern: "*.epub;*.pdf" }],
  });
  return paths ?? [];
}

/** The name of the cover makes a new address when the cover changes, so the window does not show the old one. */
export function coverAddress({ id, cover }: BookSummary): string {
  return `/books/${encodeURIComponent(id)}/cover?name=${encodeURIComponent(cover)}`;
}

export function onImportProgress(handle: (progress: ImportProgress) => void): () => void {
  return Events.On("import-progress", (event) => handle(event.data));
}

/** How far Go is with the PDFs that an older version of the app converted. */
export function getRepair(): Promise<Repair> {
  return Service.Repair();
}

export function onRepairProgress(handle: (repair: Repair) => void): () => void {
  return Events.On("repair-progress", (event) => handle(event.data));
}

/** The highlights that the repair did not find, until forgetLost. */
export async function getLostHighlights(): Promise<LostHighlight[]> {
  return (await Service.LostHighlights()) ?? [];
}

/** Empties only the list. The highlights stay. */
export function forgetLost(): Promise<void> {
  return Service.ForgetLost();
}

export function onFilesDropped(handle: (paths: string[]) => void): () => void {
  return Events.On("files-dropped", (event) => handle(event.data ?? []));
}
