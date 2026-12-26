# Quire, a book reader for macOS

Quire reads novels and programming books, from EPUB and PDF files, in one calm reading view. Your books, highlights and notes stay on your Mac. The app has no account and makes no network requests.

<!-- Screenshot: add docs/screenshot.png and show it here. -->

Not affiliated with the Quire task management app.

## What works today

- **EPUB and PDF in the same view.** Quire converts the text of a PDF, so it follows your size, typeface and theme. You can switch to the printed pages at any time.
- **Code.** Listings keep their exact spaces. Quire detects the language, colours the code, and has Copy, Enlarge, line numbers and wrapping.
- **Reading.** Three themes, two typefaces, one or two pages, footnotes in a pop-up, figures that enlarge, and a reading ruler.
- **Marks.** Highlights in three colours, notes and bookmarks. They stay on the same words when you change the text size.
- **Search in a book.** It ignores accents and case, and finds text inside words, such as "Uint" in `ReadUint16`.
- **Your place.** Each book opens at the sentence where you stopped.

## Limits

- There is no ready-made app to download. You build it from source.
- Formulas in an EPUB can lose their shape. PDFs with many formulas open as printed pages.
- A scanned PDF shows its pages only. It has no search, copy or highlights.
- Files with copy protection or a password do not open.
- Languages that read from right to left do not have the right page order yet.
- A new highlight needs a mouse or a trackpad.
- The library has no collections, no search over all books and no export yet.

## Build from source

You need macOS 13 or later, Go 1.26 or later, Node 22.18 or later, and the Xcode command line tools. Install the Wails CLI, and make sure that `~/go/bin` is on your `PATH`:

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0
```

| Command | Result |
|---|---|
| `wails3 package` | Build `bin/Quire.app` |
| `wails3 dev` | Run the app and rebuild it on each change |
| `./scripts/check.sh` | Run vet, all tests and the type check |
| `wails3 generate icons -input build/appicon.png -macfilename build/darwin/icons.icns -windowsfilename ""` | Make the app icon again |

The Wails version is in three places: here, `go.mod`, and `@wailsio/runtime` in `frontend/package.json`. Raise them together. When a dependency changes, update `THIRD_PARTY_NOTICES` too.

## How the code is organised

Importers convert every format into one internal book: sections with numbered blocks of clean HTML. The reader knows only that book, not the file that it came from.

| Folder | What it does |
|---|---|
| `main.go`, `*_darwin.go` | Start-up, and everything that only macOS has: window, menu, folders, browser |
| `internal/app` | The calls that the frontend can make |
| `internal/library` | What the app can do: import, open, search, highlight |
| `internal/importer` | File checks, and the converters in `epub` and `pdf` |
| `internal/highlight` | Code languages and colours |
| `internal/store` | SQLite queries and migrations |
| `internal/book` | The internal book and positions in it |
| `frontend/src` | The interface, in Svelte 5 and TypeScript |
| `docs` | Design and specifications |

Dependencies go one way: `app` → `library` → `importer`, `highlight`, `store` → `book`. The Go module is still called `bookreader`, the first name of the project.

## Licence

© 2026 Matthew Young. The code is under the [GNU General Public License, version 3](LICENSE). The licence does not cover the name Quire and its logo. If you publish a changed version, give it another name and another icon.

[THIRD_PARTY_NOTICES](THIRD_PARTY_NOTICES) lists the software and the fonts in the app, with their licences.
