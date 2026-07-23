# Feature: []

- MAPS!! 
    - map literal is map[key_type]val_type { [key: val]* }
- flags!!
    - need import
    - very impo esp in  my CLI app
    - basic idea is to call the flags early, then use flag.Parse, then dereference (i think??) original flag to get actual value
        - QUESTION: idk how this interacts with the os.Args, if its part or not or if sequence is important
- text/template could hlep
    - explore more
- structs + type aliasing!
    - type struct { <id> <type> }
- `for name, body := range markdownTemplates` for iteration of maps.
    - i assume := just takes whatever at the right and assign it to left (like for x, y in [dict] from python)
    - i assume range makes the collection iterable?