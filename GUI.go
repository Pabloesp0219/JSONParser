package main

import (
	jsonparser "jsonparser/parser"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// Global state to share between tabs
var (
	parsedDocument jsonparser.Value
	documentValid  bool
	jsonDocInput   *widget.Entry // Used to access the JSON document from both tabs
	visualizeContainer *fyne.Container // Variable for visualization
)

func createMainUI() fyne.CanvasObject {
	validateTab := createValidateTab()
	extractTab := createExtractTab()
	visualizeTab := createVisualizeTab() // Add the new tab
	
	tabs := container.NewAppTabs(
		container.NewTabItem("Validate", validateTab),
		container.NewTabItem("Extract", extractTab),
		container.NewTabItem("Visualize", visualizeTab), // Add to tabs
	)
	
	tabs.SetTabLocation(container.TabLocationTop)
	
	return tabs
}

func createValidateTab() fyne.CanvasObject {
	jsonDocLabel := widget.NewLabel("JSON Document")
	jsonDocInput = widget.NewMultiLineEntry() // Store in global variable
	jsonDocInput.SetPlaceHolder(`{
  "users": [
    {
      "id": 1,
      "name": "John Doe",
      "email": "john@example.com",
      "address": {
        "street": "123 Main St",
        "city": "Anytown",
        "zipcode": "12345"
      },
      "phone": "555-1234",
      "isActive": true
    },
    {
      "id": 2,
      "name": "Jane Smith",
      "email": "jane@example.com",
      "address": {
        "street": "456 Oak Ave",
        "city": "Somewhere",
        "zipcode": "67890"
      },
      "phone": "555-5678",
      "isActive": false
    }
  ],
  "organization": "Example Corp",
  "created": "2023-07-15T10:30:00Z"
}`)
	jsonDocInput.Wrapping = fyne.TextWrapWord
	
	jsonSchemaLabel := widget.NewLabel("JSON Schema")
	jsonSchemaInput := widget.NewMultiLineEntry()
	jsonSchemaInput.SetPlaceHolder(`{
  "$schema": "http://json-schema.org/draft-07/schema#",
  "type": "object",
  "properties": {
    "users": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "id": { "type": "integer" },
          "name": { "type": "string" },
          "email": { "type": "string", "format": "email" },
          "address": {
            "type": "object",
            "properties": {
              "street": { "type": "string" },
              "city": { "type": "string" },
              "zipcode": { "type": "string" }
            },
            "required": ["street", "city", "zipcode"]
          },
          "phone": { "type": "string" },
          "isActive": { "type": "boolean" }
        },
        "required": ["id", "name", "email"]
      }
    },
    "organization": { "type": "string" },
    "created": { "type": "string", "format": "date-time" }
  },
  "required": ["users", "organization"]
}`)
	jsonSchemaInput.Wrapping = fyne.TextWrapWord
	resultsLabel := widget.NewLabel("")
	resultsLabel.Alignment = fyne.TextAlignCenter
	
	schemaValidationBtn := widget.NewButton("Schema Validation", func() {
		if len(jsonDocInput.Text) > 0 && len(jsonSchemaInput.Text) > 0 {
			valid, msg := jsonparser.ValidateSchema(jsonDocInput.Text, jsonSchemaInput.Text)
			if valid {
				resultsLabel.SetText("✓ Valid against schema")
				// Parse the document if it's valid
				parseDocument(jsonDocInput.Text, resultsLabel)
			} else {
				resultsLabel.SetText("✗ " + msg)
				documentValid = false
			}
		} else {
			resultsLabel.SetText("✗ Please provide both JSON document and schema")
			documentValid = false
		}
	})
	
	syntaxValidationBtn := widget.NewButton("Syntax Validation", func() {
		if len(jsonDocInput.Text) > 0 {
			valid, msg := jsonparser.ValidateSyntax(jsonDocInput.Text)
			if valid {
				resultsLabel.SetText("✓ Valid JSON syntax")
				// Parse the document if syntax is valid
				parseDocument(jsonDocInput.Text, resultsLabel)
			} else {
				resultsLabel.SetText("✗ " + msg)
				documentValid = false
			}
		} else {
			resultsLabel.SetText("✗ Please provide a JSON document")
			documentValid = false
		}
	})

	buttonContainer := container.NewHBox(
		layout.NewSpacer(),
		schemaValidationBtn,
		syntaxValidationBtn,
		layout.NewSpacer(),
	)

	docScrollContainer := container.NewVScroll(jsonDocInput)
	
	schemaScrollContainer := container.NewVScroll(jsonSchemaInput)

	contentContainer := container.New(layout.NewGridLayoutWithRows(2),
		container.NewBorder(jsonDocLabel, nil, nil, nil, docScrollContainer),
		container.NewBorder(jsonSchemaLabel, nil, nil, nil, schemaScrollContainer),
	)

	resultsButtonsContainer := container.NewVBox(
		container.NewPadded(resultsLabel),
		buttonContainer,
	)
	
	return container.NewBorder(
		nil,
		resultsButtonsContainer,
		nil,
		nil,
		contentContainer,
	)
}

// Helper function to parse and store the document
func parseDocument(jsonText string, resultsLabel *widget.Label) {
	var err error
	parsedDocument, err = jsonparser.Parse(jsonText)
	if err != nil {
		resultsLabel.SetText("✗ Error parsing JSON: " + err.Error())
		documentValid = false
		return
	}
	documentValid = true
	
	// Update visualization
	updateVisualization()
}

func createExtractTab() fyne.CanvasObject {
	queryLabel := widget.NewLabel("JSONPath Query")
	queryInput := widget.NewMultiLineEntry()
	queryInput.SetPlaceHolder("$.users[0].name")
	queryInput.Wrapping = fyne.TextWrapWord
	
	resultsLabel := widget.NewLabel("Query Results")
	
	// Use a TextGrid for formatted JSON display
	resultsArea := widget.NewMultiLineEntry()
	resultsArea.Wrapping = fyne.TextWrapWord
	// Make it read-only but don't disable it (to maintain normal text appearance)
	resultsArea.OnChanged = func(string) {} // Prevent editing by ignoring changes
	
	// Run button
	runButton := widget.NewButton("Run", func() {
		if !documentValid {
			resultsArea.SetText("Please validate a JSON document first in the Validate tab")
			return
		}
		
		if len(queryInput.Text) == 0 {
			resultsArea.SetText("Please enter a JSONPath query")
			return
		}
		
		// Execute the query
		result, err := jsonparser.Query(parsedDocument, queryInput.Text)
		if err != nil {
			resultsArea.SetText("Query error: " + err.Error())
		} else {
			// Format the result as JSON with pretty printing
			formattedJSON := formatJSON(jsonparser.Stringify(result))
			resultsArea.SetText(formattedJSON)
		}
	})
	
	buttonContainer := container.NewHBox(
		layout.NewSpacer(),
		runButton,
		layout.NewSpacer(),
	)
	
	queryScrollContainer := container.NewVScroll(queryInput)
	queryScrollContainer.SetMinSize(fyne.NewSize(0, 60))
	resultsScrollContainer := container.NewVScroll(resultsArea)
	
	return container.NewBorder(
		container.NewBorder(queryLabel, nil, nil, nil, queryScrollContainer),
		buttonContainer,
		nil,
		nil,
		container.NewBorder(resultsLabel, nil, nil, nil, resultsScrollContainer))
}

// Create the visualize tab
func createVisualizeTab() fyne.CanvasObject {
	// Create a label
	promptLabel := widget.NewLabel("Verify JSON syntax in the Validate tab to visualize the document")
	promptLabel.Alignment = fyne.TextAlignCenter
	
	// Create the container for visualization
	visualizeContainer = container.NewVBox(promptLabel)
	
	// Create scroll container
	scrollContainer := container.NewVScroll(visualizeContainer)
	
	// Use border layout to ensure proper expansion - the scroll container will fill all available space
	return container.NewBorder(
		nil, // top
		nil, // bottom  
		nil, // left
		nil, // right
		scrollContainer, // center - expands to fill available space
	)
}	

// Add a function to update the visualization
func updateVisualization() {
	if !documentValid {
		return
	}
	
	// Clear the visualization container
	visualizeContainer.RemoveAll()
	
	// Add the visualization
	visualizeContainer.Add(jsonparser.VisualizeJSON(parsedDocument))
	
	// Refresh the container
	visualizeContainer.Refresh()
}

// formatJSON adds indentation and line breaks to make JSON more readable
func formatJSON(jsonString string) string {
	var result strings.Builder
	indentLevel := 0
	inString := false
	
	for i := 0; i < len(jsonString); i++ {
		char := jsonString[i]
		
		// Handle string literals
		if char == '"' && (i == 0 || jsonString[i-1] != '\\') {
			inString = !inString
			result.WriteByte(char)
			continue
		}
		
		if inString {
			result.WriteByte(char)
			continue
		}
		
		// Handle formatting
		switch char {
		case '{', '[':
			result.WriteByte(char)
			indentLevel++
			result.WriteString("\n" + strings.Repeat("  ", indentLevel))
		case '}', ']':
			indentLevel--
			result.WriteString("\n" + strings.Repeat("  ", indentLevel))
			result.WriteByte(char)
		case ',':
			result.WriteByte(char)
			result.WriteString("\n" + strings.Repeat("  ", indentLevel))
		case ':':
			result.WriteByte(char)
			result.WriteByte(' ')
		default:
			result.WriteByte(char)
		}
	}
	
	return result.String()
}