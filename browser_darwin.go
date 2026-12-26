package main

import "github.com/wailsapp/wails/v3/pkg/application"

// openInBrowser opens a web address in the default browser.
func openInBrowser(address string) error {
	return application.Get().Browser.OpenURL(address)
}
