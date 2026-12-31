import assert from "node:assert/strict";
import { after, test } from "node:test";
import { createServer } from "vite";
import type { Reading } from "./reading.svelte.ts";

// Only the Svelte compiler understands the state in Reading. Go does not run here, so its calls do nothing.
const goCalls = `
  export const getBlocks = async () => [{ number: 0, start: 0 }];
  export const savePosition = async () => {};
  export const finishBook = async () => {};
`;
const server = await createServer({
  appType: "custom",
  logLevel: "error",
  server: { middlewareMode: true, ws: false },
  optimizeDeps: { noDiscovery: true },
  plugins: [
    {
      name: "no-go",
      enforce: "pre",
      resolveId: (id) => (id === "../api/reader" ? "\0go" : undefined),
      load: (id) => (id === "\0go" ? goCalls : undefined),
    },
  ],
});
after(() => server.close());
const module = await server.ssrLoadModule("/src/lib/reader/reading.svelte.ts");

const start = { block: 0, offset: 0 };

/** Each page has 100 characters. The screen shows two pages. */
function layOut(reading: Reading, count: number) {
  reading.arrange({
    count,
    visible: 2,
    show() {},
    placeAt: (page) => ({ block: 0, offset: page * 100 }),
    pageOf: (place) => Math.floor(place.offset / 100),
  } as Parameters<Reading["arrange"]>[0]);
}

/** Opens a book on its first chapter. The second and last chapter has the given number of pages. */
async function openBook(lastPages: number): Promise<Reading> {
  const reading: Reading = new module.Reading({
    id: "book",
    charCount: 200 + lastPages * 100,
    sections: [
      { id: "first", start: 0 },
      { id: "last", start: 200 },
    ],
    position: { sectionId: "first", ...start },
  });
  await reading.open();
  layOut(reading, 2);
  return reading;
}

async function jump(reading: Reading, offset: number, pages: number) {
  await reading.goTo(1, { block: 0, offset });
  layOut(reading, pages);
}

test("the book is over after a turn to its last page", async () => {
  const reading = await openBook(2);
  assert.equal(reading.isOver, false);
  await reading.next();
  layOut(reading, 2);
  assert.equal(reading.isOver, true);
});

test("the book is over after a jump to the last chapter and all its pages", async () => {
  const reading = await openBook(5);
  await jump(reading, 0, 5);
  assert.equal(reading.isOver, false);
  await reading.next();
  assert.equal(reading.isOver, false);
  await reading.next();
  assert.equal(reading.isOver, true);
});

test("the book is over after a jump to a last chapter that fits on the screen", async () => {
  const reading = await openBook(2);
  await jump(reading, 0, 2);
  assert.equal(reading.isOver, true);
});

test("the book is not over after a jump into the last pages", async () => {
  const long = await openBook(5);
  await jump(long, 450, 5);
  assert.equal(long.isOver, false);

  const short = await openBook(2);
  await jump(short, 50, 2);
  assert.equal(short.isOver, false);
});

test("new colours keep the place and the pages", async () => {
  const reading = await openBook(5);
  await jump(reading, 200, 5);
  const { blocks, place, page } = reading;
  await reading.reload();
  assert.notEqual(reading.blocks, blocks);
  assert.deepEqual([reading.place, reading.page], [place, page]);
  assert.ok(reading.pages);
});
