<p align="center"><img src="build/appicon.png" width="128" alt="The Preface icon"></p>

<h1 align="center">Preface</h1>

<p align="center">A book reader for Mac</p>

Preface opens novels and programming books, EPUB and PDF, in one calm reading view that you can set to your own taste.

<!-- SCREENSHOT: the reader with an open book. Save it as screenshots/reader.png, then replace this line with: ![A book open in Preface](screenshots/reader.png) -->

## Download

**[Download the latest version](https://github.com/matthewyoungjr/preface/releases/latest)**

macOS 14.2 or later, Apple Silicon and Intel. Windows and Linux are coming soon.

## Install

1. Open the `.dmg` file.
2. Drag Preface to Applications.
3. Open Preface from Applications.

The first time, macOS shows a warning that Apple could not check Preface for malware. Apple checks an app only when its developer has a paid Apple developer account, and Preface does not have this check yet. To open it:

1. Click **Done** in the warning. Do not move Preface to the Trash.
2. Open **System Settings** and choose **Privacy & Security**.
3. Scroll down to **Security**. Next to the message about Preface, click **Open Anyway**.
4. Click **Open Anyway** again, and enter your password if macOS asks for it.

You do this once for each version that you download. The button stays for about an hour after you try to open Preface.

## Features

- **EPUB and PDF look the same.** The text of a PDF follows your size, typeface and theme. You can switch to the printed pages at any time.
- **Your place is safe.** Each book opens at the sentence where you stopped.
- **Highlights, notes and bookmarks.** Three colours. They stay on the same words when you change the text size.
- **One Notebook.** Your highlights and notes from all books, with search. A click opens the book at that place. They stay when you remove a book, unless you delete them too.
- **Export to Markdown.** One file for each book, with chapters and notes in reading order. Code stays code.
- **Search in a book.** It ignores accents and capital letters, and finds parts of words.
- **Made for code too.** Colours for 20 languages, from Go and Python to Zig and SQL. Line numbers, wrapping, and buttons to copy or enlarge a listing. If a language is wrong, click its name and choose another.
- **Pin a listing.** Keep the code beside the page while you read about it.
- **A library in order.** Covers or a list that you can sort. Collections, and one place for what you are reading, have not started or have finished.
- **Your own details.** Change the title, author, series, language or cover of a book, and give it one to five stars. The original file stays as it is.
- **You finished it.** At the end of a book, give it a rating and write one line to remember it by.
- **Small comforts.** Footnotes in a pop-up, figures that enlarge, a reading ruler and the minutes left in a chapter.
- **Three themes.** Paper, Mist and Night, or match your Mac. One or two pages, two typefaces.

<!-- SCREENSHOT: the library. Save it as screenshots/library.png, then replace this line with: ![The library](screenshots/library.png) -->

<!-- SCREENSHOT: a page with code in the Night theme. Save it as screenshots/code.png, then replace this line with: ![Code in the Night theme](screenshots/code.png) -->

<!-- SCREENSHOT: highlights with the notes panel open. Save it as screenshots/notes.png, then replace this line with: ![Highlights and notes](screenshots/notes.png) -->

<!-- SCREENSHOT: Settings, Appearance. Save it as screenshots/settings.png, then replace this line with: ![Settings](screenshots/settings.png) -->

## Privacy

Your books, highlights and notes stay on your Mac. Preface has no account and makes no network requests. A web link in a book opens in your browser, and only when you click it. Preface copies each book that you add, and never changes your original file.

## Known limits

- Books with copy protection or a password do not open.
- A scanned PDF shows its pages only, without search, copy or highlights.
- Formulas in an EPUB can lose their shape. PDFs with many formulas open as printed pages.
- Books that read from right to left turn their pages in the wrong direction.
- A new highlight needs a mouse or a trackpad.
- The library has no search over all books.
- Preface does not update itself. Download a new version here.

## Project structure

```
preface/
├── internal/
│   ├── app/               The calls that the screens can make
│   ├── library/           What the app can do: import, open, search, highlight
│   ├── importer/          Checks a file and picks its converter
│   │   ├── epub/          Converts EPUB files
│   │   └── pdf/           Converts PDF files and draws their pages
│   ├── highlight/         Detects the language of code and colours it
│   ├── store/             Saves everything in a database
│   │   └── migrations/    The changes to the database, step by step
│   └── book/              The internal form of a book, and places in it
├── frontend/
│   ├── bindings/          The generated link between the screens and the app
│   └── src/
│       ├── assets/fonts/  The fonts and their licences
│       └── lib/
│           ├── api/       Calls from the screens to the app
│           ├── library/   The library and Add books
│           ├── notebook/  Highlights and notes from all books
│           ├── reader/    The reading view and its panels
│           ├── settings/  The Settings screen
│           └── ui/        Themes and shared controls
├── build/                 The app icon
│   └── darwin/            Files for the macOS app
├── scripts/               Checks and packaging
├── testdata/books/        Small books for the tests
└── .github/workflows/     Automatic checks and releases
```

## Licence

© 2026 Matthew Young. The code is under the [GNU General Public License, version 3](LICENSE). The licence does not cover the name Preface and its logo. If you publish a changed version, give it another name and another icon.

[THIRD_PARTY_NOTICES](THIRD_PARTY_NOTICES) lists the software and the fonts in the app, with their licences.
