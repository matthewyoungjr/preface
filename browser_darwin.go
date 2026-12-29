package main

import "github.com/wailsapp/wails/v3/pkg/application"

func openInBrowser(address string) error {
	return application.Get().Browser.OpenURL(address)
}
