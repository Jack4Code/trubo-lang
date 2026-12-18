package lexer

import (
	"testing"

	"trubo-lang/internal/token"
)

func TestNextMain(t *testing.T) {
	src := `fn main() -> int {
	print(42); return 0;
}`
	want := []struct {
		kind token.Kind
		text string
	}{
		{token.FN, "fn"},
		{token.IDENT, "main"},
		{token.LPAREN, "("},
		{token.RPAREN, ")"},
		{token.ARROW, "->"},
		{token.INT_TYPE, "int"},
		{token.LBRACE, "{"},
		{token.IDENT, "print"},
		{token.LPAREN, "("},
		{token.INT, "42"},
		{token.RPAREN, ")"},
		{token.SEMICOLON, ";"},
		{token.RETURN, "return"},
		{token.INT, "0"},
		{token.SEMICOLON, ";"},
		{token.RBRACE, "}"},
		{token.EOF, ""},
	}

	l := New(src)
	for i, w := range want {
		got := l.Next()
		if got.Kind != w.kind || got.Text != w.text {
			t.Fatalf("token %d: got %v %q, want %v %q", i, got.Kind, got.Text, w.kind, w.text)
		}
	}
}

func TestPos(t *testing.T) {
	src := "a\n  b"
	l := New(src)
	token := l.Next()
	token = l.Next()
	pos := token.Pos
	if pos.Line != 2 {
		t.Fatalf("pos.Line != 2")
	}
	if pos.Col != 3 {
		t.Fatalf("pos.Col != 3")
	}
}

func TestIllegal(t *testing.T) {
	l := New("x @ 1")
	l.Next() // skip x
	tok := l.Next()
	want := token.Pos{Line: 1, Col: 3}
	if tok.Kind != token.ILLEGAL || tok.Text != "@" || tok.Pos != want {
		t.Fatalf("got %v %q at %v, want ILLEGAL \"@\" at %v", tok.Kind, tok.Text, tok.Pos, want)
	}
}
