package internal

type TokenCategory int

const (
	CategorySpecial TokenCategory = iota
	CategoryIdentifier
	CategoryOperator
	CategoryDelimiter
	CategoryLogical
)

type TokenType struct {
	Category TokenCategory
	Value    string
}

func (t TokenType) String() string {
	return t.Value
}

var (
	EOF     = TokenType{CategorySpecial, "EOF"}
	ILLEGAL = TokenType{CategorySpecial, "ILLEGAL"}

	IDENT  = TokenType{CategoryIdentifier, "IDENT"}
	NUMBER = TokenType{CategoryIdentifier, "NUMBER"}

	COLON    = TokenType{CategoryDelimiter, ":"}
	COMMA    = TokenType{CategoryDelimiter, ","}
	LPAREN   = TokenType{CategoryDelimiter, "("}
	RPAREN   = TokenType{CategoryDelimiter, ")"}
	LBRACKET = TokenType{CategoryDelimiter, "["}
	RBRACKET = TokenType{CategoryDelimiter, "]"}
	PIPE     = TokenType{CategoryDelimiter, "|"}

	AND = TokenType{CategoryLogical, "and"}
	OR  = TokenType{CategoryLogical, "or"}

	EQ      = TokenType{CategoryOperator, "eq"}
	NEQ     = TokenType{CategoryOperator, "neq"}
	GTE     = TokenType{CategoryOperator, "gte"}
	LTE     = TokenType{CategoryOperator, "lte"}
	LIKE    = TokenType{CategoryOperator, "ilike"}
	IN      = TokenType{CategoryOperator, "in"}
	BETWEEN = TokenType{CategoryOperator, "btwn"}
	IS      = TokenType{CategoryOperator, "is"}
	ISNT    = TokenType{CategoryOperator, "isnt"}
)

type Token struct {
	Type    TokenType
	Literal string
	Line    int
	Column  int
}