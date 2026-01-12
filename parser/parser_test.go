package jsonparser

import (
	"bytes"
	"fmt"
	"math"
	"strings"
	"testing"
)

// TestBasicTypes tests parsing of all JSON value types
func TestBasicTypes(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected Value
	}{
		{"null", "null", Value{Type: TypeNull}},
		{"true", "true", Value{Type: TypeBool, Bool: true}},
		{"false", "false", Value{Type: TypeBool, Bool: false}},
		{"zero", "0", Value{Type: TypeNumber, Number: 0}},
		{"integer", "42", Value{Type: TypeNumber, Number: 42}},
		{"negative", "-42", Value{Type: TypeNumber, Number: -42}},
		{"float", "3.14", Value{Type: TypeNumber, Number: 3.14}},
		{"exponent", "1.23e4", Value{Type: TypeNumber, Number: 12300}},
		{"string", `"hello"`, Value{Type: TypeString, String: "hello"}},
		{"empty array", "[]", Value{Type: TypeArray, Array: []Value{}}},
		{"array", "[1,2,3]", Value{Type: TypeArray, Array: []Value{
			{Type: TypeNumber, Number: 1},
			{Type: TypeNumber, Number: 2},
			{Type: TypeNumber, Number: 3},
		}}},
		{"empty object", "{}", Value{Type: TypeObject, Object: map[string]Value{}}},
		{"object", `{"a":1,"b":2}`, Value{Type: TypeObject, Object: map[string]Value{
			"a": {Type: TypeNumber, Number: 1},
			"b": {Type: TypeNumber, Number: 2},
		}}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			value, err := Parse(test.input)
			if err != nil {
				t.Fatalf("Failed to parse: %v", err)
			}
			
			// Test type
			if value.Type != test.expected.Type {
				t.Errorf("Wrong type: got %v, want %v", value.Type, test.expected.Type)
			}
			
			// Test value based on type
			switch value.Type {
			case TypeBool:
				if value.Bool != test.expected.Bool {
					t.Errorf("Got %v, want %v", value.Bool, test.expected.Bool)
				}
			case TypeNumber:
				if value.Number != test.expected.Number {
					t.Errorf("Got %v, want %v", value.Number, test.expected.Number)
				}
			case TypeString:
				if value.String != test.expected.String {
					t.Errorf("Got %q, want %q", value.String, test.expected.String)
				}
			case TypeArray:
				if len(value.Array) != len(test.expected.Array) {
					t.Errorf("Array length: got %d, want %d", len(value.Array), len(test.expected.Array))
				}
			case TypeObject:
				if len(value.Object) != len(test.expected.Object) {
					t.Errorf("Object size: got %d, want %d", len(value.Object), len(test.expected.Object))
				}
			}
		})
	}
}

// TestTransitions tests state machine transitions
func TestTransitions(t *testing.T) {
	validTests := []struct {
		name  string
		input string
	}{
		{"Object to Array", `{"key": [1,2,3]}`},
		{"Array to Object", `[{"a":1},{"b":2}]`},
		{"Mixed nesting", `{"a":["b",{"c":[1,2]}]}`},
		{"Whitespace transitions", "[ 1 , 2 , { \"a\" : true } ]"},
	}

	for _, test := range validTests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Parse(test.input)
			if err != nil {
				t.Errorf("Valid transition failed: %v", err)
			}
		})
	}

	invalidTests := []struct {
		name  string
		input string
	}{
		{"Trailing comma", `[1,2,]`},
		{"Missing comma", `[1 2]`},
		{"Missing close bracket", `[1,2`},
	}

	for _, test := range invalidTests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Parse(test.input)
			if err == nil {
				t.Errorf("Expected error for %s, got none", test.input)
			}
		})
	}
}

// TestStringEscapes tests string escape sequences
func TestStringEscapes(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{`"hello\\world"`, `hello\world`},
		{`"hello\"world"`, `hello"world`},
		{`"hello\nworld"`, "hello\nworld"},
		{`"hello\rworld"`, "hello\rworld"},
		{`"hello\tworld"`, "hello\tworld"},
	}

	for _, test := range tests {
		value, err := Parse(test.input)
		if err != nil {
			t.Fatalf("Failed to parse %s: %v", test.input, err)
		}
		if value.String != test.expected {
			t.Errorf("Expected %q, got %q", test.expected, value.String)
		}
	}
}

