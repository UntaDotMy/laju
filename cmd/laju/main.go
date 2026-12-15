package main

import (
	"fmt"
	"github.com/UntaDotMy/laju/internal/checker"
	"github.com/UntaDotMy/laju/internal/codegen"
	"github.com/UntaDotMy/laju/internal/interp"
	"github.com/UntaDotMy/laju/internal/lexer"
	"github.com/UntaDotMy/laju/internal/parser"
	"os"
)

const version = "0.0.1-prototype"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "version", "--version", "-v":
		fmt.Println("laju", version)
	case "check", "tokens", "ast", "run", "emit-llvm":
		if len(os.Args) != 3 {
			usage()
			os.Exit(2)
		}
		if err := run(os.Args[1], os.Args[2]); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	default:
		usage()
		os.Exit(2)
	}
}
func usage() {
	fmt.Fprintln(os.Stderr, "usage: laju <check|tokens|ast|run|emit-llvm> file.laju | laju version")
}
func run(cmd, path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	toks, err := lexer.Lex(string(b))
	if err != nil {
		return err
	}
	if cmd == "tokens" {
		for _, t := range toks {
			fmt.Printf("%d:%d %-8s %q\n", t.Line, t.Col, t.Kind, t.Text)
		}
		return nil
	}
	prog, err := parser.Parse(toks)
	if err != nil {
		return err
	}
	if cmd == "ast" {
		for _, f := range prog.Functions {
			fmt.Printf("fn %s params=%d return=%s kernel=%v body=%d\n", f.Name, len(f.Params), f.Return, f.Kernel, len(f.Body))
		}
		return nil
	}
	if err := checker.Check(prog); err != nil {
		return err
	}
	if cmd == "emit-llvm" {
		ir, err := codegen.EmitLLVM(prog)
		if err != nil {
			return err
		}
		fmt.Print(ir)
		return nil
	}
	if cmd == "check" {
		fmt.Println("ok", path)
		return nil
	}
	v, err := interp.Run(prog)
	if err != nil {
		return err
	}
	if v.Kind == "i32" || v.Kind == "i64" {
		fmt.Println(v.I)
	} else if v.Kind == "f64" {
		fmt.Println(v.F)
	} else if v.Kind == "bool" {
		fmt.Println(v.B)
	}
	return nil
}
