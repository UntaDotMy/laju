// Package interp is a correctness oracle for the prototype frontend.
// It is not the native backend and must never be marketed as one.
package interp

import (
	"fmt"
	"github.com/UntaDotMy/laju/internal/ast"
)

type Value struct {
	Kind string
	I    int64
	F    float64
	B    bool
	S    string
}
type env struct {
	vars   map[string]Value
	parent *env
}

func (e *env) get(n string) (Value, bool) {
	for x := e; x != nil; x = x.parent {
		if v, ok := x.vars[n]; ok {
			return v, true
		}
	}
	return Value{}, false
}
func (e *env) set(n string, v Value) bool {
	for x := e; x != nil; x = x.parent {
		if _, ok := x.vars[n]; ok {
			x.vars[n] = v
			return true
		}
	}
	return false
}

type ret struct {
	v   Value
	has bool
}

func Run(prog *ast.Program) (Value, error) {
	funcs := map[string]*ast.Function{}
	for _, f := range prog.Functions {
		funcs[f.Name] = f
	}
	main, ok := funcs["main"]
	if !ok {
		return Value{}, fmt.Errorf("missing fn main")
	}
	return call(main, nil, funcs)
}
func call(fn *ast.Function, args []Value, funcs map[string]*ast.Function) (Value, error) {
	e := &env{vars: map[string]Value{}}
	for i, p := range fn.Params {
		e.vars[p.Name] = args[i]
	}
	r, err := block(fn.Body, e, funcs)
	if err != nil {
		return Value{}, err
	}
	if r.has {
		return r.v, nil
	}
	return Value{Kind: "void"}, nil
}
func block(body []ast.Stmt, e *env, funcs map[string]*ast.Function) (ret, error) {
	for _, s := range body {
		switch s := s.(type) {
		case *ast.Let:
			v, err := eval(s.Value, e, funcs)
			if err != nil {
				return ret{}, err
			}
			e.vars[s.Name] = v
		case *ast.Assign:
			v, err := eval(s.Value, e, funcs)
			if err != nil {
				return ret{}, err
			}
			if !e.set(s.Name, v) {
				return ret{}, fmt.Errorf("unknown %s", s.Name)
			}
		case *ast.Return:
			if s.Value == nil {
				return ret{has: true, v: Value{Kind: "void"}}, nil
			}
			v, err := eval(s.Value, e, funcs)
			return ret{v, true}, err
		case *ast.If:
			c, err := eval(s.Cond, e, funcs)
			if err != nil {
				return ret{}, err
			}
			b := s.Else
			if c.B {
				b = s.Then
			}
			r, err := block(b, &env{vars: map[string]Value{}, parent: e}, funcs)
			if err != nil || r.has {
				return r, err
			}
		case *ast.While:
			for {
				c, err := eval(s.Cond, e, funcs)
				if err != nil {
					return ret{}, err
				}
				if !c.B {
					break
				}
				r, err := block(s.Body, &env{vars: map[string]Value{}, parent: e}, funcs)
				if err != nil || r.has {
					return r, err
				}
			}
		case *ast.ExprStmt:
			if _, err := eval(s.Value, e, funcs); err != nil {
				return ret{}, err
			}
		}
	}
	return ret{}, nil
}
func eval(x ast.Expr, e *env, funcs map[string]*ast.Function) (Value, error) {
	switch x := x.(type) {
	case *ast.Int:
		return Value{Kind: "i32", I: x.Value}, nil
	case *ast.Float:
		return Value{Kind: "f64", F: x.Value}, nil
	case *ast.Bool:
		return Value{Kind: "bool", B: x.Value}, nil
	case *ast.String:
		return Value{Kind: "str", S: x.Value}, nil
	case *ast.Name:
		v, ok := e.get(x.Value)
		if !ok {
			return Value{}, fmt.Errorf("unknown %s", x.Value)
		}
		return v, nil
	case *ast.Unary:
		v, err := eval(x.Value, e, funcs)
		if err != nil {
			return v, err
		}
		if x.Op == "!" {
			v.B = !v.B
		} else if v.Kind == "f64" {
			v.F = -v.F
		} else {
			v.I = -v.I
		}
		return v, nil
	case *ast.Call:
		var args []Value
		for _, a := range x.Args {
			v, err := eval(a, e, funcs)
			if err != nil {
				return v, err
			}
			args = append(args, v)
		}
		if x.Name == "print" {
			fmt.Print(args[0].S)
			return Value{Kind: "void"}, nil
		}
		if x.Name == "println" {
			fmt.Println(args[0].S)
			return Value{Kind: "void"}, nil
		}
		fn, ok := funcs[x.Name]
		if !ok {
			return Value{}, fmt.Errorf("unknown function %s", x.Name)
		}
		return call(fn, args, funcs)
	case *ast.Binary:
		l, err := eval(x.Left, e, funcs)
		if err != nil {
			return l, err
		}
		r, err := eval(x.Right, e, funcs)
		if err != nil {
			return r, err
		}
		if l.Kind == "f64" {
			switch x.Op {
			case "+":
				return Value{Kind: "f64", F: l.F + r.F}, nil
			case "-":
				return Value{Kind: "f64", F: l.F - r.F}, nil
			case "*":
				return Value{Kind: "f64", F: l.F * r.F}, nil
			case "/":
				return Value{Kind: "f64", F: l.F / r.F}, nil
			case "<":
				return Value{Kind: "bool", B: l.F < r.F}, nil
			case "<=":
				return Value{Kind: "bool", B: l.F <= r.F}, nil
			case ">":
				return Value{Kind: "bool", B: l.F > r.F}, nil
			case ">=":
				return Value{Kind: "bool", B: l.F >= r.F}, nil
			case "==":
				return Value{Kind: "bool", B: l.F == r.F}, nil
			case "!=":
				return Value{Kind: "bool", B: l.F != r.F}, nil
			}
		}
		switch x.Op {
		case "+":
			return Value{Kind: l.Kind, I: l.I + r.I}, nil
		case "-":
			return Value{Kind: l.Kind, I: l.I - r.I}, nil
		case "*":
			return Value{Kind: l.Kind, I: l.I * r.I}, nil
		case "/":
			if r.I == 0 {
				return Value{}, fmt.Errorf("division by zero")
			}
			return Value{Kind: l.Kind, I: l.I / r.I}, nil
		case "%":
			if r.I == 0 {
				return Value{}, fmt.Errorf("division by zero")
			}
			return Value{Kind: l.Kind, I: l.I % r.I}, nil
		case "<":
			return Value{Kind: "bool", B: l.I < r.I}, nil
		case "<=":
			return Value{Kind: "bool", B: l.I <= r.I}, nil
		case ">":
			return Value{Kind: "bool", B: l.I > r.I}, nil
		case ">=":
			return Value{Kind: "bool", B: l.I >= r.I}, nil
		case "==":
			return Value{Kind: "bool", B: l.I == r.I && l.B == r.B}, nil
		case "!=":
			return Value{Kind: "bool", B: l.I != r.I || l.B != r.B}, nil
		case "&&":
			return Value{Kind: "bool", B: l.B && r.B}, nil
		case "||":
			return Value{Kind: "bool", B: l.B || r.B}, nil
		}
	}
	return Value{}, fmt.Errorf("unsupported expression")
}
