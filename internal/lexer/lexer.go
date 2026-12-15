package lexer

import (
	"fmt"
	"strings"
	"unicode"
)

type Kind string

const (
	EOF     Kind = "EOF"
	Ident   Kind = "IDENT"
	Int     Kind = "INT"
	Float   Kind = "FLOAT"
	String  Kind = "STRING"
	Symbol  Kind = "SYMBOL"
	Keyword Kind = "KEYWORD"
)

type Token struct {
	Kind      Kind
	Text      string
	Line, Col int
}

var keywords = map[string]bool{"fn": true, "kernel": true, "let": true, "var": true, "return": true, "if": true, "else": true, "while": true, "true": true, "false": true}

func Lex(src string) ([]Token, error) {
	var out []Token
	line, col := 1, 1
	runes := []rune(src)
	for i := 0; i < len(runes); {
		c := runes[i]
		if c == '\n' {
			line++
			col = 1
			i++
			continue
		}
		if unicode.IsSpace(c) {
			col++
			i++
			continue
		}
		if c == '/' && i+1 < len(runes) && runes[i+1] == '/' {
			for i < len(runes) && runes[i] != '\n' {
				i++
				col++
			}
			continue
		}
		startCol := col
		if unicode.IsLetter(c) || c == '_' {
			start := i
			for i < len(runes) && (unicode.IsLetter(runes[i]) || unicode.IsDigit(runes[i]) || runes[i] == '_') {
				i++
				col++
			}
			text := string(runes[start:i])
			kind := Ident
			if keywords[text] {
				kind = Keyword
			}
			out = append(out, Token{kind, text, line, startCol})
			continue
		}
		if unicode.IsDigit(c) {
			start := i
			isFloat := false
			for i < len(runes) && (unicode.IsDigit(runes[i]) || runes[i] == '_') {
				i++
				col++
			}
			if i+1 < len(runes) && runes[i] == '.' && unicode.IsDigit(runes[i+1]) {
				isFloat = true
				i++
				col++
				for i < len(runes) && unicode.IsDigit(runes[i]) {
					i++
					col++
				}
			}
			kind := Int
			if isFloat {
				kind = Float
			}
			out = append(out, Token{kind, strings.ReplaceAll(string(runes[start:i]), "_", ""), line, startCol})
			continue
		}
		if c == '"' {
			i++
			col++
			var b strings.Builder
			for i < len(runes) && runes[i] != '"' {
				if runes[i] == '\\' && i+1 < len(runes) {
					i++
					col++
					switch runes[i] {
					case 'n':
						b.WriteRune('\n')
					case 't':
						b.WriteRune('\t')
					default:
						b.WriteRune(runes[i])
					}
				} else {
					b.WriteRune(runes[i])
				}
				i++
				col++
			}
			if i >= len(runes) {
				return nil, fmt.Errorf("%d:%d: unterminated string", line, startCol)
			}
			i++
			col++
			out = append(out, Token{String, b.String(), line, startCol})
			continue
		}
		two := ""
		if i+1 < len(runes) {
			two = string(runes[i : i+2])
		}
		if two == "==" || two == "!=" || two == "<=" || two == ">=" || two == "&&" || two == "||" {
			out = append(out, Token{Symbol, two, line, startCol})
			i += 2
			col += 2
			continue
		}
		if strings.ContainsRune("(){}[],:;=+-*/%<>!", c) {
			out = append(out, Token{Symbol, string(c), line, startCol})
			i++
			col++
			continue
		}
		return nil, fmt.Errorf("%d:%d: unexpected character %q", line, col, c)
	}
	out = append(out, Token{EOF, "", line, col})
	return out, nil
}
