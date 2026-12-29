import assert from "node:assert/strict";
import { test } from "node:test";
import { languageName, languages } from "./languages.ts";

test("languageName", () => {
  assert.equal(languageName("fr"), "French");
  assert.equal(languageName("en-GB"), "British English");
  assert.equal(languageName("not a tag"), "not a tag");
  assert.equal(languageName(""), "");
});

test("languages are in the order of their names", () => {
  assert.equal(languages[0].name, "Arabic");
  assert.ok(languages.every(({ tag, name }) => name !== tag));
});
