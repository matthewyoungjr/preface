import * as Service from "../../../bindings/github.com/matthewyoungjr/quire/internal/app/service";
import type { Notebook, NotebookBook } from "../../../bindings/github.com/matthewyoungjr/quire/internal/library";
import type { NotebookEntry } from "../../../bindings/github.com/matthewyoungjr/quire/internal/store";

export type { NotebookBook, NotebookEntry };

/** Returns all books with highlights, and the highlights that match the query. */
export function searchNotebook(query: string): Promise<Notebook> {
  return Service.Notebook(query);
}
