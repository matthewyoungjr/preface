let last: Promise<unknown> = Promise.resolve();

/** Go can handle two calls in any order. An unfinished text must not arrive after the finished one, so each call waits for the last. */
export function inTurn<Result>(call: () => Promise<Result>): Promise<Result> {
  const result = last.then(call);
  last = result.catch(() => {});
  return result;
}
