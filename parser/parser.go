package jsonparser

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type ValueType int

const (
	TypeNull ValueType = iota
	TypeBool
	TypeNumber
	TypeString
	TypeArray
	TypeObject
)

type Value struct {
	Type    ValueType
	Bool    bool
	Number  float64
	String  string
	Array   []Value
	Object  map[string]Value
}

type Parser struct {
	input string
	pos   int
}

func Parse(input string) (Value, error) {
	p := &Parser{
		input: input,
		pos:   0,
	}
	return p.parseValue()
}

func (p *Parser) parseValue() (Value, error) {
	p.skipWhitespace()
	
	if p.pos >= len(p.input) {
		return Value{}, errors.New("unexpected end of input")
	}
	
	c := p.input[p.pos]
	switch c {
	case 'n':
		return p.parseNull()
	case 't':
		return p.parseTrue()
	case 'f':
		return p.parseFalse()
	case '"':
		return p.parseString()
	case '[':
		return p.parseArray()
	case '{':
		return p.parseObject()
	case '-', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		return p.parseNumber()
	default:
		return Value{}, fmt.Errorf("unexpected character %c at position %d", c, p.pos)
	}
}

func (p *Parser) parseNull() (Value, error) {
	if len(p.input) < p.pos+4 || p.input[p.pos:p.pos+4] != "null" {
		return Value{}, fmt.Errorf("expected 'null' at position %d", p.pos)
	}
	p.pos += 4
	return Value{Type: TypeNull}, nil
}

func (p *Parser) parseTrue() (Value, error) {
	if len(p.input) < p.pos+4 || p.input[p.pos:p.pos+4] != "true" {
		return Value{}, fmt.Errorf("expected 'true' at position %d", p.pos)
	}
	p.pos += 4
	return Value{Type: TypeBool, Bool: true}, nil
}

func (p *Parser) parseFalse() (Value, error) {
	if len(p.input) < p.pos+5 || p.input[p.pos:p.pos+5] != "false" {
		return Value{}, fmt.Errorf("expected 'false' at position %d", p.pos)
	}
	p.pos += 5
	return Value{Type: TypeBool, Bool: false}, nil
}

func (p *Parser) parseString() (Value, error) {
	p.pos++
	start := p.pos
	
	for p.pos < len(p.input) {
		if p.input[p.pos] == '\\' {
			p.pos += 2
			continue
		}
		if p.input[p.pos] == '"' {
			value := p.input[start:p.pos]
			value = strings.ReplaceAll(value, "\\\"", "\"")
			value = strings.ReplaceAll(value, "\\\\", "\\")
			value = strings.ReplaceAll(value, "\\n", "\n")
			value = strings.ReplaceAll(value, "\\r", "\r")
			value = strings.ReplaceAll(value, "\\t", "\t")
			
			p.pos++
			return Value{Type: TypeString, String: value}, nil
		}
		p.pos++
	}
	
	return Value{}, errors.New("unterminated string")
}

func (p *Parser) parseNumber() (Value, error) {
	start := p.pos
	
	if p.input[p.pos] == '-' {
		p.pos++
	}
	
	digits := false
	for p.pos < len(p.input) && p.input[p.pos] >= '0' && p.input[p.pos] <= '9' {
		digits = true
		p.pos++
	}
	if !digits {
		return Value{}, fmt.Errorf("expected digits at position %d", p.pos)
	}
	
	if p.pos < len(p.input) && p.input[p.pos] == '.' {
		p.pos++
		digits = false
		for p.pos < len(p.input) && p.input[p.pos] >= '0' && p.input[p.pos] <= '9' {
			digits = true
			p.pos++
		}
		if !digits {
			return Value{}, fmt.Errorf("expected digits after decimal point at position %d", p.pos)
		}
	}
	
	if p.pos < len(p.input) && (p.input[p.pos] == 'e' || p.input[p.pos] == 'E') {
		p.pos++
		if p.pos < len(p.input) && (p.input[p.pos] == '+' || p.input[p.pos] == '-') {
			p.pos++
		}
		digits = false
		for p.pos < len(p.input) && p.input[p.pos] >= '0' && p.input[p.pos] <= '9' {
			digits = true
			p.pos++
		}
		if !digits {
			return Value{}, fmt.Errorf("expected digits in exponent at position %d", p.pos)
		}
	}
	
	numStr := p.input[start:p.pos]
	num, err := strconv.ParseFloat(numStr, 64)
	if err != nil {
		return Value{}, err
	}
	
	return Value{Type: TypeNumber, Number: num}, nil
}

