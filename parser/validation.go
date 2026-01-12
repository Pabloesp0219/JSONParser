package jsonparser

import (
	"fmt"
	"math"
	"strings"
)

// ValidationError represents a validation error with location information
type ValidationError struct {
	Message string
	Path    string
}

func (e ValidationError) Error() string {
	if e.Path != "" {
		return fmt.Sprintf("at path '%s': %s", e.Path, e.Message)
	}
	return e.Message
}

// ValidationResult holds the result of validation
type ValidationResult struct {
	Valid  bool
	Errors []ValidationError
}

func (r ValidationResult) String() string {
	if r.Valid {
		return "Valid"
	}
	
	var errorMessages []string
	for _, err := range r.Errors {
		errorMessages = append(errorMessages, err.Error())
	}
	return strings.Join(errorMessages, "; ")
}

// ValidateSyntax validates JSON syntax and returns validation result
func ValidateSyntax(jsonStr string) (bool, string) {
	if strings.TrimSpace(jsonStr) == "" {
		return false, "Empty JSON document"
	}
	
	_, err := Parse(jsonStr)
	if err != nil {
		return false, fmt.Sprintf("Syntax error: %s", err.Error())
	}
	
	return true, "Valid JSON syntax"
}

// ValidateSchema validates a JSON document against a JSON schema
func ValidateSchema(jsonStr, schemaStr string) (bool, string) {
	// First validate syntax of both documents
	if valid, msg := ValidateSyntax(jsonStr); !valid {
		return false, fmt.Sprintf("Invalid JSON document: %s", msg)
	}
	
	if valid, msg := ValidateSyntax(schemaStr); !valid {
		return false, fmt.Sprintf("Invalid JSON schema: %s", msg)
	}
	
	// Parse both documents
	jsonValue, err := Parse(jsonStr)
	if err != nil {
		return false, fmt.Sprintf("Failed to parse JSON document: %s", err.Error())
	}
	
	schemaValue, err := Parse(schemaStr)
	if err != nil {
		return false, fmt.Sprintf("Failed to parse JSON schema: %s", err.Error())
	}
	
	// Validate against schema
	result := validateAgainstSchema(jsonValue, schemaValue, "")
	
	if result.Valid {
		return true, "Valid against schema"
	}
	
	return false, result.String()
}

// validateAgainstSchema performs recursive schema validation
func validateAgainstSchema(value Value, schema Value, path string) ValidationResult {
	result := ValidationResult{Valid: true, Errors: []ValidationError{}}
	
	if schema.Type != TypeObject {
		result.Valid = false
		result.Errors = append(result.Errors, ValidationError{
			Message: "Schema must be an object",
			Path:    path,
		})
		return result
	}
	
	// Check type validation
	if typeSchema, exists := schema.Object["type"]; exists {
		typeResult := validateType(value, typeSchema, path)
		if !typeResult.Valid {
			result.Valid = false
			result.Errors = append(result.Errors, typeResult.Errors...)
		}
	}
	
	// Check constraints based on type
	switch value.Type {
	case TypeNumber:
		constraintResult := validateNumberConstraints(value, schema, path)
		if !constraintResult.Valid {
			result.Valid = false
			result.Errors = append(result.Errors, constraintResult.Errors...)
		}
	case TypeString:
		constraintResult := validateStringConstraints(value, schema, path)
		if !constraintResult.Valid {
			result.Valid = false
			result.Errors = append(result.Errors, constraintResult.Errors...)
		}
	case TypeArray:
		constraintResult := validateArrayConstraints(value, schema, path)
		if !constraintResult.Valid {
			result.Valid = false
			result.Errors = append(result.Errors, constraintResult.Errors...)
		}
	case TypeObject:
		constraintResult := validateObjectConstraints(value, schema, path)
		if !constraintResult.Valid {
			result.Valid = false
			result.Errors = append(result.Errors, constraintResult.Errors...)
		}
	}
	
	return result
}

// validateType handles both single type strings and arrays of types
func validateType(value Value, typeSchema Value, path string) ValidationResult {
	result := ValidationResult{Valid: true, Errors: []ValidationError{}}
	
	switch typeSchema.Type {
	case TypeString:
		// Single type validation
		expectedType := typeSchema.String
		if !isValidType(value, expectedType) {
			result.Valid = false
			result.Errors = append(result.Errors, ValidationError{
				Message: fmt.Sprintf("Expected type '%s', got '%s'", expectedType, getTypeName(value.Type)),
				Path:    path,
			})
		}
	case TypeArray:
		// Multiple type validation
		validType := false
		var allowedTypes []string
		
		for _, typeValue := range typeSchema.Array {
			if typeValue.Type == TypeString {
				allowedTypes = append(allowedTypes, typeValue.String)
				if isValidType(value, typeValue.String) {
					validType = true
					break
				}
			}
		}
		
		if !validType {
			result.Valid = false
			result.Errors = append(result.Errors, ValidationError{
				Message: fmt.Sprintf("Expected one of types %v, got '%s'", allowedTypes, getTypeName(value.Type)),
				Path:    path,
			})
		}
	default:
		result.Valid = false
		result.Errors = append(result.Errors, ValidationError{
			Message: "Type definition must be a string or array of strings",
			Path:    path,
		})
	}
	
	return result
}

