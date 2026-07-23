package main

// state.go

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

const STATE_FILE = "STATE"

func InitializeState() {
	_, err := os.Stat(STATE_FILE)

	if errors.Is(err, fs.ErrNotExist) {
		file, err := os.Create(STATE_FILE)

		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating file: %s", err)
			os.Exit(1)
		}

		defer file.Close()
	}
}

func Specify(feat string, dir string) {
	file, err := os.OpenFile(STATE_FILE, os.O_RDWR, 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening file: %s", err)
		os.Exit(1)
	}

	info, err := file.Stat()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error getting file info:", err)
		return
	}

	if info.Size() == 0 {
	}

	fmt.Fprintf(file, "%s\n%s\n%s", "specify", feat, dir)

	defer file.Close()
}

func Discover() {
	stage, feat, dir := GetState()

	if stage != "specify" {
		os.Exit(1)
	}

	SetState("discover", feat, dir)

}

func Decompose() {
	stage, feat, dir := GetState()

	if stage != "discover" {
		os.Exit(1)
	}

	SetState("decompose", feat, dir)

}

func GetState() (string, string, string) {
	var stage string
	var feat string
	var dir string

	file, err := os.OpenFile(STATE_FILE, os.O_RDONLY, 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening file: %s", err)
		os.Exit(1)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	if scanner.Scan() {
		feat = scanner.Text()
	}

	if scanner.Scan() {
		feat = scanner.Text()
	}

	if scanner.Scan() {
		dir = scanner.Text()
	}

	return stage, feat, dir
}

func SetState(stage string, feat string, dir string) {

	if file, err := os.OpenFile(STATE_FILE, os.O_WRONLY, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error opening file: %s", err)
		os.Exit(1)
	} else {
		fmt.Fprintf(file, "%s\n%s\n%s", stage, feat, dir)
		defer file.Close()
	}

}

func GetFeature() string {
	var feat string
	var dir string

	file, err := os.OpenFile(STATE_FILE, os.O_RDONLY, 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening file: %s", err)
		os.Exit(1)
	}

	fmt.Fscanf(file, "%s %s", &feat, &dir)

	return feat
}

func GetDir() string {
	var dir string

	file, err := os.OpenFile(STATE_FILE, os.O_RDONLY, 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening file: %s", err)
		os.Exit(1)
	}

	scanner := bufio.NewScanner(file)

	if !scanner.Scan() {
		os.Exit(1)
	}

	if !scanner.Scan() {
		os.Exit(1)
	}

	if !scanner.Scan() {
		os.Exit(1)
	}

	dir = scanner.Text()
	return dir
}
