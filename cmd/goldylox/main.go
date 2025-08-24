package main

import (
	"fmt"
	"log"
	"os"
	lox "shivamkedia17/golox/Lox"
)

func main() {
	log.SetFlags(0)

	if len(os.Args) > 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s [script]\n", os.Args[0])
		os.Exit(64)
	} else if len(os.Args) == 2 {
		filename := os.Args[1]

		lox := lox.NewLox(filename)
		lox.RunFile()
	} else {
		lox := lox.NewLox("")
		lox.RunPrompt()
	}
}
