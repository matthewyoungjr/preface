package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"

	"bookreader/internal/store"
)

//go:embed all:frontend/dist
var assets embed.FS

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
	return newApp(books).Run()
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

func newApp(books *store.Store) *application.App {
	app := application.New(application.Options{
		Name:        "Book Reader",
		Description: "A local-first book reader",
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		// On macOS, Run can end the process instead of returning.
		OnShutdown: func() {
			if err := books.Close(); err != nil {
				log.Printf("close database: %v", err)
			}
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Book Reader",
		Width:            1280,
		Height:           832,
		URL:              "/",
		BackgroundColour: application.NewRGB(0xFA, 0xFB, 0xFB),
		Mac: application.MacWindow{
			TitleBar:                application.MacTitleBarHiddenInset,
			InvisibleTitleBarHeight: 56,
		},
	})

	return app
}
