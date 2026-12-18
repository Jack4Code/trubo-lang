package token

type Kind int

const (
	ILLEGAL Kind = iota
	EOF

	// literals
	IDENT // main, total, xs
	INT   // 42

	// operators
	PLUS    // +
	MINUS   // -
	STAR    // *
	SLASH   // /
	PERCENT // %
	ASSIGN  // =
	EQ      // ==
	NOT_EQ  // !=
	LT      // <
	LE      // <=
	GT      // >
	GE      // >=
	BANG    // !
	AND     // &&
	OR      // ||

	// punctuation
	LPAREN    // (
	RPAREN    // )
	LBRACE    // {
	RBRACE    // }
	LBRACKET  // [
	RBRACKET  // ]
	COMMA     // ,
	SEMICOLON // ;
	COLON     // :
	ARROW     // ->

	// keywords
	FN
	VAR
	IF
	ELSE
	WHILE
	RETURN
	DEFER
	TRUE
	FALSE
	NIL
	ALLOC
	INT_TYPE // int
	BOOL
)

var names = [...]string{
	ILLEGAL: "ILLEGAL",
	EOF:     "EOF",

	IDENT: "IDENT",
	INT:   "INT",

	PLUS:    "+",
	MINUS:   "-",
	STAR:    "*",
	SLASH:   "/",
	PERCENT: "%",
	ASSIGN:  "=",
	EQ:      "==",
	NOT_EQ:  "!=",
	LT:      "<",
	LE:      "<=",
	GT:      ">",
	GE:      ">=",
	BANG:    "!",
	AND:     "&&",
	OR:      "||",

	LPAREN:    "(",
	RPAREN:    ")",
	LBRACE:    "{",
	RBRACE:    "}",
	LBRACKET:  "[",
	RBRACKET:  "]",
	COMMA:     ",",
	SEMICOLON: ";",
	COLON:     ":",
	ARROW:     "->",

	FN:       "fn",
	VAR:      "var",
	IF:       "if",
	ELSE:     "else",
	WHILE:    "while",
	RETURN:   "return",
	DEFER:    "defer",
	TRUE:     "true",
	FALSE:    "false",
	NIL:      "nil",
	ALLOC:    "alloc",
	INT_TYPE: "int",
	BOOL:     "bool",
}

func (k Kind) String() string {
	if k < 0 || int(k) >= len(names) {
		return "Kind(?)"
	}
	return names[k]
}

type Pos struct {
	Line int
	Col  int
}

type Token struct {
	Kind Kind
	Text string
	Pos  Pos
}

var keywords = make(map[string]Kind)

func init() {
	// keywords must stay contiguous, from FN to BOOL
	for kind := FN; kind <= BOOL; kind++ {
		keywords[kind.String()] = kind
	}
}

func LookupIdent(s string) Kind {
	if kind, exists := keywords[s]; exists {
		return kind
	}
	return IDENT
}
