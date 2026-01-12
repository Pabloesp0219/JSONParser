package jsonparser

import (
	"fmt"
	"sort"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// VisualizeJSON creates a collapsible visualization of the parsed JSON document
func VisualizeJSON(value Value) fyne.CanvasObject {
	// Create the main container
	mainContainer := container.NewVBox()
	
	// Create the visualization tree starting with the root node
	buildVisualization(mainContainer, value, "", 0, true) // Root starts expanded
	
	// Return the container directly - let the GUI handle scrolling
	return mainContainer
}

// buildVisualization recursively builds the visualization for a JSON value
func buildVisualization(parent *fyne.Container, value Value, key string, depth int, startExpanded bool) {
	// Create node container for this element and its potential children
	nodeContainer := container.NewVBox()
	
	// Create row for this node's display
	row := container.NewHBox()
	
	// Add indentation based on depth
	for i := 0; i < depth; i++ {
		row.Add(widget.NewLabel("  "))
	}
	
	// Format key prefix
	keyPrefix := ""
	if key != "" {
		keyPrefix = key + ": "
	}
	
	// Handle different types
	switch value.Type {
	case TypeObject:
		// Create object visualization
		objSize := len(value.Object)
		objLabel := fmt.Sprintf("%sobject {%d}", keyPrefix, objSize)
		
		// Create toggle button with correct initial state
		var toggleText string
		if startExpanded {
			toggleText = "▽"
		} else {
			toggleText = "▷"
		}
		toggleBtn := widget.NewButton(toggleText, nil)
		
		// Add toggle button and label to row
		row.Add(toggleBtn)
		row.Add(widget.NewLabel(objLabel))
		
		// Add row to node container
		nodeContainer.Add(row)
		
		// Create container for children
		childContainer := container.NewVBox()
		
		// Get sorted keys for consistent display
		keys := make([]string, 0, objSize)
		for k := range value.Object {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		
		// Add children to child container
		for _, k := range keys {
			buildVisualization(childContainer, value.Object[k], k, depth+1, false)
		}
		
		// Add child container to node container if expanded
		if startExpanded {
			nodeContainer.Add(childContainer)
		}
		
		// Set up toggle button behavior
		toggleBtn.OnTapped = func() {
			if toggleBtn.Text == "▽" {
				// Collapse
				toggleBtn.SetText("▷")
				nodeContainer.Remove(childContainer)
			} else {
				// Expand
				toggleBtn.SetText("▽")
				nodeContainer.Add(childContainer)
			}
			nodeContainer.Refresh()
		}
		
	case TypeArray:
		// Create array visualization
		arrSize := len(value.Array)
		arrLabel := fmt.Sprintf("%sarray [%d]", keyPrefix, arrSize)
		
		// Create toggle button with correct initial state
		var toggleText string
		if startExpanded {
			toggleText = "▽"
		} else {
			toggleText = "▷"
		}
		toggleBtn := widget.NewButton(toggleText, nil)
		
		// Add toggle button and label to row
		row.Add(toggleBtn)
		row.Add(widget.NewLabel(arrLabel))
		
		// Add row to node container
		nodeContainer.Add(row)
		
		// Create container for children
		childContainer := container.NewVBox()
		
		// Add children to child container
		for i, item := range value.Array {
			buildVisualization(childContainer, item, fmt.Sprintf("[%d]", i), depth+1, false)
		}
		
		// Add child container to node container if expanded
		if startExpanded {
			nodeContainer.Add(childContainer)
		}
		
		// Set up toggle button behavior
		toggleBtn.OnTapped = func() {
			if toggleBtn.Text == "▽" {
				// Collapse
				toggleBtn.SetText("▷")
				nodeContainer.Remove(childContainer)
			} else {
				// Expand
				toggleBtn.SetText("▽")
				nodeContainer.Add(childContainer)
			}
			nodeContainer.Refresh()
		}
		
	case TypeString:
		// Display string with green color
		row.Add(widget.NewLabel("  ")) // Placeholder for alignment
		
		if keyPrefix != "" {
			// Add property name in normal color
			row.Add(widget.NewLabel(keyPrefix))
		}
		
		// Create colored rich text for the string value
		valueText := widget.NewRichText(
			&widget.TextSegment{
				Text: value.String,
				Style: widget.RichTextStyle{
					ColorName: "success", // Green color
				},
			},
		)
		row.Add(valueText)
		nodeContainer.Add(row)
		
	case TypeNumber:
		// Display number with red color
		row.Add(widget.NewLabel("  ")) // Placeholder for alignment
		
		if keyPrefix != "" {
			// Add property name in normal color
			row.Add(widget.NewLabel(keyPrefix))
		}
		
		// Create colored rich text for the number value
		valueText := widget.NewRichText(
			&widget.TextSegment{
				Text: fmt.Sprintf("%g", value.Number),
				Style: widget.RichTextStyle{
					ColorName: "error", // Red color
				},
			},
		)
		row.Add(valueText)
		nodeContainer.Add(row)
		
	case TypeBool:
		// Display boolean with orange color
		row.Add(widget.NewLabel("  ")) // Placeholder for alignment
		
		if keyPrefix != "" {
			// Add property name in normal color
			row.Add(widget.NewLabel(keyPrefix))
		}
		
		// Create colored rich text for the boolean value
		valueText := widget.NewRichText(
			&widget.TextSegment{
				Text: fmt.Sprintf("%t", value.Bool),
				Style: widget.RichTextStyle{
					ColorName: "warning", // Orange color
				},
			},
		)
		row.Add(valueText)
		nodeContainer.Add(row)
		
	case TypeNull:
		// Display null with light gray color
		row.Add(widget.NewLabel("  ")) // Placeholder for alignment
		
		if keyPrefix != "" {
			// Add property name in normal color
			row.Add(widget.NewLabel(keyPrefix))
		}
		
		// Create colored rich text for the null value
		valueText := widget.NewRichText(
			&widget.TextSegment{
				Text: "null",
				Style: widget.RichTextStyle{
					ColorName: "disabled", // Light gray color
				},
			},
		)
		row.Add(valueText)
		nodeContainer.Add(row)
	}
	
	// Add node container to parent
	parent.Add(nodeContainer)
}
