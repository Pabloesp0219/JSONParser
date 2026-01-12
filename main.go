package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
)

func main() {
	// Initialize Fyne application
	myApp := app.New()
	
	// Create main window with title
	window := myApp.NewWindow("Parse JSON")
	
	// Set default window size
	window.Resize(fyne.NewSize(800, 600))
	
	// Create and set the main content (defined in GUI.go)
	content := createMainUI()  // Changed function name - no parameters needed
	window.SetContent(content)
	
	// Display window and start application event loop
	window.ShowAndRun()
}