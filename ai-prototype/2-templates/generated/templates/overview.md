# templates overview

Generated into: generated\templates

Created at: 2026-07-23T16:14:05+08:00

## What to notice

- The template is rendered with Go's text/template package.
- The output file lives in a subdirectory created with os.MkdirAll.
- filepath.Join keeps the path correct on Windows.
