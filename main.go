package main

import (
	"embed"
	_ "embed"
	"log"
	"runtime"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Wails uses Go's `embed` package to embed the frontend files into the binary.
// Any files in the frontend/dist folder will be embedded into the binary and
// made available to the frontend.
// See https://pkg.go.dev/embed for more information.

//go:embed all:frontend/dist
var assets embed.FS

func init() {
	// Register a custom event whose associated data type is string.
	// This is not required, but the binding generator will pick up registered events
	// and provide a strongly typed JS/TS API for them.
	application.RegisterEvent[string]("time")
}

// main function serves as the application's entry point. It initializes the application, creates a window,
// and starts a goroutine that emits a time-based event every second. It subsequently runs the application and
// logs any error that might occur.
func main() {

	// Create a new Wails application by providing the necessary options.
	// Variables 'Name' and 'Description' are for application metadata.
	// 'Assets' configures the asset server with the 'FS' variable pointing to the frontend files.
	// 'Bind' is a list of Go struct instances. The frontend has access to the methods of these instances.
	// 'Mac' options tailor the application when running an macOS.
	app := application.New(application.Options{
		Name:        "myapp",
		Description: "A demo of using raw HTML & CSS",
		Services: []application.Service{
			application.NewService(&GreetService{}),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	// Create a new window with the necessary options.
	// 'Title' is the title of the window.
	// 'Mac' options tailor the window when running on macOS.
	// 'BackgroundColour' is the background colour of the window.
	// 'URL' is the URL that will be loaded into the webview.
	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "启邦工具箱",
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour: application.NewRGB(27, 38, 54),
		URL:              "/",
	})
	createMenu(app, win)
	// Create a goroutine that emits an event containing the current time every second.
	// The frontend can listen to this event and update the UI accordingly.
	go func() {
		for {
			now := time.Now().Format(time.RFC1123)
			app.Event.Emit("time", now)
			time.Sleep(time.Second)
		}
	}()

	// Run the application. This blocks until the application has been exited.
	err := app.Run()

	// If an error occurred while running the application, log it and exit.
	if err != nil {
		log.Fatal(err)
	}
}

func createMenu(app *application.App, win *application.WebviewWindow) {
	menu := app.NewMenu()

	// Platform-specific application menu (macOS only)
	if runtime.GOOS == "darwin" {
		menu.AddRole(application.AppMenu)
	}

	// File menu
	fileMenu := menu.AddRole(application.FileMenu)
	fileMenu.Add("Import...").SetAccelerator("CmdOrCtrl+I").OnClick(handleImport)
	fileMenu.Add("Export...").SetAccelerator("CmdOrCtrl+E").OnClick(handleExport)

	// Edit menu
	menu.AddRole(application.EditMenu)

	// View menu
	viewMenu := menu.AddSubmenu("View")
	viewMenu.Add("Toggle Fullscreen").SetAccelerator("F11").OnClick(toggleFullscreen)
	viewMenu.AddSeparator()
	viewMenu.AddCheckbox("Show Sidebar", true).OnClick(toggleSidebar)
	viewMenu.AddCheckbox("Show Toolbar", true).OnClick(toggleToolbar)

	// Tools menu
	toolsMenu := menu.AddSubmenu("Tools")

	// Settings location varies by platform
	if runtime.GOOS == "darwin" {
		// On macOS, Preferences is in Application menu (added by AppMenu role)
	} else {
		toolsMenu.Add("Settings").SetAccelerator("CmdOrCtrl+,").OnClick(showSettings)
	}

	toolsMenu.AddSeparator()
	toolsMenu.AddCheckbox("Dark Mode", false).OnClick(toggleDarkMode)

	// Window menu
	menu.AddRole(application.WindowMenu)

	// Help menu
	helpMenu := menu.AddRole(application.HelpMenu)
	helpMenu.Add("Documentation").OnClick(openDocumentation)

	// About location varies by platform
	if runtime.GOOS == "darwin" {
		// On macOS, About is in Application menu (added by AppMenu role)
	} else {
		helpMenu.AddSeparator()
		helpMenu.Add("About").OnClick(showAbout)
	}
	win.SetMenu(menu)
	// Set the menu
	//app.SystemTray(menu)
}

func handleImport(ctx *application.Context) {
	// Implementation
}

func handleExport(ctx *application.Context) {
	// Implementation
}

func toggleFullscreen(ctx *application.Context) {
	//window := application.ContextWindow(ctx)
	//window.SetFullscreen(!window.IsFullscreen())
}

func toggleSidebar(ctx *application.Context) {
	// Implementation
}

func toggleToolbar(ctx *application.Context) {
	// Implementation
}

func showSettings(ctx *application.Context) {
	// Implementation
}

func toggleDarkMode(ctx *application.Context) {
	//isDark := ctx.ClickedMenuItem().Checked()
	// Apply theme
}

func openDocumentation(ctx *application.Context) {
	// Open browser
}

func showAbout(ctx *application.Context) {
	// Show about dialog
}
