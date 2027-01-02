/** What a key can do on the pages. */
export type KeyAction = "next" | "previous" | "ruler-down" | "ruler-up" | "close";

interface Key {
  action: KeyAction;
  /** The elements that use the key themselves when they have the focus. */
  usedBy?: string;
}

// These include radio buttons, which use the arrow keys.
const fields = "input, textarea";
// The up and down keys scroll these.
const scrolled = "aside, [role='dialog']";

const keys: Record<string, Key> = {
  ArrowRight: { action: "next", usedBy: fields },
  ArrowLeft: { action: "previous", usedBy: fields },
  " ": { action: "next", usedBy: `${fields}, button, a` },
  ArrowDown: { action: "ruler-down", usedBy: `${fields}, ${scrolled}` },
  ArrowUp: { action: "ruler-up", usedBy: `${fields}, ${scrolled}` },
  Escape: { action: "close" },
};

/** Shift and an arrow key change a selection, so they do not turn the page. */
export function keyAction(event: KeyboardEvent, target: Element): KeyAction | undefined {
  const isShortcut = event.metaKey || event.ctrlKey || event.altKey || event.shiftKey;
  const key = keys[event.key];
  if (!key || event.defaultPrevented || isShortcut || (key.usedBy && target.closest(key.usedBy))) {
    return undefined;
  }
  return key.action;
}