func (p *Parser) parseArray() (Value, error) {
	result := Value{
		Type:  TypeArray,
		Array: []Value{},
	}
	
	p.pos++
	p.skipWhitespace()
	
	if p.pos < len(p.input) && p.input[p.pos] == ']' {
		p.pos++
		return result, nil
	}
	
	for {
		value, err := p.parseValue()
		if err != nil {
			return Value{}, err
		}
		
		result.Array = append(result.Array, value)
		p.skipWhitespace()
		
		if p.pos >= len(p.input) {
			return Value{}, errors.New("unexpected end of array")
		}
		
		if p.input[p.pos] == ']' {
			p.pos++
			return result, nil
		}
		
		if p.input[p.pos] != ',' {
			return Value{}, fmt.Errorf("expected ',' or ']' at position %d", p.pos)
		}
		
		p.pos++
		p.skipWhitespace()
	}
}

func (p *Parser) parseObject() (Value, error) {
	result := Value{
		Type:   TypeObject,
		Object: make(map[string]Value),
	}
	
	p.pos++
	p.skipWhitespace()
	
	if p.pos < len(p.input) && p.input[p.pos] == '}' {
		p.pos++
		return result, nil
	}
	
	for {
		if p.pos >= len(p.input) || p.input[p.pos] != '"' {
			return Value{}, fmt.Errorf("expected string key at position %d", p.pos)
		}
		
		keyValue, err := p.parseString()
		if err != nil {
			return Value{}, err
		}
		
		key := keyValue.String
		p.skipWhitespace()
		
		if p.pos >= len(p.input) || p.input[p.pos] != ':' {
			return Value{}, fmt.Errorf("expected ':' at position %d", p.pos)
		}
		p.pos++
		
		value, err := p.parseValue()
		if err != nil {
			return Value{}, err
		}
		
		result.Object[key] = value
		p.skipWhitespace()
		
		if p.pos >= len(p.input) {
			return Value{}, errors.New("unexpected end of object")
		}
		
		if p.input[p.pos] == '}' {
			p.pos++
			return result, nil
		}
		
		if p.input[p.pos] != ',' {
			return Value{}, fmt.Errorf("expected ',' or '}' at position %d", p.pos)
		}
		
		p.pos++
		p.skipWhitespace()
	}
}

func (p *Parser) skipWhitespace() {
	for p.pos < len(p.input) && (p.input[p.pos] == ' ' || p.input[p.pos] == '\t' || p.input[p.pos] == '\n' || p.input[p.pos] == '\r') {
		p.pos++
	}
}

func Stringify(v Value) string {
	switch v.Type {
	case TypeNull:
		return "null"
	case TypeBool:
		if v.Bool {
			return "true"
		}
		return "false"
	case TypeNumber:
		return strconv.FormatFloat(v.Number, 'f', -1, 64)
	case TypeString:
		s := strings.ReplaceAll(v.String, "\\", "\\\\")
		s = strings.ReplaceAll(s, "\"", "\\\"")
		s = strings.ReplaceAll(s, "\n", "\\n")
		s = strings.ReplaceAll(s, "\r", "\\r")
		s = strings.ReplaceAll(s, "\t", "\\t")
		return "\"" + s + "\""
	case TypeArray:
		parts := make([]string, 0, len(v.Array))
		for _, item := range v.Array {
			parts = append(parts, Stringify(item))
		}
		return "[" + strings.Join(parts, ",") + "]"
	case TypeObject:
		parts := make([]string, 0, len(v.Object))
		for key, value := range v.Object {
			parts = append(parts, "\""+key+"\":"+Stringify(value))
		}
		return "{" + strings.Join(parts, ",") + "}"
	default:
		return ""
	}
}