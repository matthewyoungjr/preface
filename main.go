package main

import (
	"context"
	"embed"
	"errors"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/matthewyoungjr/preface/internal/app"
	"github.com/matthewyoungjr/preface/internal/library"
	"github.com/matthewyoungjr/preface/internal/store"
)

//go:embed all:frontend/dist
var frontend embed.FS

const (
	appName        = "Preface"
	appDescription = "Preface, a book reader for Mac"
	libraryFile    = "library.db"
)

// These events go to the frontend.
const (
	importProgress = "import-progress"
	repairProgress = "repair-progress"
	filesDropped   = "files-dropped"
	// menuAction carries the name of the menu item.
	menuAction = "menu-action"
)

// These colours are the backgrounds of the themes.
var backgrounds = map[string]application.RGBA{
	"paper": application.NewRGB(0xFA, 0xFB, 0xFB),
	"mist":  application.NewRGB(0xDD, 0xE4, 0xE3),
	"night": application.NewRGB(0x14, 0x18, 0x1A),
}

// backgroundOf returns the colour of the window before the page loads and while it changes size.
func backgroundOf(theme string, isDark bool) application.RGBA {
	switch {
	case theme != "system":
		return backgrounds[theme]
	case isDark:
		return backgrounds["night"]
	}
	return backgrounds["paper"]
}

func init() {
	application.RegisterEvent[library.ImportProgress](importProgress)
	application.RegisterEvent[library.Repair](repairProgress)
	application.RegisterEvent[[]string](filesDropped)
	application.RegisterEvent[string](menuAction)
}

func main() {
	if err := run(context.Background()); err != nil {
		slog.Error("run app", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	dataDir, err := findDataDir()
	if errors.Is(err, errStopped) {
		return nil
	}
	if err != nil {
		return errors.Join(err, showProblem(err))
	}
	cacheDir, err := makeCacheDir()
	if err != nil {
		return err
	}
	books, err := store.Open(ctx, filepath.Join(dataDir, libraryFile))
	if err != nil {
		return errors.Join(err, showProblem(err))
	}
	lib, err := library.New(ctx, books, dataDir, cacheDir)
	if err != nil {
		return errors.Join(err, books.Close())
	}
	settings, err := lib.Settings(ctx)
	if err != nil {
		return errors.Join(err, books.Close())
	}
	return newApp(ctx, books, lib, settings.Theme).Run()
}

// improveBooks converts old PDFs again and then colours old listings again, in the background, until ctx ends.
func improveBooks(ctx context.Context, lib *library.Library) {
	report := func(now library.Repair) { application.Get().Event.Emit(repairProgress, now) }
	if err := lib.RepairPDFs(ctx, freeSpace, report); err != nil && ctx.Err() == nil {
		slog.Error("convert old books again", "error", err)
	}
	if err := lib.RecolorBooks(ctx); err != nil && ctx.Err() == nil {
		slog.Error("colour old listings again", "error", err)
	}
}

// showProblem tells why the library can't open. Without it, the app would only close.
func showProblem(problem error) error {
	reader := application.New(application.Options{Name: appName, Description: appDescription})
	reader.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		dialog := reader.Dialog.Error().SetTitle(appName + " can’t open your library").SetMessage(problem.Error())
		dialog.AddButton("Quit").OnClick(reader.Quit)
		dialog.Show()
	})
	return reader.Run()
}

func newApp(ctx context.Context, books *store.Store, lib *library.Library, theme string) *application.App {
	ctx, stopImproving := context.WithCancel(ctx)
	var window *application.WebviewWindow
	var showBookMenu func(app.BookMenu)
	service := app.NewService(lib, app.Desktop{
		OpenURL:      openInBrowser,
		OpenFolder:   openInFinder,
		ReportImport: func(progress library.ImportProgress) { application.Get().Event.Emit(importProgress, progress) },
		PaintWindow:  func(theme string) { window.SetBackgroundColour(backgrounds[theme]) },
		ShowBookMenu: func(state app.BookMenu) { showBookMenu(state) },
	})
	options := application.Options{
		Name:        appName,
		Description: appDescription,
		Services:    []application.Service{application.NewService(service)},
		Assets: application.AssetOptions{
			Handler: app.Assets(lib, application.AssetFileServerFS(frontend)),
		},
		// Run can end the process instead of returning.
		OnShutdown: func() {
			stopImproving()
			closeLibrary(books, lib)
		},
	}
	styleApp(&options)
	reader := application.New(options)
	menu, show := newMenu()
	showBookMenu = show
	reader.Menu.SetApplicationMenu(menu)
	window = openWindow(reader, backgroundOf(theme, false))
	// Before the start, the app does not know if macOS is in dark mode.
	reader.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		window.SetBackgroundColour(backgroundOf(theme, reader.Env.IsDarkMode()))
		go improveBooks(ctx, lib)
	})
	return reader
}

// closeLibrary saves what still waits before it closes the store.
func closeLibrary(books *store.Store, lib *library.Library) {
	ctx := context.Background()
	if err := errors.Join(lib.SaveDraft(ctx), lib.SavePending(ctx), books.Close()); err != nil {
		slog.Error("close library", "error", err)
	}
}

func openWindow(reader *application.App, background application.RGBA) *application.WebviewWindow {
	options := application.WebviewWindowOptions{
		Title:            appName,
		Width:            1280,
		Height:           832,
		URL:              "/",
		BackgroundColour: background,
		EnableFileDrop:   true,
	}
	styleWindow(&options)
	window := reader.Window.NewWithOptions(options)
	window.OnWindowEvent(events.Common.WindowFilesDropped, func(event *application.WindowEvent) {
		reader.Event.Emit(filesDropped, event.Context().DroppedFiles())
	})
	return window
}
