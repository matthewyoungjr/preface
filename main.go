package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := application.New(application.Options{
		Name:        "Book Reader",
		Description: "A local-first book reader",
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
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

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
