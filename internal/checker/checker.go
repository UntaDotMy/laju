package checker

import (
	"fmt"
	"github.com/UntaDotMy/laju/internal/ast"
)

var builtinTypes = map[string]bool{"void": true, "bool": true, "i32": true, "i64": true, "u32": true, "u64": true, "f32": true, "f64": true, "str": true}

type sig struct {
	params []string
	ret    string
	kernel bool
}
type env struct {
	vars   map[string]string
	mut    map[string]bool
	parent *env
}

func (e *env) lookup(name string) (string, bool, bool) {
	for x := e; x != nil; x = x.parent {
		if t, ok := x.vars[name]; ok {
			return t, x.mut[name], true
		}
	}
	return "", false, false
}

func Check(prog *ast.Program) error {
	funcs := map[string]sig{"print": {[]string{"str"}, "void", false}, "println": {[]string{"str"}, "void", false}}
	for _, fn := range prog.Functions {
		if _, dup := funcs[fn.Name]; dup {
			return fmt.Errorf("duplicate function %q", fn.Name)
		}
		if !builtinTypes[fn.Return] {
			return fmt.Errorf("function %s: unknown return type %q", fn.Name, fn.Return)
		}
		s := sig{ret: fn.Return, kernel: fn.Kernel}
		for _, p := range fn.Params {
			if !builtinTypes[p.Type] {
				return fmt.Errorf("function %s: unknown type %q", fn.Name, p.Type)
			}
			s.params = append(s.params, p.Type)
		}
		funcs[fn.Name] = s
	}
	for _, fn := range prog.Functions {
		e := &env{vars: map[string]string{}, mut: map[string]bool{}}
		for _, p := range fn.Params {
			e.vars[p.Name] = p.Type
			e.mut[p.Name] = false
		}
		if err := checkBlock(fn.Body, e, funcs, fn); err != nil {
			return err
		}
	}
	return nil
}
func numeric(t string) bool {
	return t == "i32" || t == "i64" || t == "u32" || t == "u64" || t == "f32" || t == "f64"
}
func checkBlock(body []ast.Stmt, e *env, funcs map[string]sig, fn *ast.Function) error {
	for _, s := range body {
		switch s := s.(type) {
		case *ast.Let:
			t, err := exprType(s.Value, e, funcs)
			if err != nil {
				return err
			}
			if s.Type != "" && s.Type != t {
				return fmt.Errorf("let %s: declared %s, got %s", s.Name, s.Type, t)
			}
			e.vars[s.Name] = t
			e.mut[s.Name] = s.Mutable
		case *ast.Assign:
			t, mut, ok := e.lookup(s.Name)
			if !ok {
				return fmt.Errorf("unknown variable %q", s.Name)
			}
			if !mut {
				return fmt.Errorf("cannot assign to immutable %q; use var", s.Name)
			}
			vt, err := exprType(s.Value, e, funcs)
			if err != nil {
				return err
			}
			if vt != t {
				return fmt.Errorf("assign %s: expected %s, got %s", s.Name, t, vt)
			}
		case *ast.Return:
			if fn.Return == "void" {
				if s.Value != nil {
					return fmt.Errorf("function %s returns void", fn.Name)
				}
				continue
			}
			if s.Value == nil {
				return fmt.Errorf("function %s must return %s", fn.Name, fn.Return)
			}
			t, err := exprType(s.Value, e, funcs)
			if err != nil {
				return err
			}
			if t != fn.Return {
				return fmt.Errorf("function %s: return %s, got %s", fn.Name, fn.Return, t)
			}
		case *ast.If:
			t, err := exprType(s.Cond, e, funcs)
			if err != nil {
				return err
			}
			if t != "bool" {
				return fmt.Errorf("if condition must be bool, got %s", t)
			}
			if err := checkBlock(s.Then, &env{vars: map[string]string{}, mut: map[string]bool{}, parent: e}, funcs, fn); err != nil {
				return err
			}
			if err := checkBlock(s.Else, &env{vars: map[string]string{}, mut: map[string]bool{}, parent: e}, funcs, fn); err != nil {
				return err
			}
		case *ast.While:
			t, err := exprType(s.Cond, e, funcs)
			if err != nil {
				return err
			}
			if t != "bool" {
				return fmt.Errorf("while condition must be bool, got %s", t)
			}
			if err := checkBlock(s.Body, &env{vars: map[string]string{}, mut: map[string]bool{}, parent: e}, funcs, fn); err != nil {
				return err
			}
		case *ast.ExprStmt:
			if _, err := exprType(s.Value, e, funcs); err != nil {
				return err
			}
		}
	}
	return nil
}
func exprType(x ast.Expr, e *env, funcs map[string]sig) (string, error) {
	switch x := x.(type) {
	case *ast.Int:
		return "i32", nil
	case *ast.Float:
		return "f64", nil
	case *ast.Bool:
		return "bool", nil
	case *ast.String:
		return "str", nil
	case *ast.Name:
		t, _, ok := e.lookup(x.Value)
		if !ok {
			return "", fmt.Errorf("unknown variable %q", x.Value)
		}
		return t, nil
	case *ast.Unary:
		t, err := exprType(x.Value, e, funcs)
		if err != nil {
			return "", err
		}
		if x.Op == "!" {
			if t != "bool" {
				return "", fmt.Errorf("! requires bool, got %s", t)
			}
			return "bool", nil
		}
		if !numeric(t) {
			return "", fmt.Errorf("unary - requires number, got %s", t)
		}
		return t, nil
	case *ast.Binary:
		l, err := exprType(x.Left, e, funcs)
		if err != nil {
			return "", err
		}
		r, err := exprType(x.Right, e, funcs)
		if err != nil {
			return "", err
		}
		if x.Op == "&&" || x.Op == "||" {
			if l != "bool" || r != "bool" {
				return "", fmt.Errorf("%s requires bool operands", x.Op)
			}
			return "bool", nil
		}
		if l != r {
			return "", fmt.Errorf("type mismatch: %s %s %s", l, x.Op, r)
		}
		if x.Op == "==" || x.Op == "!=" || x.Op == "<" || x.Op == "<=" || x.Op == ">" || x.Op == ">=" {
			return "bool", nil
		}
		if !numeric(l) {
			return "", fmt.Errorf("%s requires numbers, got %s", x.Op, l)
		}
		return l, nil
	case *ast.Call:
		s, ok := funcs[x.Name]
		if !ok {
			return "", fmt.Errorf("unknown function %q", x.Name)
		}
		if len(x.Args) != len(s.params) {
			return "", fmt.Errorf("%s expects %d args, got %d", x.Name, len(s.params), len(x.Args))
		}
		for i, a := range x.Args {
			t, err := exprType(a, e, funcs)
			if err != nil {
				return "", err
			}
			if t != s.params[i] {
				return "", fmt.Errorf("%s arg %d: expected %s, got %s", x.Name, i+1, s.params[i], t)
			}
		}
		return s.ret, nil
	}
	return "", fmt.Errorf("unknown expression")
}
