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
	dataDir, err := makeDataDir()
	if err != nil {
		return err
	}
	books, err := store.Open(ctx, filepath.Join(dataDir, "library.db"))
	if err != nil {
		return err
	}
	lib, err := library.New(books, dataDir)
	if err != nil {
		return err
	}
	return newApp(books, lib).Run()
}

// makeDataDir returns the app's folder in Application Support.
func makeDataDir() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find Application Support: %w", err)
	}
	dataDir := filepath.Join(configDir, "Book Reader")
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return "", fmt.Errorf("create data folder: %w", err)
	}
	return dataDir, nil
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
