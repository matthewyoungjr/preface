import { Dialogs, Events } from "@wailsio/runtime";
import * as Service from "../../../bindings/github.com/matthewyoungjr/quire/internal/app/service";
import { ImportStatus, type ImportProgress, type ImportResult } from "../../../bindings/github.com/matthewyoungjr/quire/internal/library";
import type { BookSummary } from "../../../bindings/github.com/matthewyoungjr/quire/internal/store";

export { ImportStatus };
export type { BookSummary, ImportProgress, ImportResult };

export async function listBooks(): Promise<BookSummary[]> {
  return (await Service.ListBooks()) ?? [];
}

export function removeBook(id: string, withHighlights: boolean): Promise<void> {
  return Service.RemoveBook(id, withHighlights);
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
