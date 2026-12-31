const steps: Record<string, number> = { ArrowLeft: -1, ArrowRight: 1, ArrowUp: -2, ArrowDown: 2 };

/** Returns the next place in a list with two columns, or nothing when the key has nowhere to go. */
export function stepFrom(index: number, key: string, count: number): number | undefined {
  const next = index + steps[key];
  return index >= 0 && next >= 0 && next < count ? next : undefined;
}