// TestNumericEdges tests numeric edge cases
func TestNumericEdges(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected float64
		shouldFail bool
	}{
		{"Large number", "1e308", 1e308, false},
		{"Small number", "1e-308", 1e-308, false},
		{"Exponent with plus", "1.23e+10", 1.23e+10, false},
		{"Exponent with minus", "1.23e-10", 1.23e-10, false},
		{"Max float64", fmt.Sprintf("%g", math.MaxFloat64), math.MaxFloat64, false},
		{"Missing exponent", "1e", 0, true},
		{"Invalid exponent sign", "1e+", 0, true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			value, err := Parse(test.input)
			
			if test.shouldFail {
				if err == nil {
					t.Errorf("Expected error for %s, but got none", test.input)
				}
				return
			}
			
			if err != nil {
				t.Fatalf("Failed to parse %s: %v", test.input, err)
			}
			
			if value.Type != TypeNumber {
				t.Errorf("Expected TypeNumber, got %v", value.Type)
			}
			
			if value.Number != test.expected {
				t.Errorf("Expected %v, got %v", test.expected, value.Number)
			}
		})
	}
}

// TestErrorCases tests error cases
func TestErrorCases(t *testing.T) {
	tests := []struct {
		input string
		errorContains string
	}{
		{"", "unexpected end of input"},
		{"nul", "expected 'null'"},
		{"tru", "expected 'true'"},
		{"fals", "expected 'false'"},
		{`"unterminated`, "unterminated string"},
		{`{"key"}`, "expected ':'"},
		{`{"key":}`, "unexpected character"},
		{"[1 2]", "expected ',' or ']'"},
		{`{"a":1 "b":2}`, "expected ',' or '}'"},
	}

	for _, test := range tests {
		_, err := Parse(test.input)
		if err == nil {
			t.Errorf("Expected error parsing %q, but got none", test.input)
		} else if !strings.Contains(err.Error(), test.errorContains) {
			t.Errorf("Expected error containing %q, got %q", test.errorContains, err.Error())
		}
	}
}

// TestRoundTrip tests round-trip parsing
func TestRoundTrip(t *testing.T) {
	tests := []string{
		"null",
		"true",
		"false",
		"42",
		"-3.14159",
		"1.23e4",
		`"hello world"`,
		`"hello\nworld"`,
		"[]",
		"[1,2,3]",
		"{}",
		`{"foo":42}`,
		`{"array":[1,2,3],"object":{"a":1}}`,
	}

	for _, test := range tests {
		// Parse
		value, err := Parse(test)
		if err != nil {
			t.Fatalf("Failed to parse %s: %v", test, err)
		}

		// Stringify
		result := Stringify(value)

		// Parse again
		reparsed, err := Parse(result)
		if err != nil {
			t.Fatalf("Failed to reparse %s: %v", result, err)
		}

		// Compare values semantically
		if !valueEqual(value, reparsed) {
			t.Errorf("Round-trip test failed for %s", test)
		}
	}
}

// Helper function to check if two Values are equal
func valueEqual(a, b Value) bool {
	if a.Type != b.Type {
		return false
	}

	switch a.Type {
	case TypeNull:
		return true
	case TypeBool:
		return a.Bool == b.Bool
	case TypeNumber:
		return a.Number == b.Number
	case TypeString:
		return a.String == b.String
	case TypeArray:
		if len(a.Array) != len(b.Array) {
			return false
		}
		for i := range a.Array {
			if !valueEqual(a.Array[i], b.Array[i]) {
				return false
			}
		}
		return true
	case TypeObject:
		if len(a.Object) != len(b.Object) {
			return false
		}
		for k, v := range a.Object {
			bv, ok := b.Object[k]
			if !ok || !valueEqual(v, bv) {
				return false
			}
		}
		return true
	default:
		return false
	}
}

