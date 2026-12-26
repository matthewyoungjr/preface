# Quire

A quiet place to read. Quire is a local-first book reader for macOS. See `docs/` for the design.

## Set up

Needs Go 1.26 or later, Node, and the Xcode command line tools. Install the pinned Wails CLI, and make sure `~/go/bin` is on your `PATH`:

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0
```

Raise the Wails version in three places together: here, `go.mod`, and `@wailsio/runtime` in `frontend/package.json`.

## Commands

| Command | Result |
|---|---|
| `wails3 dev` | Run the app and rebuild on change |
| `wails3 package` | Build `bin/Quire.app` |
| `wails3 generate icons -input build/appicon.png -macfilename build/darwin/icons.icns -windowsfilename ""` | Make the app icon again |
| `./scripts/check.sh` | Vet, tests and type check |
