package parser

import (
	ast "shivamkedia17/golox/Lox/AST"
	scanner "shivamkedia17/golox/Lox/Scanner"
)

type Parser struct {
	Tokens  []scanner.Token
	current int
}

func NewParser(tokens []scanner.Token) Parser {
	return Parser{
		Tokens:  tokens,
		current: 0,
	}
}

func (p *Parser) expression() ast.Expr {
	return p.equality()
}

// grammar rules
// equality -> comparison ( ( "!=" | "==" ) comparison )*
func (p *Parser) equality() ast.Expr {
	var expr ast.Expr = p.comparison()

	for p.match(scanner.BANG_EQUAL, scanner.EQUAL_EQUAL) {
		operator := p.lookback() // yields the "!=" or "=="
		right := p.comparison()
		expr = ast.BinaryExpr{
			Left:     expr,
			Operator: operator,
			Right:    right,
		}
	}

	return expr
}

func (p *Parser) comparison() ast.Expr {
	var expr ast.Expr = p.term()

	for p.match(scanner.LESS, scanner.LESS_EQUAL, scanner.GREATER, scanner.GREATER_EQUAL) {
		operator := p.lookback()
		right := p.term()
		expr = ast.BinaryExpr{
			Left:     expr,
			Operator: operator,
			Right:    right,
		}
	}
	return expr
}

func (p *Parser) term() ast.Expr {
	var expr ast.Expr = p.factor()

	for p.match(scanner.PLUS, scanner.MINUS) {
		operator := p.lookback() // yields the "!=" or "=="
		right := p.factor()
		expr = ast.BinaryExpr{
			Left:     expr,
			Operator: operator,
			Right:    right,
		}
	}

	return expr
}

func (p *Parser) factor() ast.Expr {
	var expr ast.Expr = p.unary()

	for p.match(scanner.STAR, scanner.SLASH) {
		operator := p.lookback() // yields the "!=" or "=="
		right := p.unary()
		expr = ast.BinaryExpr{
			Left:     expr,
			Operator: operator,
			Right:    right,
		}
	}

	return expr
}

func (p *Parser) unary() ast.Expr {
	if p.match(scanner.BANG, scanner.MINUS) {
		operator := p.lookback()
		right := p.unary() // kabhi na kabhi toh primary hoga hi (base case of recursion)
		return ast.UnaryExpr{
			Operator: operator,
			Right:    right,
		}
	}
	return p.primary()
}

func (p *Parser) primary() ast.Expr {
	if p.match(scanner.NIL) {
		return ast.LiteralExpr{Value: nil}
	}
	if p.match(scanner.TRUE) {
		return ast.LiteralExpr{Value: true}
	}
	if p.match(scanner.FALSE) {
		return ast.LiteralExpr{Value: false}
	}

	if p.match(scanner.NUMBER, scanner.STRING) {
		return ast.LiteralExpr{Value: p.lookback().GetLiteral()}
	}

	if p.match(scanner.LEFT_PAREN) {
		expr := p.expression()

		// TODO: match the right paren or throw a syntax error

		return ast.GroupingExpr{
			Expression: expr,
		}
	}

	var expr ast.Expr
	return expr
}
