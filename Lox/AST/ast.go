package ast

import scanner "shivamkedia17/golox/Lox/Scanner"

type Expr interface {
}

type BinaryExpr struct {
	Left     Expr
	Operator scanner.Token
	Right    Expr
}

type GroupingExpr struct {
	Expression Expr
}

type LiteralExpr struct {
	Value any // any "literal" value supported by the language, i.e, int, float, string, etc
}

type UnaryExpr struct {
	Operator scanner.Token
	Right    Expr
}

// TODO: use go generate to fill in the templates
// Optionally see if an Expression Visitor is required to add methods to the structs