// isValidType checks if a value matches the expected type string
func isValidType(value Value, expectedType string) bool {
	switch expectedType {
	case "null":
		return value.Type == TypeNull
	case "boolean":
		return value.Type == TypeBool
	case "number":
		return value.Type == TypeNumber
	case "integer":
		return value.Type == TypeNumber && value.Number == math.Floor(value.Number)
	case "string":
		return value.Type == TypeString
	case "array":
		return value.Type == TypeArray
	case "object":
		return value.Type == TypeObject
	default:
		return false
	}
}

// getTypeName returns the string representation of a ValueType
func getTypeName(valueType ValueType) string {
	switch valueType {
	case TypeNull:
		return "null"
	case TypeBool:
		return "boolean"
	case TypeNumber:
		return "number"
	case TypeString:
		return "string"
	case TypeArray:
		return "array"
	case TypeObject:
		return "object"
	default:
		return "unknown"
	}
}

// validateNumberConstraints validates minimum and maximum constraints for numbers
func validateNumberConstraints(value Value, schema Value, path string) ValidationResult {
	result := ValidationResult{Valid: true, Errors: []ValidationError{}}
	
	if value.Type != TypeNumber {
		return result
	}
	
	// Check minimum constraint
	if minSchema, exists := schema.Object["minimum"]; exists && minSchema.Type == TypeNumber {
		if value.Number < minSchema.Number {
			result.Valid = false
			result.Errors = append(result.Errors, ValidationError{
				Message: fmt.Sprintf("Value %g is less than minimum %g", value.Number, minSchema.Number),
				Path:    path,
			})
		}
	}
	
	// Check maximum constraint
	if maxSchema, exists := schema.Object["maximum"]; exists && maxSchema.Type == TypeNumber {
		if value.Number > maxSchema.Number {
			result.Valid = false
			result.Errors = append(result.Errors, ValidationError{
				Message: fmt.Sprintf("Value %g is greater than maximum %g", value.Number, maxSchema.Number),
				Path:    path,
			})
		}
	}
	
	return result
}

// validateStringConstraints validates minLength and maxLength constraints for strings
func validateStringConstraints(value Value, schema Value, path string) ValidationResult {
	result := ValidationResult{Valid: true, Errors: []ValidationError{}}
	
	if value.Type != TypeString {
		return result
	}
	
	stringLength := len(value.String)
	
	// Check minLength constraint
	if minLengthSchema, exists := schema.Object["minLength"]; exists && minLengthSchema.Type == TypeNumber {
		minLength := int(minLengthSchema.Number)
		if stringLength < minLength {
			result.Valid = false
			result.Errors = append(result.Errors, ValidationError{
				Message: fmt.Sprintf("String length %d is less than minLength %d", stringLength, minLength),
				Path:    path,
			})
		}
	}
	
	// Check maxLength constraint
	if maxLengthSchema, exists := schema.Object["maxLength"]; exists && maxLengthSchema.Type == TypeNumber {
		maxLength := int(maxLengthSchema.Number)
		if stringLength > maxLength {
			result.Valid = false
			result.Errors = append(result.Errors, ValidationError{
				Message: fmt.Sprintf("String length %d is greater than maxLength %d", stringLength, maxLength),
				Path:    path,
			})
		}
	}
	
	return result
}

// validateArrayConstraints validates minItems and maxItems constraints for arrays
func validateArrayConstraints(value Value, schema Value, path string) ValidationResult {
	result := ValidationResult{Valid: true, Errors: []ValidationError{}}
	
	if value.Type != TypeArray {
		return result
	}
	
	arrayLength := len(value.Array)
	
	// Check minItems constraint
	if minItemsSchema, exists := schema.Object["minItems"]; exists && minItemsSchema.Type == TypeNumber {
		minItems := int(minItemsSchema.Number)
		if arrayLength < minItems {
			result.Valid = false
			result.Errors = append(result.Errors, ValidationError{
				Message: fmt.Sprintf("Array length %d is less than minItems %d", arrayLength, minItems),
				Path:    path,
			})
		}
	}
	
	// Check maxItems constraint
	if maxItemsSchema, exists := schema.Object["maxItems"]; exists && maxItemsSchema.Type == TypeNumber {
		maxItems := int(maxItemsSchema.Number)
		if arrayLength > maxItems {
			result.Valid = false
			result.Errors = append(result.Errors, ValidationError{
				Message: fmt.Sprintf("Array length %d is greater than maxItems %d", arrayLength, maxItems),
				Path:    path,
			})
		}
	}
	
	// Validate array items against items schema
	if itemsSchema, exists := schema.Object["items"]; exists {
		for i, item := range value.Array {
			itemPath := fmt.Sprintf("%s[%d]", path, i)
			if path == "" {
				itemPath = fmt.Sprintf("[%d]", i)
			}
			
			itemResult := validateAgainstSchema(item, itemsSchema, itemPath)
			if !itemResult.Valid {
				result.Valid = false
				result.Errors = append(result.Errors, itemResult.Errors...)
			}
		}
	}
	
	return result
}

