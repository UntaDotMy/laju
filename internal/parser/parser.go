package parser

import (
	"fmt"
	"github.com/UntaDotMy/laju/internal/ast"
	"github.com/UntaDotMy/laju/internal/lexer"
	"strconv"
)

type parser struct {
	toks []lexer.Token
	pos  int
}

func Parse(toks []lexer.Token) (*ast.Program, error) {
	p := &parser{toks: toks}
	prog := &ast.Program{}
	for !p.atEOF() {
		fn, err := p.function()
		if err != nil {
			return nil, err
		}
		prog.Functions = append(prog.Functions, fn)
	}
	return prog, nil
}
func (p *parser) cur() lexer.Token { return p.toks[p.pos] }
func (p *parser) atEOF() bool      { return p.cur().Kind == lexer.EOF }
func (p *parser) next() lexer.Token {
	t := p.cur()
	if p.pos < len(p.toks)-1 {
		p.pos++
	}
	return t
}
func (p *parser) match(text string) bool {
	if p.cur().Text == text {
		p.next()
		return true
	}
	return false
}
func (p *parser) expect(text string) error {
	if p.cur().Text != text {
		return fmt.Errorf("%d:%d: expected %q, got %q", p.cur().Line, p.cur().Col, text, p.cur().Text)
	}
	p.next()
	return nil
}
func (p *parser) ident() (string, error) {
	if p.cur().Kind != lexer.Ident {
		return "", fmt.Errorf("%d:%d: expected identifier, got %q", p.cur().Line, p.cur().Col, p.cur().Text)
	}
	return p.next().Text, nil
}
func (p *parser) typ() (string, error) {
	name, err := p.ident()
	if err != nil {
		return "", err
	}
	if p.match("[") { // slice spelling []T is parsed by caller convention below; kept simple: T[] not supported yet
		return "", fmt.Errorf("array type syntax is reserved for a later RFC")
	}
	return name, nil
}
func (p *parser) function() (*ast.Function, error) {
	fn := &ast.Function{}
	if p.match("kernel") {
		fn.Kernel = true
	}
	if err := p.expect("fn"); err != nil {
		return nil, err
	}
	name, err := p.ident()
	if err != nil {
		return nil, err
	}
	fn.Name = name
	if err := p.expect("("); err != nil {
		return nil, err
	}
	if p.cur().Text != ")" {
		for {
			pname, err := p.ident()
			if err != nil {
				return nil, err
			}
			if err := p.expect(":"); err != nil {
				return nil, err
			}
			ptype, err := p.typ()
			if err != nil {
				return nil, err
			}
			fn.Params = append(fn.Params, ast.Param{Name: pname, Type: ptype})
			if !p.match(",") {
				break
			}
		}
	}
	if err := p.expect(")"); err != nil {
		return nil, err
	}
	fn.Return = "void"
	if p.cur().Kind == lexer.Ident {
		fn.Return, err = p.typ()
		if err != nil {
			return nil, err
		}
	}
	fn.Body, err = p.block()
	if err != nil {
		return nil, err
	}
	return fn, nil
}
func (p *parser) block() ([]ast.Stmt, error) {
	if err := p.expect("{"); err != nil {
		return nil, err
	}
	var out []ast.Stmt
	for p.cur().Text != "}" && !p.atEOF() {
		s, err := p.stmt()
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	if err := p.expect("}"); err != nil {
		return nil, err
	}
	return out, nil
}
func (p *parser) stmt() (ast.Stmt, error) {
	mut := p.match("var")
	if mut || p.match("let") {
		name, err := p.ident()
		if err != nil {
			return nil, err
		}
		typ := ""
		if p.match(":") {
			typ, err = p.typ()
			if err != nil {
				return nil, err
			}
		}
		if err := p.expect("="); err != nil {
			return nil, err
		}
		v, err := p.expr()
		if err != nil {
			return nil, err
		}
		if err := p.expect(";"); err != nil {
			return nil, err
		}
		return &ast.Let{Name: name, Type: typ, Mutable: mut, Value: v}, nil
	}
	if p.match("return") {
		if p.match(";") {
			return &ast.Return{}, nil
		}
		v, err := p.expr()
		if err != nil {
			return nil, err
		}
		if err := p.expect(";"); err != nil {
			return nil, err
		}
		return &ast.Return{Value: v}, nil
	}
	if p.match("if") {
		cond, err := p.expr()
		if err != nil {
			return nil, err
		}
		then, err := p.block()
		if err != nil {
			return nil, err
		}
		var els []ast.Stmt
		if p.match("else") {
			els, err = p.block()
			if err != nil {
				return nil, err
			}
		}
		return &ast.If{Cond: cond, Then: then, Else: els}, nil
	}
	if p.match("while") {
		cond, err := p.expr()
		if err != nil {
			return nil, err
		}
		body, err := p.block()
		if err != nil {
			return nil, err
		}
		return &ast.While{Cond: cond, Body: body}, nil
	}
	// assignment lookahead
	if p.cur().Kind == lexer.Ident && p.pos+1 < len(p.toks) && p.toks[p.pos+1].Text == "=" {
		name := p.next().Text
		p.next()
		v, err := p.expr()
		if err != nil {
			return nil, err
		}
		if err := p.expect(";"); err != nil {
			return nil, err
		}
		return &ast.Assign{Name: name, Value: v}, nil
	}
	v, err := p.expr()
	if err != nil {
		return nil, err
	}
	if err := p.expect(";"); err != nil {
		return nil, err
	}
	return &ast.ExprStmt{Value: v}, nil
}
func (p *parser) expr() (ast.Expr, error) { return p.binary(0) }

var prec = map[string]int{"||": 1, "&&": 2, "==": 3, "!=": 3, "<": 4, "<=": 4, ">": 4, ">=": 4, "+": 5, "-": 5, "*": 6, "/": 6, "%": 6}

func (p *parser) binary(min int) (ast.Expr, error) {
	left, err := p.unary()
	if err != nil {
		return nil, err
	}
	for {
		op := p.cur().Text
		pr, ok := prec[op]
		if !ok || pr < min {
			return left, nil
		}
		p.next()
		right, err := p.binary(pr + 1)
		if err != nil {
			return nil, err
		}
		left = &ast.Binary{Op: op, Left: left, Right: right}
	}
}
func (p *parser) unary() (ast.Expr, error) {
	if p.cur().Text == "-" || p.cur().Text == "!" {
		op := p.next().Text
		v, err := p.unary()
		if err != nil {
			return nil, err
		}
		return &ast.Unary{Op: op, Value: v}, nil
	}
	return p.primary()
}
func (p *parser) primary() (ast.Expr, error) {
	t := p.next()
	switch t.Kind {
	case lexer.Int:
		v, err := strconv.ParseInt(t.Text, 10, 64)
		if err != nil {
			return nil, err
		}
		return &ast.Int{Value: v}, nil
	case lexer.Float:
		v, err := strconv.ParseFloat(t.Text, 64)
		if err != nil {
			return nil, err
		}
		return &ast.Float{Value: v}, nil
	case lexer.String:
		return &ast.String{Value: t.Text}, nil
	case lexer.Keyword:
		if t.Text == "true" {
			return &ast.Bool{Value: true}, nil
		}
		if t.Text == "false" {
			return &ast.Bool{Value: false}, nil
		}
	case lexer.Ident:
		if p.match("(") {
			var args []ast.Expr
			if p.cur().Text != ")" {
				for {
					a, err := p.expr()
					if err != nil {
						return nil, err
					}
					args = append(args, a)
					if !p.match(",") {
						break
					}
				}
			}
			if err := p.expect(")"); err != nil {
				return nil, err
			}
			return &ast.Call{Name: t.Text, Args: args}, nil
		}
		return &ast.Name{Value: t.Text}, nil
	case lexer.Symbol:
		if t.Text == "(" {
			v, err := p.expr()
			if err != nil {
				return nil, err
			}
			if err := p.expect(")"); err != nil {
				return nil, err
			}
			return v, nil
		}
	}
	return nil, fmt.Errorf("%d:%d: unexpected %q", t.Line, t.Col, t.Text)
}
