package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		printUsage()
		return
	}

	switch args[0] {
	case "hello":
		fmt.Println("Hello from the cli-args prototype.")
	case "goodbye":
		fmt.Println("Goodbye from the cli-args prototype.")
	case "help", "--help", "-h":
		printUsage()
	default:
		fmt.Printf("Unknown command: %s\n\n", args[0])
		printUsage()
	}
}

func printUsage() {
	fmt.Println("Usage: go run . <command>")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  hello    Print a greeting")
	fmt.Println("  goodbye  Print a farewell")
	fmt.Println("  help     Show this message")
}
