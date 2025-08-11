package scanner

import (
	"fmt"
	"log"
	reporter "shivamkedia17/golox/Lox/Reporter"
	"unicode"
)

type Scanner struct {
	Source   []rune
	Tokens   []Token
	start    uint
	current  uint
	line     uint
	Reporter *reporter.ErrorReporter
}

func NewScanner(source string, reporter *reporter.ErrorReporter) *Scanner {
	return &Scanner{
		Source:   []rune(source),
		Tokens:   []Token{},
		start:    0,
		current:  0,
		line:     1,
		Reporter: reporter,
	}
}

func (s *Scanner) ScanTokens() []Token {
	// INV: Start: [], End: [Token1{}, Token2{}, ..., Token3{}, EOF]
	for !s.isAtEnd() {
		// Scan the next token and add it
		if token := s.scanToken(); token != nil {
			log.Println(*token)
			s.addToken(*token)
		}
	}

	// After all tokens are scanned, add an EOF
	s.addToken(NewToken(EOF, "", nil, s.line))
	return nil
}

func (s *Scanner) isAtEnd() bool {
	return (s.current >= uint(len(s.Source)))
}

func (s *Scanner) scanToken() *Token {
	nextChar := s.next()
	switch {

	case unicode.IsSpace(nextChar):
		if nextChar == '\n' {
			s.line++
		}
		s.start = s.current

	// for number literals - assume an identifier cannot start with a numeral
	case unicode.IsDigit(nextChar):
		// TODO check for valid numbers (including checking decimal points)
		// [0-9]+(.[0-9]+)
		for unicode.IsDigit(s.lookahead()) {
			s.advanceCurrent()
		}

		if s.lookahead() == '.' {
			s.advanceCurrent()

			for unicode.IsDigit(s.lookahead()) {
				s.advanceCurrent()
			}
		}

		lexeme := s.getLexeme()
		s.start = s.current
		return s.createTokenByType(NUMBER, lexeme)

	// for identifiers/reserved words
	case unicode.IsLetter(nextChar):

		// scan until the end of the current Word
		for unicode.IsLetter(s.lookahead()) || unicode.IsDigit(s.lookahead()) {
			s.advanceCurrent()
		}

		lexeme := s.getLexeme()
		lexemeTokenType := reservedWords[lexeme]

		s.start = s.current

		if lexemeTokenType != UNRECOGNIZED {
			return s.createTokenByType(lexemeTokenType, lexeme)
		} else {
			return s.createTokenByType(IDENTIFIER, lexeme)
		}

	default:
		nextTokenType := stringTokenType[string(nextChar)]

		if nextTokenType == UNRECOGNIZED {
			s.Reporter.Error(s.line, "Unrecognized Character.")
			s.start = s.current
			return nil
		}

		switch nextTokenType {

		// for comments
		case SLASH:
			lookahead := s.lookahead()

			if lookahead == '/' {
				s.advanceCurrent()
				for !s.isAtEnd() && s.lookahead() == '\n' {
					s.advanceCurrent()
				}
				s.start = s.current
			} else {
				s.start = s.current
				return s.createTokenByType(nextTokenType, nil)
			}

		// for !=, ==, >=, <=
		case BANG, EQUAL, GREATER, LESS:
			lookahead := s.lookahead()

			if lookahead == '=' {
				s.advanceCurrent()
				lexeme := s.getLexeme()
				tokenType := stringTokenType[lexeme]

				// tokenType guaranteed to be one of !=, ==, >=, <=

				s.start = s.current
				return s.createTokenByType(tokenType, nil)
			} else {
				s.start = s.current
				return s.createTokenByType(nextTokenType, nil)
			}

		// for strings
		case QUOTE:
			nextCharacter := s.lookahead()

			for nextCharacter != '"' {
				if nextCharacter == 0 { // indicates we've reached end of input
					s.Reporter.Error(s.line, "Unterminated string.")
					return nil
				}

				s.advanceCurrent()
				if nextCharacter == '\n' {
					s.line++
				}
				nextCharacter = s.lookahead()
			}

			s.advanceCurrent() // the moment we hit the closing quote, we have a string
			// assume the string is now over and closed

			lexeme := s.getLexeme()
			lexeme = lexeme[1 : len(lexeme)-1] // trim quotes from the string literal

			s.start = s.current
			return s.createTokenByType(STRING, lexeme)

		// by now only single character lexemes should remain
		default:
			s.start = s.current
			fmt.Println(nextTokenType)
			return s.createTokenByType(nextTokenType, nil)
		}

	}
	return nil
}

// looks ahead and consumes the next character in the input string
func (s *Scanner) next() rune {
	if s.isAtEnd() {
		return 0
	}
	nextRune := s.Source[s.current]
	s.current++
	return nextRune
}

// looks ahead but does NOT consume the next character in the input string
func (s *Scanner) lookahead() rune {
	if s.isAtEnd() {
		return 0
	}
	nextRune := s.Source[s.current]
	return nextRune
}

func (s *Scanner) advanceCurrent() {
	s.current++
}

func (s *Scanner) getLexeme() string {
	lexeme := string(s.Source[s.start:s.current])
	return lexeme
}

func (s *Scanner) createTokenByType(t tokenType, literal any) *Token {
	lexeme := s.getLexeme()
	token := NewToken(t, lexeme, literal, s.line)
	return &token
}

func (s *Scanner) addToken(token Token) {
	s.Tokens = append(s.Tokens, token)
}

func (s *Scanner) checkString() {

}
