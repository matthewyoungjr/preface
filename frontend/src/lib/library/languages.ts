const tags = [
  "ar", "ca", "cs", "da", "de", "el", "en", "es", "fi", "fr", "he", "hu", "it", "ja", "ko", "la",
  "nb", "nl", "pl", "pt", "ro", "ru", "sv", "tr", "uk", "zh",
];

const names = new Intl.DisplayNames("en", { type: "language" });

/** The languages to choose from, by name. */
export const languages = tags
  .map((tag) => ({ tag, name: languageName(tag) }))
  .sort((a, b) => a.name.localeCompare(b.name, "en"));

/** Returns the name of a language. The tag comes from a book, so it can be wrong. */
export function languageName(tag: string): string {
  try {
    return names.of(tag) ?? tag;
  } catch {
    return tag;
  }
}
