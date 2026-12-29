import { Events } from "@wailsio/runtime";
import type { BookMenu } from "../../../bindings/github.com/matthewyoungjr/preface/internal/app";
import * as Service from "../../../bindings/github.com/matthewyoungjr/preface/internal/app/service";

/** The menu in Go has the names of the actions. */
export function onMenuAction(handle: (action: string) => void): () => void {
  return Events.On("menu-action", (event) => handle(event.data));
}

/** Turns the items of the Book menu on and off. */
export function showBookMenu(state: BookMenu): void {
  Service.ShowBookMenu(state).catch((error) => console.error("show book menu", error));
}
