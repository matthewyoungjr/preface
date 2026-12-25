// Positions count code points. JavaScript strings count UTF-16 units, where an emoji has two.

export function countCodePoints(text: string): number {
  let count = 0;
  for (const _ of text) {
    count++;
  }
  return count;
}

/** Changes an index in a string to a number of code points. The middle of a pair counts as its start. */
export function toCodePoints(text: string, index: number): number {
  let count = 0;
  let end = 0;
  for (const character of text) {
    end += character.length;
    if (end > index) {
      break;
    }
    count++;
  }
  return count;
}

export function toIndex(text: string, codePoints: number): number {
  let index = 0;
  for (const character of text) {
    if (codePoints-- <= 0) {
      break;
    }
    index += character.length;
  }
  return index;
}
