package lox

import (
	"bufio"
	"log"
	"os"
	reporter "shivamkedia17/golox/Lox/Reporter"
	scanner "shivamkedia17/golox/Lox/Scanner"
)

type Lox struct {
	Filename string
	Reporter *reporter.ErrorReporter
}

func NewLox(filename string) *Lox {
	return &Lox{
		Filename: filename,
		Reporter: reporter.NewErrorReporter(),
	}
}

func (l *Lox) RunFile() {
	// try to read file
	data, err := os.ReadFile(l.Filename)
	if err != nil {
		log.Fatalf("Error reading file '%v': %v", l.Filename, err)
	}

	// stringify file and send to run()
	l.run(string(data))

	if l.Reporter.HasError {
		os.Exit(4)
	}
}

func (l *Lox) RunPrompt() {
	reader := bufio.NewReader(os.Stdin)

	for {
		// read from stdin
		data, err := reader.ReadBytes(';')
		if err != nil {
			log.Fatalf("Error reading input: %v", err)
		}

		l.run(string(data))

		// compilation stops if the error occurs
		l.Reporter.HasError = false
	}
}

func (l *Lox) run(source string) {
	scanner := scanner.NewScanner(source, l.Reporter)

	// tokenize the source
	// tokens := scanner.ScanTokens()
	_ = scanner.ScanTokens()

	// print tokens
	// fmt.Println(tokens)
}
