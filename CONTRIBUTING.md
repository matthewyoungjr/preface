# Contributing

Bug reports and ideas are welcome. Please open an issue.

Code contributions are not accepted for now, so please do not open a pull request. The rules below explain how the code is written, for everyone who reads it or builds their own version.

## Reporting a bug

- Say what you did, what you expected and what happened.
- Add your macOS version, and the commit that you built.
- If a book causes the problem, name it. Do not attach a book that you may not share.

## Rules that shape the code

- **One reading view.** Importers convert every format into the same internal book. If a change needs `if format == "pdf"` in the frontend, the importer is the right place for it.
- **Positions, not page numbers.** Pages change with the text size and the window. A position is a section, a block number and a character offset, with a short quote of the text there. Offsets count Unicode code points in Go and in TypeScript. JavaScript string indexes are UTF-16, so convert them.
- **Every book is untrusted.** No script, form, iframe, event handler or remote resource may survive an import. Archive paths must stay in the book folder, and size limits apply while reading.
- **No network.** The Content Security Policy blocks inline scripts and all network access from the reader. A web link opens in the default browser, and only when it is `http` or `https`.
- **Copy protection stays.** The app reports protected files as unreadable.

## Go

- Write plain, readable Go. Add no abstraction until a second real use exists.
- Return errors with context, such as `fmt.Errorf("open epub: %w", err)`. Never swallow one, and never panic on bad input.
- Return early instead of nesting. Use a `switch` without a tag rather than a long `else if` chain.
- Pass `context.Context` first to anything that does I/O or can run long.
- Define an interface where it is used, and only when needed.
- Use table tests for parsing and conversion, with broken files as well as good ones.
- Keep code that only macOS has in files that end in `_darwin.go`.

## Svelte and TypeScript

- Components stay small and take plain props. Shared state lives in `.svelte.ts` files.
- Theme colours are CSS custom properties on the root element. Components never contain a colour value.
- Use `{@html}` only for book blocks that Go has cleaned.
- Page layout, positions and the reading ruler are plain TypeScript modules with tests, apart from the components.
- Draw highlights and search matches with the CSS Custom Highlight API. New elements around book text would break positions.

## Functions, names and comments

- Write code that a developer understands on the first read, with the usual idioms of the language.
- Keep functions short, with few branches and little nesting.
- Comment only when the code cannot explain itself. Say why, not what.
- Write comments in Simplified Technical English: short sentences, active voice, present tense, common words.
- Update or delete a comment when its code changes.

## Checks and commits

- Run `./scripts/check.sh` before every commit. It runs vet, all tests and the type check.
- Make one commit for each topic, with a short message in the form `type(scope): description`.
- Choose a new dependency with care. Its licence must fit GPL-3.0, and `THIRD_PARTY_NOTICES` must list it.
