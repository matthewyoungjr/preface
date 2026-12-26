/** The keys that work today. The menu in Go sets most of them. */
export const shortcuts: Record<string, string> = {
  "Next page": "→ or Space",
  "Previous page": "←",
  "Move the reading ruler": "↑ and ↓",
  "Contents and notes": "⌥⌘C",
  "Search in this book": "⌘F",
  "Bookmark this page": "⌘D",
  "Text settings": "⌥⌘T",
  "Larger or smaller text": "⌘+ and ⌘−",
  "Back to library": "⌘L",
  "Add books": "⌘O",
  Settings: "⌘,",
};

export const showFolderLabel = "Show in Finder";

/** The menu bar has ⌘+ for larger text. On many keyboards "+" needs Shift, so ⌘= works too. */
export function isLargerWithoutShift(event: KeyboardEvent): boolean {
  return event.metaKey && !event.altKey && event.key === "=";
}
