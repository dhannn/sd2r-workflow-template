- Program structure seems simple:
    - declaration of package (??) at the top
    - top-level imports after, following the pattern `import "<package>"`
        - QUESTION: interested in how importing own packages work
    - entry works in `main()` func
    - func is defined with `func <id>(<args> i assume) { <block> }`
    - fmt seems to be the standard library for console stuff
        - fmt.Println("<XYZ>") is how you would print
        - QUESTION: i wonder how scanning works. fmt.Scan??? ScanLine?
            - ANSWER: Scan and Scanln works!! Also scanf which i think its safer? 
- QUESTION: what does go.mod do? is it necessary? what's `go 1.23`? im assuming thats just the version number? not sure if its app or with the actual go version
    - ANSWER: confirmed!! go <num> is the minimum version of Go required for your program to work
    - some other important stuff i might need:
        - require {<libraries>}, though might actually be initiated via some sort go's version of `cargo install` (i think? smth like that)
- QUESTION: how does variable defining work? also other lang specs? is it dynamic?
- QUESTION: i assumed that go is a compiled language. though i dont see a compiled binary? maybe go run abstracts way some of that
    - ANSWER: yep!! `go build` is the one compiling. it inherits the title defined in module file (go.mod)
- QUESTION: What's the best Go-idiomatic way to build a CLI app that automates custom workflow? Architecturally and logistically?
- QUESTION: related to that, any coding conventions for Go?

For importing your own packages, start by creating a second package in a sibling directory and import it by the module path plus folder path. That will show how module names and package paths connect.
For variable declarations, learn the three core forms first: var name type, var name = value, and name := value inside functions.
For compiled output, use go build after you’re comfortable with go run; it will create the binary for the current module.
For idiomatic CLI structure, look at a small split like cmd/ for entrypoints and internal/ for reusable workflow logic.
For conventions, focus next on naming, package size, error returns, and keeping main thin.

