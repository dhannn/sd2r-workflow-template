# Cheat Sheet
If you need a quick lookup for things you think is relevant, simply add it here:
- flag parsing
    - need import flag
    - use flag.[data type] at the start for each flags and assign to var
    - flag.Parse() will then capture those values in their vars
    - dereference to use
    - flag.Args after Parse for none `--flag` args
- map
    - map literal is map[key_type]val_type { [key: val]* }
- explore if needed:
    - text/template
    - flag.NewFlagSet("specify", flag.ExitOnError)
- struct + type aliasing:
    - type struct { <id> <type> }
- `for name, body := range markdownTemplates` for iteration of maps
- `time.Now().Format(<format>)` could be useful
