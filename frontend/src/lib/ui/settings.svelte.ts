import { getSettings, paintWindow, saveSettings, type Settings } from "../api/settings";

const smallestText = 15;
const largestText = 28;

// The database starts with the same values.
const defaults: Settings = {
  theme: "paper",
  textSize: 19,
  typeface: "serif",
  spacing: "normal",
  pages: 2,
  longLines: "scroll",
  lineNumbers: false,
  readingRuler: false,
  colorCode: true,
  openLastBook: false,
  hideControls: true,
  showMinutesLeft: true,
  libraryView: "covers",
  librarySort: "lastRead",
  libraryDescending: true,
  highlightColor: "blue",
};

/** The settings of the whole app. Change them only with changeSettings. */
export const settings = $state<Settings>({ ...defaults });

const darkMode = matchMedia("(prefers-color-scheme: dark)");
darkMode.addEventListener("change", apply);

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

/** The view of the library and the last highlight colour are not on the Settings screen, so they stay. */
export function resetSettings(): void {
  const { libraryView, librarySort, libraryDescending, highlightColor } = settings;
  changeSettings({ ...defaults, libraryView, librarySort, libraryDescending, highlightColor });
}

export function changeTextSize(step: number): void {
  changeSettings({ textSize: Math.min(Math.max(settings.textSize + step, smallestText), largestText) });
}

function shownTheme(): string {
  if (settings.theme !== "system") {
    return settings.theme;
  }
  return darkMode.matches ? "night" : "paper";
}

/** theme.css and book-text.css have rules for these attributes. */
function apply(): void {
  const root = document.documentElement;
  const theme = shownTheme();
  if (root.dataset.theme !== theme) {
    root.dataset.theme = theme;
    paintWindow(theme).catch((error) => console.error("paint window", error));
  }
  root.dataset.typeface = settings.typeface;
  root.dataset.spacing = settings.spacing;
  root.dataset.longLines = settings.longLines;
  root.dataset.lineNumbers = settings.lineNumbers ? "on" : "off";
  root.dataset.colorCode = settings.colorCode ? "on" : "off";
  root.style.setProperty("--text-size", `${settings.textSize}px`);
}
