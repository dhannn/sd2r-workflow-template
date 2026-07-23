# CLI Args Prototype

This tiny Go prototype shows the simplest Go-native way to read a command-line argument and branch on it.

## What to notice

- `os.Args` holds the raw command-line arguments.
- `os.Args[0]` is the program name, so the first real argument starts at `os.Args[1]`.
- `switch` is a clear way to route different commands to different behavior.

## Run it

From this directory:

```bash
go run . hello
go run . goodbye
go run . help
```

If you run it without a command, it prints the usage text.