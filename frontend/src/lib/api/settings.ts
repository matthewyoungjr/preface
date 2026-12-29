import * as Service from "../../../bindings/github.com/matthewyoungjr/preface/internal/app/service";
import type { Settings } from "../../../bindings/github.com/matthewyoungjr/preface/internal/store";

export type { Settings };

export function getSettings(): Promise<Settings> {
  return Service.Settings();
}

export function saveSettings(settings: Settings): Promise<void> {
  return Service.SaveSettings(settings);
}

export function paintWindow(theme: string): Promise<void> {
  return Service.PaintWindow(theme);
}
