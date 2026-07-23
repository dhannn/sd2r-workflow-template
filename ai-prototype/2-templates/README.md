# Templates Prototype

This tiny CLI teaches one thing: how to generate Markdown files from Go templates into a subdirectory.

## Run it

```bash
go run . -out generated -feature notes
```

That creates files like:

- `generated/notes/overview.md`
- `generated/notes/next-steps.md`

## What to study

- `text/template` for filling in Markdown text.
- `os.MkdirAll` for creating the output subdirectory.
- `filepath.Join` for safe path construction on Windows.
- `sanitizeName` for turning the feature name into a folder name.