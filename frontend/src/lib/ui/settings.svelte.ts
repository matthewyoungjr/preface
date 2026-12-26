import { getSettings, saveSettings, type Settings } from "../api/settings";

export const smallestText = 15;
export const largestText = 28;

/** The settings of every book. Change them only with changeSettings. */
export const settings = $state<Settings>({
  theme: "paper",
  textSize: 19,
  typeface: "serif",
  spacing: "normal",
  pages: 2,
  longLines: "scroll",
  lineNumbers: false,
});

// One save at a time, so the last change also arrives last.
let saving = Promise.resolve();

export async function loadSettings(): Promise<void> {
  Object.assign(settings, await getSettings());
  apply();
}

export function changeSettings(change: Partial<Settings>): void {
  Object.assign(settings, change);
  apply();
  const next = { ...settings };
  saving = saving.then(() => saveSettings(next)).catch((error) => console.error("save settings", error));
}

/** theme.css and book-text.css have rules for these attributes. */
function apply(): void {
  const root = document.documentElement;
  root.dataset.theme = settings.theme;
  root.dataset.typeface = settings.typeface;
  root.dataset.spacing = settings.spacing;
  root.dataset.longLines = settings.longLines;
  root.dataset.lineNumbers = settings.lineNumbers ? "on" : "off";
  root.style.setProperty("--text-size", `${settings.textSize}px`);
}
