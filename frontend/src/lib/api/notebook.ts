import { Dialogs } from "@wailsio/runtime";
import * as Service from "../../../bindings/github.com/matthewyoungjr/preface/internal/app/service";
import type { Notebook, NotebookBook } from "../../../bindings/github.com/matthewyoungjr/preface/internal/library";
import type { NotebookEntry } from "../../../bindings/github.com/matthewyoungjr/preface/internal/store";

export type { NotebookBook, NotebookEntry };

/** Returns all books with highlights, and the highlights that match the query. */
export function searchNotebook(query: string): Promise<Notebook> {
  return Service.Notebook(query);
}

/** Asks where to save the file. Returns false when the reader cancels. */
export async function exportBook(book: NotebookBook): Promise<boolean> {
  const path = await Dialogs.SaveFile({ Filename: book.fileName, CanCreateDirectories: true, ButtonText: "Export" });
  if (!path) {
    return false;
  }
  await Service.ExportBook(book.id, path);
  return true;
}

/** Asks for a folder. Returns the number of files, or 0 when the reader cancels. */
export async function exportAll(): Promise<number> {
  const folder = await Dialogs.OpenFile({
    CanChooseDirectories: true,
    CanChooseFiles: false,
    CanCreateDirectories: true,
    Message: "Choose a folder. Each book gets its own file.",
    ButtonText: "Export",
  });
  return folder ? Service.ExportAll(folder) : 0;
}
