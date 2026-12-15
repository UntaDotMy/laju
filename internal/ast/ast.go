package ast

type Program struct{ Functions []*Function }
type Function struct {
	Name   string
	Params []Param
	Return string
	Body   []Stmt
	Kernel bool
}
type Param struct{ Name, Type string }
type Stmt interface{ stmt() }
type Let struct {
	Name, Type string
	Mutable    bool
	Value      Expr
}
type Assign struct {
	Name  string
	Value Expr
}
type Return struct{ Value Expr }
type If struct {
	Cond       Expr
	Then, Else []Stmt
}
type While struct {
	Cond Expr
	Body []Stmt
}
type ExprStmt struct{ Value Expr }

func (*Let) stmt()      {}
func (*Assign) stmt()   {}
func (*Return) stmt()   {}
func (*If) stmt()       {}
func (*While) stmt()    {}
func (*ExprStmt) stmt() {}

type Expr interface{ expr() }
type Int struct{ Value int64 }
type Float struct{ Value float64 }
type Bool struct{ Value bool }
type String struct{ Value string }
type Name struct{ Value string }
type Unary struct {
	Op    string
	Value Expr
}
type Binary struct {
	Op          string
	Left, Right Expr
}
type Call struct {
	Name string
	Args []Expr
}

func (*Int) expr()    {}
func (*Float) expr()  {}
func (*Bool) expr()   {}
func (*String) expr() {}
func (*Name) expr()   {}
func (*Unary) expr()  {}
func (*Binary) expr() {}
func (*Call) expr()   {}
