package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		printUsage()
		os.Exit(1)
	}

	switch args[0] {
	case "specify":
		if len(args) == 1 {
			printUsage()
			os.Exit(1)
		}

		specify(args[1])
	case "discovery":
		if len(args) == 1 {

		}
	case "decompose":
		if len(args) == 1 {

		}
	case "reconstruct":
		if len(args) == 1 {

		}
	}
}

func specify(feat string) {
	fmt.Printf("Specifying %s\n", feat)
}

func printUsage() {
	fmt.Println("Usage: ")
}
