import { Dialogs, Events } from "@wailsio/runtime";
import * as Service from "../../../bindings/github.com/matthewyoungjr/quire/internal/app/service";
import { ImportStatus, type ImportProgress, type ImportResult } from "../../../bindings/github.com/matthewyoungjr/quire/internal/library";
import { Status, type BookSummary, type Collection } from "../../../bindings/github.com/matthewyoungjr/quire/internal/store";

export { ImportStatus, Status };
export type { BookSummary, Collection, ImportProgress, ImportResult };

export async function listBooks(): Promise<BookSummary[]> {
  return (await Service.ListBooks()) ?? [];
}

export function removeBook(id: string, withHighlights: boolean): Promise<void> {
  return Service.RemoveBook(id, withHighlights);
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

export function coverAddress(id: string): string {
  return `/books/${encodeURIComponent(id)}/cover`;
}

export function onImportProgress(handle: (progress: ImportProgress) => void): () => void {
  return Events.On("import-progress", (event) => handle(event.data));
}

export function onFilesDropped(handle: (paths: string[]) => void): () => void {
  return Events.On("files-dropped", (event) => handle(event.data ?? []));
}
