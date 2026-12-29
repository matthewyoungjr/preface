package main

import (
	"log/slog"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/matthewyoungjr/preface/internal/app"
)

// newMenu makes the menu bar with its shortcuts. It also returns the function that turns the items of the Book menu on and off.
func newMenu() (*application.Menu, func(app.BookMenu)) {
	menu := application.NewMenu()
	fillAppMenu(menu.AddSubmenu(appName))

	file := menu.AddSubmenu("File")
	addAction(file, "Add Books…", "CmdOrCtrl+O", "add-books")
	file.AddSeparator()
	file.AddRole(application.CloseWindow)

	menu.AddRole(application.EditMenu)
	showBookMenu := fillBookMenu(menu.AddSubmenu("Book"))
	menu.AddRole(application.WindowMenu)

	help := menu.AddSubmenu("Help")
	addLink(help, "Website", "https://matthewyoung.dev")
	addLink(help, "GitHub", "https://github.com/matthewyoungjr")
	return menu, showBookMenu
}

func fillAppMenu(menu *application.Menu) {
	menu.AddRole(application.About)
	menu.AddSeparator()
	addAction(menu, "Settings…", "CmdOrCtrl+,", "open-settings")
	menu.AddSeparator()
	menu.AddRole(application.ServicesMenu)
	menu.AddSeparator()
	menu.AddRole(application.Hide)
	menu.AddRole(application.HideOthers)
	menu.AddRole(application.UnHide)
	menu.AddSeparator()
	menu.AddRole(application.Quit)
}

// fillBookMenu starts with all items off, because no book is open.
func fillBookMenu(menu *application.Menu) (show func(app.BookMenu)) {
	// The page items show no keys. An arrow key in the menu bar would not reach a text field any more.
	next := addAction(menu, "Next Page", "", "next")
	previous := addAction(menu, "Previous Page", "", "previous")
	menu.AddSeparator()
	side := addAction(menu, "Contents and Notes", "CmdOrCtrl+OptionOrAlt+C", "side")
	search := addAction(menu, "Search in This Book", "CmdOrCtrl+F", "search")
	bookmark := addAction(menu, "Bookmark This Page", "CmdOrCtrl+D", "bookmark")
	menu.AddSeparator()
	settings := addAction(menu, "Text Settings", "CmdOrCtrl+OptionOrAlt+T", "settings")
	larger := addAction(menu, "Larger Text", "CmdOrCtrl+plus", "larger")
	smaller := addAction(menu, "Smaller Text", "CmdOrCtrl+-", "smaller")
	menu.AddSeparator()
	back := addAction(menu, "Back to Library", "CmdOrCtrl+L", "library")

	show = func(state app.BookMenu) {
		for _, item := range []*application.MenuItem{next, previous, side, bookmark, settings, back} {
			item.SetEnabled(state.IsOpen)
		}
		search.SetEnabled(state.CanSearch)
		larger.SetEnabled(state.CanResize)
		smaller.SetEnabled(state.CanResize)
	}
	show(app.BookMenu{})
	return show
}

// addAction adds an item that sends its action to the frontend. Keys can be empty.
func addAction(menu *application.Menu, label, keys, action string) *application.MenuItem {
	item := menu.Add(label).OnClick(func(*application.Context) { application.Get().Event.Emit(menuAction, action) })
	if keys != "" {
		item.SetAccelerator(keys)
	}
	return item
}

func addLink(menu *application.Menu, label, address string) {
	menu.Add(label).OnClick(func(*application.Context) {
		if err := openInBrowser(address); err != nil {
			slog.Error("open link", "address", address, "error", err)
		}
	})
}
