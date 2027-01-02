import assert from "node:assert/strict";
import { test } from "node:test";
import { keyAction } from "./keys.ts";

const press = (key: string, more: Partial<KeyboardEvent> = {}) => ({ key, ...more }) as KeyboardEvent;

/** An element inside the ones with these names, such as a button in a panel. */
function inside(...names: string[]): Element {
  const closest = (selector: string) => (selector.split(", ").some((name) => names.includes(name)) ? {} : null);
  return { closest } as unknown as Element;
}

const page = inside();
const panel = "aside";
const popup = "[role='dialog']";

test("keys on the page", () => {
  assert.equal(keyAction(press("ArrowRight"), page), "next");
  assert.equal(keyAction(press(" "), page), "next");
  assert.equal(keyAction(press("ArrowLeft"), page), "previous");
  assert.equal(keyAction(press("ArrowDown"), page), "ruler-down");
  assert.equal(keyAction(press("ArrowUp"), page), "ruler-up");
  assert.equal(keyAction(press("Escape"), page), "close");
  assert.equal(keyAction(press("x"), page), undefined);
});

test("a shortcut and a used key do nothing on the page", () => {
  for (const more of [{ metaKey: true }, { ctrlKey: true }, { altKey: true }, { shiftKey: true }, { defaultPrevented: true }]) {
    assert.equal(keyAction(press("ArrowRight", more), page), undefined);
  }
});

test("space presses a focused button or link", () => {
  assert.equal(keyAction(press(" "), inside("button")), undefined);
  assert.equal(keyAction(press(" "), inside("a")), undefined);
  assert.equal(keyAction(press("ArrowRight"), inside("button")), "next");
});

test("the up and down keys scroll a panel and a pop-up", () => {
  for (const place of [panel, popup]) {
    assert.equal(keyAction(press("ArrowDown"), inside(place)), undefined);
    assert.equal(keyAction(press("ArrowUp"), inside(place)), undefined);
    assert.equal(keyAction(press("ArrowRight"), inside(place)), "next");
  }
});

test("a field keeps every key but Escape", () => {
  for (const key of ["ArrowRight", "ArrowLeft", "ArrowDown", "ArrowUp", " "]) {
    assert.equal(keyAction(press(key), inside("textarea", popup)), undefined);
    assert.equal(keyAction(press(key), inside("input", panel)), undefined);
  }
  assert.equal(keyAction(press("Escape"), inside("textarea", popup)), "close");
});
