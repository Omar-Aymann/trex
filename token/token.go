// @ omar = 234;
package token

type TokenType string

const (
	IDENTIFIER TokenType = "IDENTIFIER"
	OPERATOR   TokenType = "OPERATOR"
	AT         TokenType = "@"
	NUMBER     TokenType = "NUMBER"
	STRING     TokenType = "STRING"
	BOOLEAN    TokenType = "BOOLEAN"
)

type Token struct {
	Type  TokenType
	Value string
}
