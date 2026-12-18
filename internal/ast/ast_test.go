package ast

import (
	"testing"

	"trubo-lang/internal/token"
)

func lit(v int64) *IntLit   { return &IntLit{Value: v} }
func id(name string) *Ident { return &Ident{Name: name} }

func TestPrint(t *testing.T) {
	tests := []struct {
		expr Expr
		want string
	}{
		{lit(42), "42"},
		{&Binary{Op: token.PLUS, X: lit(1), Y: lit(1)}, "(+ 1 1)"},
		{&Binary{Op: token.PLUS, X: lit(1), Y: &Binary{Op: token.STAR, X: lit(2), Y: lit(3)}}, "(+ 1 (* 2 3))"},
		{&Binary{Op: token.STAR, X: &Binary{Op: token.PLUS, X: lit(1), Y: lit(2)}, Y: lit(3)}, "(* (+ 1 2) 3)"},
		{&Unary{Op: token.BANG, X: &Ident{Name: "x"}}, "(! x)"},
		{&Unary{Op: token.MINUS, X: &Unary{Op: token.MINUS, X: &Ident{Name: "x"}}}, "(- (- x))"},
		{&BoolLit{Value: true}, "true"},
		{&BoolLit{Value: false}, "false"},
		{&NilLit{}, "nil"},
		{&Call{Fn: id("f")}, "(call f)"},
		{&Call{Fn: id("sum"), Args: []Expr{id("xs"), lit(3)}}, "(call sum xs 3)"},
	}
	for _, tt := range tests {
		if got := Print(tt.expr); got != tt.want {
			t.Errorf("Print() = %q, want %q", got, tt.want)
		}
	}
}