// validateObjectConstraints validates object properties and required fields
func validateObjectConstraints(value Value, schema Value, path string) ValidationResult {
	result := ValidationResult{Valid: true, Errors: []ValidationError{}}
	
	if value.Type != TypeObject {
		return result
	}
	
	// Check required properties
	if requiredSchema, exists := schema.Object["required"]; exists && requiredSchema.Type == TypeArray {
		for _, requiredItem := range requiredSchema.Array {
			if requiredItem.Type == TypeString {
				requiredProp := requiredItem.String
				if _, exists := value.Object[requiredProp]; !exists {
					result.Valid = false
					result.Errors = append(result.Errors, ValidationError{
						Message: fmt.Sprintf("Required property '%s' is missing", requiredProp),
						Path:    path,
					})
				}
			}
		}
	}
	
	// Validate properties against their schemas
	if propertiesSchema, exists := schema.Object["properties"]; exists && propertiesSchema.Type == TypeObject {
		for propName, propValue := range value.Object {
			if propSchema, exists := propertiesSchema.Object[propName]; exists {
				propPath := fmt.Sprintf("%s.%s", path, propName)
				if path == "" {
					propPath = propName
				}
				
				propResult := validateAgainstSchema(propValue, propSchema, propPath)
				if !propResult.Valid {
					result.Valid = false
					result.Errors = append(result.Errors, propResult.Errors...)
				}
			}
		}
	}
	
	return result
}

// ValidateWithDetails provides detailed validation information
func ValidateWithDetails(jsonStr, schemaStr string) ValidationResult {
	result := ValidationResult{Valid: true, Errors: []ValidationError{}}
	
	// Validate JSON syntax
	if valid, msg := ValidateSyntax(jsonStr); !valid {
		result.Valid = false
		result.Errors = append(result.Errors, ValidationError{
			Message: fmt.Sprintf("JSON syntax error: %s", msg),
			Path:    "",
		})
		return result
	}
	
	// Validate schema syntax
	if valid, msg := ValidateSyntax(schemaStr); !valid {
		result.Valid = false
		result.Errors = append(result.Errors, ValidationError{
			Message: fmt.Sprintf("Schema syntax error: %s", msg),
			Path:    "",
		})
		return result
	}
	
	// Parse documents
	jsonValue, err := Parse(jsonStr)
	if err != nil {
		result.Valid = false
		result.Errors = append(result.Errors, ValidationError{
			Message: fmt.Sprintf("Failed to parse JSON: %s", err.Error()),
			Path:    "",
		})
		return result
	}
	
	schemaValue, err := Parse(schemaStr)
	if err != nil {
		result.Valid = false
		result.Errors = append(result.Errors, ValidationError{
			Message: fmt.Sprintf("Failed to parse schema: %s", err.Error()),
			Path:    "",
		})
		return result
	}
	
	// Perform schema validation
	return validateAgainstSchema(jsonValue, schemaValue, "")
}

// GetValidationPath constructs a path string for nested validation errors
func GetValidationPath(basePath, key string, index int) string {
	if basePath == "" {
		if key != "" {
			return key
		}
		return fmt.Sprintf("[%d]", index)
	}
	
	if key != "" {
		return fmt.Sprintf("%s.%s", basePath, key)
	}
	return fmt.Sprintf("%s[%d]", basePath, index)
}

// IsValidJSONType checks if a string represents a valid JSON Schema type
func IsValidJSONType(typeStr string) bool {
	validTypes := []string{"null", "boolean", "number", "integer", "string", "array", "object"}
	for _, validType := range validTypes {
		if typeStr == validType {
			return true
		}
	}
	return false
}

// CompareValues compares two JSON values for equality (useful for testing)
func CompareValues(v1, v2 Value) bool {
	if v1.Type != v2.Type {
		return false
	}
	
	switch v1.Type {
	case TypeNull:
		return true
	case TypeBool:
		return v1.Bool == v2.Bool
	case TypeNumber:
		return v1.Number == v2.Number
	case TypeString:
		return v1.String == v2.String
	case TypeArray:
		if len(v1.Array) != len(v2.Array) {
			return false
		}
		for i, item1 := range v1.Array {
			if !CompareValues(item1, v2.Array[i]) {
				return false
			}
		}
		return true
	case TypeObject:
		if len(v1.Object) != len(v2.Object) {
			return false
		}
		for key, value1 := range v1.Object {
			value2, exists := v2.Object[key]
			if !exists || !CompareValues(value1, value2) {
				return false
			}
		}
		return true
	default:
		return false
	}
}

// FormatValidationErrors formats validation errors for display
func FormatValidationErrors(errors []ValidationError) string {
	if len(errors) == 0 {
		return "No validation errors"
	}
	
	var formatted []string
	for i, err := range errors {
		formatted = append(formatted, fmt.Sprintf("%d. %s", i+1, err.Error()))
	}
	
	return strings.Join(formatted, "\n")
}
