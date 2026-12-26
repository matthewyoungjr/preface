package main

import "github.com/wailsapp/wails/v3/pkg/application"

func styleApp(options *application.Options) {
	options.Mac.ApplicationShouldTerminateAfterLastWindowClosed = true
}

// styleWindow puts the red, yellow and green buttons inside the toolbar.
func styleWindow(options *application.WebviewWindowOptions) {
	options.Mac = application.MacWindow{
		TitleBar: application.MacTitleBarHiddenInset,
		// Links and the marks of footnotes must work from the keyboard.
		WebviewPreferences: application.MacWebviewPreferences{TabFocusesLinks: application.Enabled},
	}
}
