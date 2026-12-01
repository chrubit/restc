package token

import "testing"

func TestKindString(t *testing.T) {
	tests := []struct {
		// kind is the value whose name is requested.
		kind Kind

		// want is the name that String must return.
		want string
	}{
		{ILLEGAL, "ILLEGAL"},
		{EOF, "EOF"},
		{NL, "NL"},
		{COMMENT, "COMMENT"},
		{WORD, "WORD"},
		{NUMBER, "NUMBER"},
		{STRING, "STRING"},
		{TYPE, "TYPE"},
		{COLON, "COLON"},
		{COMMA, "COMMA"},
		{LBRACE, "LBRACE"},
		{RBRACE, "RBRACE"},
		{LBRACK, "LBRACK"},
		{RBRACK, "RBRACK"},

		// A value outside the defined kinds must not panic.
		{Kind(200), "Kind(200)"},
	}
	for _, tt := range tests {
		if got := tt.kind.String(); got != tt.want {
			t.Errorf("Kind(%d).String() = %q, want %q", tt.kind, got, tt.want)
		}
	}
}
