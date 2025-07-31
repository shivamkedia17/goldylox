package main

import (
	"log"
	"os"
	lox "shivamkedia17/golox/Lox"
)

func main() {
	if len(os.Args) > 2 {
		log.Fatalf("Usage: %s [script]\n", os.Args[0])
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
