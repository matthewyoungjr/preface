import assert from "node:assert/strict";
import { test } from "node:test";
import { setTimeout as wait } from "node:timers/promises";
import { inTurn } from "./turns.ts";

test("calls run one after the other, also after a failed one", async () => {
  const done: string[] = [];
  const slow = inTurn(() => wait(5).then(() => done.push("slow")));
  const failed = inTurn(() => Promise.reject(new Error("no")));
  const quick = inTurn(async () => done.push("quick"));
  await assert.rejects(failed);
  await Promise.all([slow, quick]);
  assert.deepEqual(done, ["slow", "quick"]);
});
