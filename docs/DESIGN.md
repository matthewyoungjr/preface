# Design

Pictures are in `docs/design/`, one per screen. They show a 1280 × 832 window, except the narrow window at 720 wide. Book text, dates and figures in the pictures are samples.

## Principles

- The text comes first. Controls are quiet, few, and leave when you read.
- One accent colour. It marks the main action, links and progress, nothing else.
- Literata for books and headings, the system font for controls.
- Side panels push the text aside and it reflows. Small pop-ups float over it. Only enlarged code and figures cover the page.
- Say what happened and what to do next, in plain words. No emoji, badges or celebration effects.

## Reader

| Picture | Screen | Phase |
|---|---|---|
| `reading` | Two pages, toolbar, footer with one segment per chapter | P0 |
| `narrow-window` | One page below 700 px of text width | P0 |
| `contents` | Chapter list in the left panel | P0 |
| `notes-panel` | Highlights, notes and bookmarks, second tab of the same panel | P1 |
| `night-text-settings` | Aa panel, Night theme | P1 |
| `mist-one-page` | Mist theme, sans typeface, one page | P1 |
| `code` | Code blocks with language, Copy and Enlarge | P1 |
| `code-night-settings` | Aa panel with the two extra rows for books with code | P1 |
| `code-enlarged` | Enlarged code, always with line numbers | P1 |
| `pdf-book` | A PDF in the reading view | P1 |
| `pdf-as-printed` | Same view, showing page images | P1 |
| `figure-enlarged` | Enlarged figure | P1 |
| `footnote` | Footnote pop-up beside its marker | P1 |
| `search-in-book` | Matches in the left panel, marked on the page | P1 |
| `highlight-look-up` | Three colours, note and copy. Look up arrives in P2 | P1 |
| `reading-ruler` | Three lines clear, the rest dimmed | P1 |
| `listen` | Player above the footer, current sentence marked | P3 |
| `recap` | Recap and questions in the right panel | P3 |
| `sync-position` | Offer to jump to a later position | Later |

- Toolbar, left to right: Library, Contents. On the right: Search, Listen, Recap, Bookmark, Aa.
- Only one panel or pop-up is open at a time. Escape closes it and returns focus to the button that opened it.
- The reading ruler covers one column and snaps to whole lines. It never cuts through a line. It follows the pointer, and the up and down arrow keys move it.
- Aa rows: theme, size, typeface, spacing, pages, reading ruler. Books with code add long lines and line numbers. Books with page images add layout. As printed hides the rows that cannot apply to an image.

## Library and the rest

| Picture | Screen | Phase |
|---|---|---|
| `first-run` | No books yet. Starter books arrive in P2 | P0 |
| `library` | Current book, then covers | P0 |
| `add-books` | Drop area and the result for each file. Sources arrive in P2 | P0 |
| `remove-book` | Confirmation. The notes option arrives in P1 | P0 |
| `library-list` | Sortable list with collections | P2 |
| `book-details` | Edit details, collections, rating | P2 |
| `finished` | Shown once, at the end of a book | P2 |
| `notebook` | All highlights, with export and review | P2 |
| `words` | Looked-up words and flashcards | P2 |
| `settings`, `shortcuts` | Settings by topic | P2 |
| `find-books` | Your library and free catalogues | P3 |
| `reading-log` | Time read, goal and streak | P3 |
| `clubs` | Discussions locked by progress | Later |

## Shortcuts

| Action | Keys |
|---|---|
| Next page, previous page | → or Space, ← |
| Contents and notes | ⌥⌘C |
| Search in this book, all books | ⌘F, ⇧⌘F |
| Bookmark this page | ⌘D |
| Text settings | ⌥⌘T |
| Larger, smaller text | ⌘+, ⌘− |
| Listen | ⌥⌘L |
| Back to library | ⌘L |
| Add books | ⌘O |

Put these in the macOS menu bar too, so they can be found and reassigned.

## Not designed, on purpose

Accounts, comics, audiobooks, children's profiles, bilingual pages, right-to-left page turning, handwriting and phone apps. Do not add them.
