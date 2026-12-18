package token

import "testing"

func TestLookupIdent(t *testing.T) {
	tests := []struct {
		input string
		want  Kind
	}{
		{"fn", FN},
		{"var", VAR},
		{"if", IF},
		{"else", ELSE},
		{"while", WHILE},
		{"return", RETURN},
		{"defer", DEFER},
		{"true", TRUE},
		{"false", FALSE},
		{"nil", NIL},
		{"alloc", ALLOC},
		{"int", INT_TYPE},
		{"bool", BOOL},

		// Identifiers that are not keywords should return IDENT.
		{"foobar", IDENT},
	}

	for _, tt := range tests {
		got := LookupIdent(tt.input)
		if got != tt.want {
			t.Errorf("LookupIdent(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}
