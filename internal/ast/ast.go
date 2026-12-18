package ast

import (
	"fmt"
	"strconv"
	"trubo-lang/internal/token"
)

type Node interface{ Pos() token.Pos }

// Things that produces a value: 1, x, a + b, f(x), p[i].
type Expr interface {
	Node
	exprNode()
}

// Things that do things: var, if, while, return
type Stmt interface {
	Node
	stmtNode()
}

// IntLit is an integer written directly in the source
type IntLit struct {
	At    token.Pos
	Value int64
}

func (n *IntLit) Pos() token.Pos { return n.At }
func (*IntLit) exprNode()        {}

// Essentially operations.. a + b, a < b, a && b.. that kind of stuff
type Binary struct {
	At   token.Pos
	Op   token.Kind
	X, Y Expr
}

func (n *Binary) Pos() token.Pos { return n.At }
func (*Binary) exprNode()        {}

// BoolLit is true or false written directly in the source.
type BoolLit struct {
	At    token.Pos
	Value bool
}

func (n *BoolLit) Pos() token.Pos { return n.At }
func (*BoolLit) exprNode()        {}

// NilLit represents nil, which is only ever one thing: nil. So only need
// to store the pos
type NilLit struct {
	At token.Pos
}

func (n *NilLit) Pos() token.Pos { return n.At }
func (*NilLit) exprNode()        {}

// Things like variable names or function names
type Ident struct {
	At   token.Pos
	Name string
}

func (n *Ident) Pos() token.Pos { return n.At }
func (*Ident) exprNode()        {}

type Unary struct {
	At token.Pos
	Op token.Kind
	X  Expr
}

func (n *Unary) Pos() token.Pos { return n.At }
func (*Unary) exprNode()        {}

// Print renders an expression tree as one line, Lisp style:
// 1 + 2 * 3 prints as (+ 1 (* 2 3)).
func Print(e Expr) string {
	switch n := e.(type) {
	case *IntLit:
		return strconv.FormatInt(n.Value, 10)
	case *Binary:
		return "(" + n.Op.String() + " " + Print(n.X) + " " + Print(n.Y) + ")"
	case *BoolLit:
		return strconv.FormatBool(n.Value)
	case *NilLit:
		return "nil"
	case *Ident:
		return n.Name
	case *Unary:
		return "(" + n.Op.String() + " " + Print(n.X) + ")"
	}
	return fmt.Sprintf("<unknown %T>", e)
}