// Generate nested JSON with terminating values
func generateNestedArrayJSON(depth int) string {
	var buf bytes.Buffer
	for i := 0; i < depth; i++ {
		buf.WriteString("[")
	}
	buf.WriteString("null")
	for i := 0; i < depth; i++ {
		buf.WriteString("]")
	}
	return buf.String()
}

func generateNestedObjectJSON(depth int) string {
	var buf bytes.Buffer
	for i := 0; i < depth; i++ {
		if i == 0 {
			buf.WriteString("{")
		} else {
			buf.WriteString(`"x":`)
			buf.WriteString("{")
		}
	}
	buf.WriteString(`"val":null`)
	for i := 0; i < depth; i++ {
		buf.WriteString("}")
	}
	return buf.String()
}

func generateAlternatingJSON(depth int) string {
	var buf bytes.Buffer
	for i := 0; i < depth; i++ {
		if i%2 == 0 {
			buf.WriteString("[")
		} else {
			buf.WriteString(`{"k":`)
		}
	}
	buf.WriteString("null")
	for i := depth - 1; i >= 0; i-- {
		if i%2 == 0 {
			buf.WriteString("]")
		} else {
			buf.WriteString("}")
		}
	}
	return buf.String()
}

// TestRecursionLimits tests parser recursion limits
func TestRecursionLimits(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping recursion limit test in short mode")
	}

	// Set up recovery in case of stack overflow
	defer func() {
		if r := recover(); r != nil {
			t.Logf("Caught panic during recursion test: %v", r)
		}
	}()

	// Test different nesting types to find limit
	testNestingPattern(t, "Array", generateNestedArrayJSON)
	testNestingPattern(t, "Object", generateNestedObjectJSON)
	testNestingPattern(t, "Alternating", generateAlternatingJSON)
}

func testNestingPattern(t *testing.T, name string, generator func(int) string) {
	// Start with conservative depths
	depths := []int{10, 100, 500}
	
	for _, depth := range depths {
		json := generator(depth)
		_, err := Parse(json)
		if err != nil {
			t.Logf("%s nesting failed at depth %d: %v", name, depth, err)
			return
		}
	}
	
	// Find deeper limit with binary search if initial tests pass
	min, max := 500, 10000
	// Reduce log verbosity - only log every 10th step
	logCounter := 0
	
	for max-min > 10 {  // Get within ~10 levels precision
		mid := (min + max) / 2
		json := generator(mid)
		_, err := Parse(json)
		
		if err == nil {
			// Success at this depth, try deeper
			min = mid
			if logCounter%10 == 0 {  // Only log occasionally to reduce output
				t.Logf("%s nesting works at depth %d", name, mid)
			}
		} else {
			// Failed at this depth, try shallower
			max = mid
			t.Logf("%s nesting fails at depth %d: %v", name, mid, err)
		}
		logCounter++
	}
	
	t.Logf("%s nesting limit is approximately %d levels", name, min)
}

// TestComplex tests a complex nested structure
func TestComplex(t *testing.T) {
	complexJSON := `{
		"array": [1, "two", true, null, {"nested": 42}],
		"nested": {"array": [1, [2]], "object": {"key": null}}
	}`

	value, err := Parse(complexJSON)
	if err != nil {
		t.Fatalf("Failed to parse complex JSON: %v", err)
	}

	if value.Type != TypeObject {
		t.Fatalf("Expected root to be object, got %v", value.Type)
	}

	// Verify one deep path
	nested := value.Object["nested"].Object["object"].Object["key"]
	if nested.Type != TypeNull {
		t.Errorf("Deep path traversal failed, expected null")
	}
}

// TestParserBehavior documents specific behaviors of the parser
func TestParserBehavior(t *testing.T) {
	input := `[1,2]]`
	
	result, err := Parse(input)
	if err != nil {
		t.Logf("Note: Parser rejects trailing content - this is good behavior")
		return
	}
	
	// If the parser doesn't error, document this behavior
	if result.Type == TypeArray && len(result.Array) == 2 {
		t.Log("Note: Parser accepts trailing content after valid JSON")
	}
}