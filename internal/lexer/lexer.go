package lexer

import "trubo-lang/internal/token"

type Lexer struct {
	src  string
	off  int // index of the next unread byte
	line int // 1-based
	col  int // 1-based
}

func New(src string) *Lexer {
	return &Lexer{src: src, line: 1, col: 1}
}

// Next returns the next token. At the end of input it returns EOF,
// and keeps returning EOF if called again.
func (l *Lexer) Next() token.Token {
	l.skipSpaceAndComments()

	start := l.off
	pos := token.Pos{Line: l.line, Col: l.col}

	if l.off >= len(l.src) {
		return token.Token{Kind: token.EOF, Pos: pos}
	}

	c := l.advance()

	switch {
	// A word: read the rest of it, then ask if it's a keyword.
	case isLetter(c):
		for isLetter(l.peek()) || isDigit(l.peek()) {
			l.advance()
		}
		text := l.src[start:l.off]
		return token.Token{Kind: token.LookupIdent(text), Text: text, Pos: pos}

	// A number: digits only.
	case isDigit(c):
		for isDigit(l.peek()) {
			l.advance()
		}
		return l.make(token.INT, start, pos)

	// Single-character tokens.
	case c == '+':
		return l.make(token.PLUS, start, pos)
	case c == '*':
		return l.make(token.STAR, start, pos)
	case c == '/':
		return l.make(token.SLASH, start, pos)
	case c == '%':
		return l.make(token.PERCENT, start, pos)
	case c == '(':
		return l.make(token.LPAREN, start, pos)
	case c == ')':
		return l.make(token.RPAREN, start, pos)
	case c == '{':
		return l.make(token.LBRACE, start, pos)
	case c == '}':
		return l.make(token.RBRACE, start, pos)
	case c == '[':
		return l.make(token.LBRACKET, start, pos)
	case c == ']':
		return l.make(token.RBRACKET, start, pos)
	case c == ',':
		return l.make(token.COMMA, start, pos)
	case c == ';':
		return l.make(token.SEMICOLON, start, pos)
	case c == ':':
		return l.make(token.COLON, start, pos)

	// One or two characters: peek at the next one to decide.
	case c == '-':
		return l.either('>', token.ARROW, token.MINUS, start, pos)
	case c == '=':
		return l.either('=', token.EQ, token.ASSIGN, start, pos)
	case c == '!':
		return l.either('=', token.NOT_EQ, token.BANG, start, pos)
	case c == '<':
		return l.either('=', token.LE, token.LT, start, pos)
	case c == '>':
		return l.either('=', token.GE, token.GT, start, pos)

	// Only valid doubled: a lone & or | is illegal.
	case c == '&':
		return l.either('&', token.AND, token.ILLEGAL, start, pos)
	case c == '|':
		return l.either('|', token.OR, token.ILLEGAL, start, pos)
	}

	// Nothing matched: an illegal character.
	return l.make(token.ILLEGAL, start, pos)
}

// either consumes the next byte and returns two if it equals next;
// otherwise it returns one. This is "maximal munch".
func (l *Lexer) either(next byte, two, one token.Kind, start int, pos token.Pos) token.Token {
	if l.peek() == next {
		l.advance()
		return l.make(two, start, pos)
	}
	return l.make(one, start, pos)
}

// skipSpaceAndComments skips whitespace and // comments, in any mix.
func (l *Lexer) skipSpaceAndComments() {
	for l.off < len(l.src) {
		c := l.peek()
		switch {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			l.advance()
		case c == '/' && l.peekAt(1) == '/':
			for l.off < len(l.src) && l.peek() != '\n' {
				l.advance()
			}
		default:
			return
		}
	}
}

// peek returns the next byte without consuming it, or 0 at the end.
func (l *Lexer) peek() byte { return l.peekAt(0) }

// peekAt looks n bytes past the next one, or returns 0 past the end.
func (l *Lexer) peekAt(n int) byte {
	if l.off+n >= len(l.src) {
		return 0
	}
	return l.src[l.off+n]
}

// advance consumes one byte and keeps line/col up to date.
func (l *Lexer) advance() byte {
	c := l.src[l.off]
	l.off++
	if c == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	return c
}

// make builds a token whose text is everything consumed since start.
func (l *Lexer) make(k token.Kind, start int, pos token.Pos) token.Token {
	return token.Token{Kind: k, Text: l.src[start:l.off], Pos: pos}
}

func isLetter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_' }
func isDigit(c byte) bool  { return c >= '0' && c <= '9' }
