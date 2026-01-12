package jsonparser

import (
	"errors"
	"fmt"
	"strconv"
)

type TokenType int

const (
	RootToken TokenType = iota
	PropertyToken
	ArrayIndexToken
	WildcardToken
)

type Token struct {
	Type  TokenType
	Value string
}

// Query parses and executes a JSONPath query on a JSON document
func Query(document Value, queryStr string) (Value, error) {
	tokens, err := parseQuery(queryStr)
	if err != nil {
		return Value{}, err
	}
	
	return executeQuery(document, tokens)
}

// parseQuery converts a JSONPath query string into tokens
func parseQuery(queryStr string) ([]Token, error) {
	if len(queryStr) == 0 {
		return nil, errors.New("empty query")
	}
	
	// The query should start with $
	if queryStr[0] != '$' {
		return nil, errors.New("query must start with $")
	}
	
	tokens := []Token{{Type: RootToken, Value: "$"}}
	
	// Skip the root token
	i := 1
	for i < len(queryStr) {
		// Handle property access with dot notation
		if queryStr[i] == '.' {
			i++ // Skip the dot
			
			// Handle wildcard
			if i < len(queryStr) && queryStr[i] == '*' {
				tokens = append(tokens, Token{Type: WildcardToken, Value: "*"})
				i++
				continue
			}
			
			// Extract property name
			start := i
			for i < len(queryStr) && isValidPropertyChar(queryStr[i]) {
				i++
			}
			
			if start == i {
				return nil, fmt.Errorf("expected property name at position %d", i)
			}
			
			tokens = append(tokens, Token{Type: PropertyToken, Value: queryStr[start:i]})
		} else if queryStr[i] == '[' {
			i++ // Skip the opening bracket
			
			// Handle wildcard
			if i < len(queryStr) && queryStr[i] == '*' {
				i++ // Skip the wildcard
				if i >= len(queryStr) || queryStr[i] != ']' {
					return nil, fmt.Errorf("expected closing bracket after wildcard at position %d", i)
				}
				tokens = append(tokens, Token{Type: WildcardToken, Value: "[*]"})
				i++ // Skip the closing bracket
				continue
			}
			
			// Extract array index
			start := i
			for i < len(queryStr) && queryStr[i] >= '0' && queryStr[i] <= '9' {
				i++
			}
			
			if start == i {
				// Check if it's a quoted property name
				if i < len(queryStr) && (queryStr[i] == '"' || queryStr[i] == '\'') {
					quote := queryStr[i]
					i++ // Skip the opening quote
					start = i
					for i < len(queryStr) && queryStr[i] != quote {
						i++
					}
					if i >= len(queryStr) {
						return nil, fmt.Errorf("unterminated string in property access at position %d", start-1)
					}
					tokens = append(tokens, Token{Type: PropertyToken, Value: queryStr[start:i]})
					i++ // Skip the closing quote
				} else {
					return nil, fmt.Errorf("expected array index or quoted property name at position %d", i)
				}
			} else {
				// It's an array index
				tokens = append(tokens, Token{Type: ArrayIndexToken, Value: queryStr[start:i]})
			}
			
			if i >= len(queryStr) || queryStr[i] != ']' {
				return nil, fmt.Errorf("expected closing bracket at position %d", i)
			}
			i++ // Skip the closing bracket
		} else {
			return nil, fmt.Errorf("unexpected character %c at position %d", queryStr[i], i)
		}
	}
	
	return tokens, nil
}

// executeQuery applies a series of JSONPath tokens to a document
func executeQuery(document Value, tokens []Token) (Value, error) {
	// Handle the root token
	if len(tokens) == 0 || tokens[0].Type != RootToken {
		return Value{}, errors.New("query must start with root token ($)")
	}
	
	// Start with the document
	return executeTokens(document, tokens[1:])
}

// executeTokens applies tokens to a value and returns the result
func executeTokens(current Value, tokens []Token) (Value, error) {
	// Base case: no tokens left, return the current value
	if len(tokens) == 0 {
		return current, nil
	}
	
	token := tokens[0]
	remainingTokens := tokens[1:]
	
	switch token.Type {
	case PropertyToken:
		if current.Type != TypeObject {
			return Value{}, fmt.Errorf("cannot access property '%s' on non-object value", token.Value)
		}
		
		value, exists := current.Object[token.Value]
		if !exists {
			return Value{}, fmt.Errorf("property '%s' not found", token.Value)
		}
		
		return executeTokens(value, remainingTokens)
		
	case ArrayIndexToken:
		if current.Type != TypeArray {
			return Value{}, fmt.Errorf("cannot access index on non-array value")
		}
		
		index, err := strconv.Atoi(token.Value)
		if err != nil {
			return Value{}, fmt.Errorf("invalid array index: %s", token.Value)
		}
		
		if index < 0 || index >= len(current.Array) {
			return Value{}, fmt.Errorf("array index out of bounds: %d", index)
		}
		
		return executeTokens(current.Array[index], remainingTokens)
		
	case WildcardToken:
		if token.Value == "*" {
			// Property wildcard
			if current.Type != TypeObject {
				return Value{}, fmt.Errorf("cannot use property wildcard on non-object value")
			}
			
			if len(remainingTokens) == 0 {
				// Return all property values as an array
				result := Value{
					Type:  TypeArray,
					Array: make([]Value, 0, len(current.Object)),
				}
				
				for _, v := range current.Object {
					result.Array = append(result.Array, v)
				}
				
				return result, nil
			} else {
				// Apply remaining tokens to each property
				result := Value{
					Type:  TypeArray,
					Array: []Value{},
				}
				
				for _, v := range current.Object {
					subResult, err := executeTokens(v, remainingTokens)
					if err == nil {
						// Only include results that were successful
						if subResult.Type == TypeArray {
							// Flatten arrays
							result.Array = append(result.Array, subResult.Array...)
						} else {
							result.Array = append(result.Array, subResult)
						}
					}
				}
				
				return result, nil
			}
		} else if token.Value == "[*]" {
			// Array wildcard
			if current.Type != TypeArray {
				return Value{}, fmt.Errorf("cannot use array wildcard on non-array value")
			}
			
			if len(remainingTokens) == 0 {
				// If no more tokens, return the array as is
				return current, nil
			} else {
				// Apply remaining tokens to each array element
				result := Value{
					Type:  TypeArray,
					Array: []Value{},
				}
				
				for _, item := range current.Array {
					subResult, err := executeTokens(item, remainingTokens)
					if err == nil {
						// Only include results that were successful
						if subResult.Type == TypeArray {
							// Flatten arrays
							result.Array = append(result.Array, subResult.Array...)
						} else {
							result.Array = append(result.Array, subResult)
						}
					}
				}
				
				return result, nil
			}
		}
	}
	
	return Value{}, fmt.Errorf("unexpected token type: %v", token.Type)
}

// isValidPropertyChar checks if a character can be part of a property name
func isValidPropertyChar(c byte) bool {
	return (c >= 'a' && c <= 'z') || 
	       (c >= 'A' && c <= 'Z') || 
	       (c >= '0' && c <= '9') || 
	       c == '_' ||
	       c == '-' ||
	       c == '@' ||
	       c == '$'
}
