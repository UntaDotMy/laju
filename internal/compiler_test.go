package internal_test

import (
	"strings"
	"testing"

	"github.com/UntaDotMy/laju/internal/checker"
	"github.com/UntaDotMy/laju/internal/codegen"
	"github.com/UntaDotMy/laju/internal/interp"
	"github.com/UntaDotMy/laju/internal/lexer"
	"github.com/UntaDotMy/laju/internal/parser"
)

func compile(t *testing.T, src string) (string, int64) {
	t.Helper()
	toks, err := lexer.Lex(src)
	if err != nil {
		t.Fatal(err)
	}
	prog, err := parser.Parse(toks)
	if err != nil {
		t.Fatal(err)
	}
	if err := checker.Check(prog); err != nil {
		t.Fatal(err)
	}
	ir, err := codegen.EmitLLVM(prog)
	if err != nil {
		t.Fatal(err)
	}
	v, err := interp.Run(prog)
	if err != nil {
		t.Fatal(err)
	}
	return ir, v.I
}

func TestFibFrontendAndLLVM(t *testing.T) {
	ir, got := compile(t, "fn fib(n: i32) i32 { if n < 2 { return n; } return fib(n - 1) + fib(n - 2); } fn main() i32 { return fib(10); }")
	if got != 55 {
		t.Fatalf("got %d", got)
	}
	if !strings.Contains(ir, "define i32 @fib") || !strings.Contains(ir, "call i32 @fib") {
		t.Fatalf("bad IR:\n%s", ir)
	}
}
func TestVarWhile(t *testing.T) {
	_, got := compile(t, "fn main() i32 { var x: i32 = 0; while x < 5 { x = x + 1; } return x; }")
	if got != 5 {
		t.Fatalf("got %d", got)
	}
}
func TestTypeError(t *testing.T) {
	toks, _ := lexer.Lex("fn main() i32 { let x: bool = 1; return 0; }")
	prog, err := parser.Parse(toks)
	if err != nil {
		t.Fatal(err)
	}
	if checker.Check(prog) == nil {
		t.Fatal("expected type error")
	}
}
func TestImmutableAssignment(t *testing.T) {
	toks, _ := lexer.Lex("fn main() i32 { let x: i32 = 1; x = 2; return x; }")
	prog, err := parser.Parse(toks)
	if err != nil {
		t.Fatal(err)
	}
	if checker.Check(prog) == nil {
		t.Fatal("expected immutable error")
	}
}
