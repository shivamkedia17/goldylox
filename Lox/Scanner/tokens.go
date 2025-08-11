package scanner

import "fmt"

type tokenType uint8

const (
	UNRECOGNIZED tokenType = iota
	TRUE
	FALSE
	//
	AND
	OR
	IF
	ELSE
	FOR
	WHILE
	//
	RETURN
	PRINT
	// math
	PLUS
	MINUS
	STAR
	SLASH
	//
	COMMA
	DOT
	SEMICOLON
	QUOTE
	//
	LEFT_PAREN
	RIGHT_PAREN
	LEFT_BRACE
	RIGHT_BRACE
	//
	BANG
	EQUAL
	GREATER
	LESS
	BANG_EQUAL
	EQUAL_EQUAL
	GREATER_EQUAL
	LESS_EQUAL
	//
	IDENTIFIER
	NUMBER
	//
	STRING
	VAR
	FUN
	CLASS
	//
	THIS
	SUPER
	//
	EOF
)

var reservedWords map[string]tokenType = map[string]tokenType{
	"true":   TRUE,
	"false":  FALSE,
	"and":    AND,
	"or":     OR,
	"if":     IF,
	"else":   ELSE,
	"for":    FOR,
	"while":  WHILE,
	"return": RETURN,
	"print":  PRINT,
	"string": STRING,
	"var":    VAR,
	"fun":    FUN,
	"class":  CLASS,
	"this":   THIS,
	"super":  SUPER,
}

var stringTokenType map[string]tokenType = make(map[string]tokenType)
var tokenTypeString map[tokenType]string = map[tokenType]string{
	TRUE:          "true",
	FALSE:         "false",
	AND:           "and",
	OR:            "or",
	IF:            "if",
	ELSE:          "else",
	FOR:           "for",
	WHILE:         "while",
	RETURN:        "return",
	PRINT:         "print",
	PLUS:          "+",
	MINUS:         "-",
	STAR:          "*",
	SLASH:         "/", // be careful with "//" for comments
	COMMA:         ",",
	DOT:           ".",
	QUOTE:         `"`,
	SEMICOLON:     ";",
	LEFT_PAREN:    "(",
	RIGHT_PAREN:   ")",
	LEFT_BRACE:    "{",
	RIGHT_BRACE:   "}",
	BANG:          "!",
	EQUAL:         "=",
	GREATER:       ">",
	LESS:          "<",
	BANG_EQUAL:    "!=",
	EQUAL_EQUAL:   "==",
	GREATER_EQUAL: ">=",
	LESS_EQUAL:    "<=",
	IDENTIFIER:    "IDENTIFIER",
	NUMBER:        "NUMBER",
	STRING:        "string",
	VAR:           "var",
	FUN:           "fun",
	CLASS:         "class",
	THIS:          "this",
	SUPER:         "super",
	EOF:           "EOF",
}

func init() {
	for k, v := range tokenTypeString {
		stringTokenType[v] = k
	}
}

func (t tokenType) String() string {
	return tokenTypeString[t]
}

type Token struct {
	tokenType tokenType
	lexeme    string
	literal   any
	line      uint
}

func NewToken(tokenType tokenType, lexeme string, literal any, line uint) Token {
	return Token{
		tokenType: tokenType,
		lexeme:    lexeme,
		literal:   literal,
		line:      line,
	}
}

func (token Token) String() string {
	lexeme := token.lexeme
	if token.lexeme == "" {
		lexeme = `""`
	}

	switch t := token.literal.(type) {
	case string, float64:
		return fmt.Sprintf("%v %v %v", token.tokenType, lexeme, token.literal)
	default:
		return fmt.Sprintf("%v %v %T", token.tokenType, lexeme, t)
	}
}
