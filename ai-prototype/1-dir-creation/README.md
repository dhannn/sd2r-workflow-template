# Directory Creation Prototype

This prototype shows the smallest Go-native pattern for creating a directory and a subdirectory.

What to notice:
- `filepath.Join` keeps path construction portable.
- `os.MkdirAll` creates both the parent directory and the nested child directory in one call.
- `os.Args[1:]` lets the caller optionally choose the parent directory name.

Run it from this folder:

```bash
go run .
```

Or provide a custom parent directory:

```bash
go run . demo-root
```

The program creates:
- `learning-root/child-folder` by default
- `<your-parent>/child-folder` when you pass an argument