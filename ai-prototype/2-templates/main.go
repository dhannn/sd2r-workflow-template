package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"
	"time"
)

type pageData struct {
	Feature     string
	OutputDir   string
	GeneratedAt string
}

var markdownTemplates = map[string]string{
	"overview.md": `# {{ .Feature }} overview

Generated into: {{ .OutputDir }}

Created at: {{ .GeneratedAt }}

## What to notice

- The template is rendered with Go's text/template package.
- The output file lives in a subdirectory created with os.MkdirAll.
- filepath.Join keeps the path correct on Windows.
`,
	"next-steps.md": `# Next steps for {{ .Feature }}

1. Replace this example text with your own notes.
2. Add another markdown template to the markdownTemplates map.
3. Re-run the CLI to regenerate the files.
`,
}

func main() {
	outputRoot := flag.String("out", "generated", "root directory for generated markdown files")
	feature := flag.String("feature", "templates", "name of the feature subdirectory")
	flag.Parse()

	data := pageData{
		Feature:     *feature,
		OutputDir:   filepath.Join(*outputRoot, sanitizeName(*feature)),
		GeneratedAt: time.Now().Format(time.RFC3339),
	}

	if err := writeMarkdownFiles(data.OutputDir, data); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("wrote markdown files to %s\n", data.OutputDir)
}

func writeMarkdownFiles(outputDir string, data pageData) error {
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	for name, body := range markdownTemplates {
		content, err := renderTemplate(body, data)
		if err != nil {
			return fmt.Errorf("render %s: %w", name, err)
		}

		filePath := filepath.Join(outputDir, name)
		if err := os.WriteFile(filePath, []byte(content), 0o644); err != nil {
			return fmt.Errorf("write %s: %w", filePath, err)
		}
	}

	return nil
}

func renderTemplate(body string, data pageData) (string, error) {
	tmpl, err := template.New("markdown").Parse(body)
	if err != nil {
		return "", err
	}

	var buffer bytes.Buffer
	if err := tmpl.Execute(&buffer, data); err != nil {
		return "", err
	}

	return strings.TrimSpace(buffer.String()) + "\n", nil
}

func sanitizeName(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.ReplaceAll(value, " ", "-")
	value = strings.ReplaceAll(value, string(filepath.Separator), "-")
	if value == "" {
		return "templates"
	}

	return value
}
