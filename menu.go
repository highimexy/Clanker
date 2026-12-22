package main

import (
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func buildAppMenu(app *application.App, getWindow func() *application.WebviewWindow) *application.Menu {
	navigate := func(page string) {
		if window := getWindow(); window != nil {
			focusWindow(window)
		}
		app.Event.Emit("navigate", page)
	}

	menu := app.Menu.New()

	if runtime.GOOS == "darwin" {
		if appMenu := application.NewAppMenu(); appMenu != nil {
			menu.Append(application.NewMenuFromItems(appMenu))
		}
	}

	fileMenu := menu.AddSubmenu("File")
	fileMenu.Add("Settings…").
		SetAccelerator("CmdOrCtrl+,").
		OnClick(func(*application.Context) { navigate("settings") })
	fileMenu.AddSeparator()
	if runtime.GOOS == "darwin" {
		fileMenu.AddRole(application.CloseWindow)
	} else {
		fileMenu.AddRole(application.Quit)
	}

	if editMenu := application.NewEditMenu(); editMenu != nil {
		menu.Append(application.NewMenuFromItems(editMenu))
	}
	if viewMenu := application.NewViewMenu(); viewMenu != nil {
		menu.Append(application.NewMenuFromItems(viewMenu))
	}
	if windowMenu := application.NewWindowMenu(); windowMenu != nil {
		menu.Append(application.NewMenuFromItems(windowMenu))
	}

	helpMenu := menu.AddSubmenu("Help")
	helpMenu.Add("About " + appName).
		OnClick(func(*application.Context) { navigate("about") })
	helpMenu.Add("Wails Documentation").
		OnClick(func(*application.Context) { _ = app.Browser.OpenURL("https://v3.wails.io/") })

	return menu
}
