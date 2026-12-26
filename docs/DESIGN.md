# Design

Pictures are in `docs/design/`, one per screen. They show a 1280 × 832 window, except the narrow window at 720 wide. Colours and sizes are in [Colours and type](#colours-and-type). Book text, dates and figures in the pictures are samples.

## Principles

- The text comes first. Controls are quiet, few, and leave when you read.
- One accent colour. It marks the main action, links and progress, nothing else.
- Literata for books and headings, the system font for controls.
- Side panels push the text aside and it reflows. Small pop-ups float over it. Only enlarged code and figures cover the page.
- Say what happened and what to do next, in plain words. No emoji, badges or celebration effects.

## Colours and type

`frontend/src/lib/ui/theme.css` holds these values. The table names the colours in plain words, and code colours start with `--code-` there.

| Token | Paper | Mist | Night |
|---|---|---|---|
| background | `#FAFBFB` | `#DDE4E3` | `#14181A` |
| panel | `#FFFFFF` | `#E9EEED` | `#1F2629` |
| ink | `#1C2326` | `#1E2726` | `#CBD3D5` |
| secondary text | `#5B666B` | `#465250` | `#94A0A4` |
| line | `#DAE0E2` | `#BFCAC8` | `#30393D` |
| highlight | `#CFE6F2` | `#B2D2DD` | `#23465A` |
| accent | `#1F5F8B` | `#1B5175` | `#8FC1E0` |
| danger (warnings, Remove) | `#A33327` | `#8F2A1F` | `#F0978A` |
| code background | `#EEF2F3` | `#D0D9D8` | `#1E2528` |
| code keyword | `#7A3E9D` | `#68308A` | `#C9A2E8` |
| code string | `#2A6049` | `#1F5340` | `#9CCFAE` |
| code number | `#9A4510` | `#84390A` | `#E8B183` |
| code function | `#1F5F8B` | `#1B5175` | `#8FC1E0` |

- Reading text: Literata 19 px, line height 1.62, adjustable from 15 to 28 px.
- Text area: at most 1040 px wide, two columns with an 88 px gap. One column when the area is under 700 px.
- Interface text: the system font at 13 to 14 px. Toolbar: 56 px high.
- Pages come from CSS columns, moved sideways to turn the page. Respect Reduce Motion.
- The toolbar fades when a page is turned, and returns on pointer or keyboard focus.
- Every control works from the keyboard and has a label.

## Phases

The app is built in phases. P2 is the current one. A screen shows only the controls that work today.

| Phase | Result | Specification |
|---|---|---|
| P0 | Import an EPUB, read it, keep the place | [P0.md](P0.md) |
| P1 | The full reader, for EPUB and PDF, including code | [P1.md](P1.md) |
| P2 | The full library, notebook and words | [P2.md](P2.md) |
| P3 | Finding books, listening, recaps, reading log | [P3.md](P3.md) |
| Later | Sync and clubs. Both need a server and accounts | None yet |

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
- Themes: Paper, Mist, Night, or "Match system", which is Paper in light mode and Night in dark mode. The theme applies to the whole app.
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
| `settings`, `shortcuts` | Settings by topic. It shows only the settings and the keys that work today | P2 |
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
| Settings | ⌘, |

Put these in the macOS menu bar too, so they can be found and reassigned.

## Not designed, on purpose

Accounts, comics, audiobooks, children's profiles, bilingual pages, right-to-left page turning, handwriting and phone apps. Do not add them.
