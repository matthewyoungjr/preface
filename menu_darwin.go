package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/matthewyoungjr/quire/internal/app"
)

// newMenu makes the menu bar with its shortcuts. It also returns the function that turns the items of the Book menu on and off.
func newMenu(reader *application.App) (*application.Menu, func(app.BookMenu)) {
	add := func(menu *application.Menu, label, keys, action string) *application.MenuItem {
		item := menu.Add(label).OnClick(func(*application.Context) { reader.Event.Emit(menuAction, action) })
		if keys != "" {
			item.SetAccelerator(keys)
		}
		return item
	}

	menu := application.NewMenu()
	main := menu.AddSubmenu(appName)
	main.AddRole(application.About)
	main.AddSeparator()
	add(main, "Settings…", "CmdOrCtrl+,", "open-settings")
	main.AddSeparator()
	main.AddRole(application.ServicesMenu)
	main.AddSeparator()
	main.AddRole(application.Hide)
	main.AddRole(application.HideOthers)
	main.AddRole(application.UnHide)
	main.AddSeparator()
	main.AddRole(application.Quit)
	file := menu.AddSubmenu("File")
	add(file, "Add Books…", "CmdOrCtrl+O", "add-books")
	file.AddSeparator()
	file.AddRole(application.CloseWindow)
	menu.AddRole(application.EditMenu)

	// The page items show no keys. An arrow key in the menu bar would not reach a text field any more.
	book := menu.AddSubmenu("Book")
	next := add(book, "Next Page", "", "next")
	previous := add(book, "Previous Page", "", "previous")
	book.AddSeparator()
	side := add(book, "Contents and Notes", "CmdOrCtrl+OptionOrAlt+C", "side")
	search := add(book, "Search in This Book", "CmdOrCtrl+F", "search")
	bookmark := add(book, "Bookmark This Page", "CmdOrCtrl+D", "bookmark")
	book.AddSeparator()
	settings := add(book, "Text Settings", "CmdOrCtrl+OptionOrAlt+T", "settings")
	larger := add(book, "Larger Text", "CmdOrCtrl+plus", "larger")
	smaller := add(book, "Smaller Text", "CmdOrCtrl+-", "smaller")
	book.AddSeparator()
	back := add(book, "Back to Library", "CmdOrCtrl+L", "library")
	menu.AddRole(application.WindowMenu)

	help := menu.AddSubmenu("Help")
	addLink(help, "Website", "https://matthewyoung.dev")
	addLink(help, "GitHub", "https://github.com/matthewyoungjr")

	show := func(state app.BookMenu) {
		for _, item := range []*application.MenuItem{next, previous, side, bookmark, settings, back} {
			item.SetEnabled(state.IsOpen)
		}
		search.SetEnabled(state.CanSearch)
		larger.SetEnabled(state.CanResize)
		smaller.SetEnabled(state.CanResize)
	}
	show(app.BookMenu{})
	return menu, show
}

func addLink(menu *application.Menu, label, address string) {
	menu.Add(label).OnClick(func(*application.Context) {
		if err := openInBrowser(address); err != nil {
			log.Printf("open %s: %v", address, err)
		}
	})
}
