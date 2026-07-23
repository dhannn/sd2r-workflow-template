package main

// sd2r.go

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

const AI_PROTOTYPE_PATH = "ai-prototype"
const NOTES_PATH = "notes"

func main() {

	InitializeState()

	args := os.Args[1:]

	if len(args) == 0 {
		printUsage()
		os.Exit(1)
	}

	switch args[0] {
	case "specify":
		fs := flag.NewFlagSet("specify", flag.ExitOnError)
		feat := fs.String("feat", "", "S")
		dir := fs.String("dir", "", "")
		fs.Parse(args[1:])

		if *feat == "" {
			printUsage()
			os.Exit(1)
		}

		if *dir == "" {
			printUsage()
			os.Exit(1)
		}

		specify(*feat, *dir)
	case "discover":
		// fs := flag.NewFlagSet("discover", flag.ExitOnError)
		discover()
	case "decompose":
		decompose()
	case "reconstruct":
		reconstruct()
	}
}

func specify(feat string, dir string) {
	prototype_fp := filepath.Join(AI_PROTOTYPE_PATH, dir)
	os.MkdirAll(prototype_fp, 0o755)
	Specify(feat, dir)
	fmt.Printf("Specifying %s in dir %s\n", feat, dir)
}

func discover() {
	// dir := GetDir()
	// prototype_fp := filepath.Join(AI_PROTOTYPE_PATH, dir)
	// TODO: create a PROMPT.md that will fill in template based on SAMPLE_PROMPT:
	/**
	Create a simple prototype that will help the developer learn based on the following `LEARNING-OUTCOME`. Implement the prototype in the directory defined in `PROJECT-SUBDIRECTORY`.

	The prototype should be: 1) small and limited, and 2) pedagogically helpful.

	Read `PROJECT_CONTEXT.md` before working on the prototype. Do not read other files unless explicitly stated in this prompt. Only add files on the defined project subdirectory.

	<LEARNING-OUTCOME>
	// TODO: add this to arg when specify
	</LEARNING-OUTCOME>


	<PROJECT-SUBDIRECTORY>
	</PROJECT-SUBDIRECTORY>
	*/
}

func decompose() {
	feature_dir := GetDir()
	notes_fp := filepath.Join(NOTES_PATH, feature_dir)
	os.MkdirAll(notes_fp, 0o755)
}

func reconstruct() {
	feature_dir := GetDir()
	prototype_fp := filepath.Join(AI_PROTOTYPE_PATH, feature_dir)
	os.RemoveAll(prototype_fp)
}

func printUsage() {
	fmt.Println("Usage: ")
}
