/** The menu bar has ⌘+ for larger text. On many keyboards "+" needs Shift, so ⌘= works too. */
export function isLargerWithoutShift(event: KeyboardEvent): boolean {
  return event.metaKey && !event.altKey && event.key === "=";
}
