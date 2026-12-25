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
	addBooks       = "add-books"
)

func init() {
	application.RegisterEvent[library.ImportProgress](importProgress)
	application.RegisterEvent[[]string](filesDropped)
	application.RegisterEvent[application.Void](addBooks)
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
	return newApp(books, lib).Run()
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

func newApp(books *store.Store, lib *library.Library) *application.App {
	service := app.NewService(lib,
		func(address string) error { return application.Get().Browser.OpenURL(address) },
		func(progress library.ImportProgress) { application.Get().Event.Emit(importProgress, progress) },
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
			if err := errors.Join(lib.SavePending(context.Background()), books.Close()); err != nil {
				log.Printf("close library: %v", err)
			}
		},
	})
	reader.Menu.SetApplicationMenu(newMenu(reader))
	openWindow(reader)
	return reader
}

func newMenu(reader *application.App) *application.Menu {
	menu := application.NewMenu()
	menu.AddRole(application.AppMenu)
	file := menu.AddSubmenu("File")
	file.Add("Add Books…").SetAccelerator("CmdOrCtrl+O").OnClick(func(*application.Context) {
		reader.Event.Emit(addBooks)
	})
	file.AddSeparator()
	file.AddRole(application.CloseWindow)
	menu.AddRole(application.EditMenu)
	menu.AddRole(application.WindowMenu)
	return menu
}

func openWindow(reader *application.App) {
	window := reader.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Book Reader",
		Width:            1280,
		Height:           832,
		URL:              "/",
		BackgroundColour: application.NewRGB(0xFA, 0xFB, 0xFB),
		EnableFileDrop:   true,
		Mac:              application.MacWindow{TitleBar: application.MacTitleBarHiddenInset},
	})
	window.OnWindowEvent(events.Common.WindowFilesDropped, func(event *application.WindowEvent) {
		reader.Event.Emit(filesDropped, event.Context().DroppedFiles())
	})
}
