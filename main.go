package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"bookreader/internal/app"
	"bookreader/internal/library"
	"bookreader/internal/store"
)

//go:embed all:frontend/dist
var frontend embed.FS

const (
	importProgress = "import-progress"
	filesDropped   = "files-dropped"
)

// The window shows its own colour before the page loads and while it changes size.
var backgrounds = map[string]application.RGBA{
	"paper": application.NewRGB(0xFA, 0xFB, 0xFB),
	"mist":  application.NewRGB(0xDD, 0xE4, 0xE3),
	"night": application.NewRGB(0x14, 0x18, 0x1A),
}

func init() {
	application.RegisterEvent[library.ImportProgress](importProgress)
	application.RegisterEvent[[]string](filesDropped)
	application.RegisterEvent[string](menuAction)
}

func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	dataDir, err := makeAppDir(os.UserConfigDir)
	if err != nil {
		return err
	}
	cacheDir, err := makeAppDir(os.UserCacheDir)
	if err != nil {
		return err
	}
	books, err := store.Open(ctx, filepath.Join(dataDir, "library.db"))
	if err != nil {
		return err
	}
	lib, err := library.New(books, dataDir, cacheDir)
	if err != nil {
		return err
	}
	settings, err := lib.Settings(ctx)
	if err != nil {
		return err
	}
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	go func() {
		if err := lib.UpgradeBooks(ctx); err != nil && ctx.Err() == nil {
			log.Printf("convert old books again: %v", err)
		}
	}()
	return newApp(books, lib, stop, backgrounds[settings.Theme]).Run()
}

// makeAppDir returns the app's own folder in Application Support or Caches.
func makeAppDir(parent func() (string, error)) (string, error) {
	parentDir, err := parent()
	if err != nil {
		return "", fmt.Errorf("find parent folder: %w", err)
	}
	dir := filepath.Join(parentDir, "Book Reader")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create app folder: %w", err)
	}
	return dir, nil
}

func newApp(books *store.Store, lib *library.Library, stop func(), background application.RGBA) *application.App {
	var window *application.WebviewWindow
	var showBookMenu func(app.BookMenu)
	service := app.NewService(lib,
		func(address string) error { return application.Get().Browser.OpenURL(address) },
		func(progress library.ImportProgress) { application.Get().Event.Emit(importProgress, progress) },
		func(theme string) { window.SetBackgroundColour(backgrounds[theme]) },
		func(state app.BookMenu) { showBookMenu(state) },
	)
	reader := application.New(application.Options{
		Name:        "Book Reader",
		Description: "A local-first book reader",
		Services:    []application.Service{application.NewService(service)},
		Assets: application.AssetOptions{
			Handler: app.Assets(lib, application.AssetFileServerFS(frontend)),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		// On macOS, Run can end the process instead of returning.
		OnShutdown: func() {
			stop()
			if err := errors.Join(lib.SavePending(context.Background()), books.Close()); err != nil {
				log.Printf("close library: %v", err)
			}
		},
	})
	menu, show := newMenu(reader)
	showBookMenu = show
	reader.Menu.SetApplicationMenu(menu)
	window = openWindow(reader, background)
	return reader
}

func openWindow(reader *application.App, background application.RGBA) *application.WebviewWindow {
	window := reader.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Book Reader",
		Width:            1280,
		Height:           832,
		URL:              "/",
		BackgroundColour: background,
		EnableFileDrop:   true,
		Mac: application.MacWindow{
			TitleBar: application.MacTitleBarHiddenInset,
			// Links and the marks of footnotes must work from the keyboard.
			WebviewPreferences: application.MacWebviewPreferences{TabFocusesLinks: application.Enabled},
		},
	})
	window.OnWindowEvent(events.Common.WindowFilesDropped, func(event *application.WindowEvent) {
		reader.Event.Emit(filesDropped, event.Context().DroppedFiles())
	})
	return window
}
