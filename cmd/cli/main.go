package main

import (
	"bufio"
	"fmt"
	jsonparser "jsonparser/parser" // Adjust import path as needed
	"os"
	"strings"
)

func main() {
	fmt.Println("=== JSON Parser CLI ===")
	
	reader := bufio.NewReader(os.Stdin)
	var jsonDocument, jsonSchema string
	var parsedDocument jsonparser.Value
	var documentValid bool
	
	for {
		// Display menu
		fmt.Println("\nChoose an option:")
		fmt.Println("1. Enter JSON document")
		fmt.Println("2. Enter JSON schema")
		fmt.Println("3. Display current JSON document")
		fmt.Println("4. Display current schema")
		fmt.Println("5. Validate JSON syntax")
		fmt.Println("6. Validate against schema")
		fmt.Println("7. Execute JSONPath query")  // New option
		fmt.Println("8. Exit")                    // Changed number
		fmt.Print("> ")
		
		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)
		
		switch choice {
		case "1":
			fmt.Println("Paste or type your JSON document and press Enter:")
			input, err := reader.ReadString('\n')
			if err != nil {
				fmt.Println("Error reading input:", err)
				continue
			}
			
			// Remove any trailing newlines and normalize the JSON
			jsonDocument = normalizeJSON(input)
			fmt.Printf("JSON document received (%d characters)\n", len(jsonDocument))
			
			// Reset document validation flag when new document is entered
			documentValid = false
			
		case "2":
			fmt.Println("Paste or type your JSON schema and press Enter:")
			input, err := reader.ReadString('\n')
			if err != nil {
				fmt.Println("Error reading input:", err)
				continue
			}
			
			// Remove any trailing newlines and normalize the JSON
			jsonSchema = normalizeJSON(input)
			fmt.Printf("JSON schema received (%d characters)\n", len(jsonSchema))
			
		case "3":
			if len(jsonDocument) == 0 {
				fmt.Println("No JSON document entered yet")
			} else {
				fmt.Println("Current JSON document:")
				fmt.Println(jsonDocument)
			}
			
		case "4":
			if len(jsonSchema) == 0 {
				fmt.Println("No JSON schema entered yet")
			} else {
				fmt.Println("Current JSON schema:")
				fmt.Println(jsonSchema)
			}
			
		case "5":
			if len(jsonDocument) == 0 {
				fmt.Println("Error: Please enter a JSON document first")
				continue
			}
			
			valid, message := jsonparser.ValidateSyntax(jsonDocument)
			if valid {
				fmt.Println("✅ Valid JSON syntax:", message)
				
				// Parse and store the document when syntax is valid
				var err error
				parsedDocument, err = jsonparser.Parse(jsonDocument)
				if err != nil {
					fmt.Println("❌ Error parsing JSON:", err)
					documentValid = false
				} else {
					documentValid = true
				}
			} else {
				fmt.Println("❌ Invalid JSON:", message)
				documentValid = false
			}
			
		case "6":
			if len(jsonDocument) == 0 {
				fmt.Println("Error: Please enter a JSON document first")
				continue
			}
			
			if len(jsonSchema) == 0 {
				fmt.Println("Error: Please enter a JSON schema first")
				continue
			}
			
			valid, message := jsonparser.ValidateSchema(jsonDocument, jsonSchema)
			if valid {
				fmt.Println("✅ JSON is valid against schema:", message)
				
				// Parse and store the document when schema validation is successful
				var err error
				parsedDocument, err = jsonparser.Parse(jsonDocument)
				if err != nil {
					fmt.Println("❌ Error parsing JSON:", err)
					documentValid = false
				} else {
					documentValid = true
				}
			} else {
				fmt.Println("❌ Validation failed:", message)
				documentValid = false
			}
			
		case "7":
			// Execute JSONPath query
			if !documentValid {
				fmt.Println("Error: Please validate a JSON document first (option 5 or 6)")
				continue
			}
			
			fmt.Println("Enter JSONPath query (e.g., $.users[0].name):")
			query, err := reader.ReadString('\n')
			if err != nil {
				fmt.Println("Error reading input:", err)
				continue
			}
			query = strings.TrimSpace(query)
			
			if query == "" {
				fmt.Println("Error: Empty query")
				continue
			}
			
			// Execute the query
			result, err := jsonparser.Query(parsedDocument, query)
			if err != nil {
				fmt.Println("❌ Query error:", err)
				continue
			}
			
			// Display the result as a single line
			fmt.Println("Query result:")
			fmt.Println(jsonparser.Stringify(result))
			
		case "8":  // Changed number
			fmt.Println("Exiting...")
			return
			
		default:
			fmt.Println("Invalid choice. Please enter a number from 1-8.")  // Updated range
		}
	}
}

func normalizeJSON(input string) string {
	// Trim spaces, handle newlines by just keeping all content
	return strings.TrimSpace(input)
}