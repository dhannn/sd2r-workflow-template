package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	parentDir := "learning-root"
	childDir := filepath.Join(parentDir, "child-folder")

	if len(os.Args) > 1 {
		parentDir = os.Args[1]
		childDir = filepath.Join(parentDir, "child-folder")
	}

	if err := os.MkdirAll(childDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "failed to create directories: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("created directory tree:\n- %s\n- %s\n", parentDir, childDir)
}
