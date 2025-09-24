package parser

import scanner "shivamkedia17/golox/Lox/Scanner"

// helper functions

func (p *Parser) match(types ...scanner.TokenType) bool {
	for ty := range types {
		if p.check(scanner.TokenType(ty)) {
			p.advance()
			return true
		}
	}
	return false
}

func (p *Parser) advance() {
	if !p.isAtEnd() {
		p.current++
	}
}

func (p *Parser) check(ty scanner.TokenType) bool {
	if !p.isAtEnd() {
		return (p.lookahead().GetType() == ty)
	}
	return false
}

func (p *Parser) isAtEnd() bool {
	return p.current >= len(p.Tokens)
}

func (p *Parser) lookahead() scanner.Token {
	return p.Tokens[p.current]
}

func (p *Parser) lookback() scanner.Token {
	return p.Tokens[p.current-1]
}
