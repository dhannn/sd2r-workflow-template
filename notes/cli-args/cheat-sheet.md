# Cheat Sheet
If you need a quick lookup for things you think is relevant, simply add it here:
- To access CLI args:
    - import os
    - os.Args
- Same conventions
    - first element is usually file name
- SWICTH!! 
    - syntax: switch <id> { [case <literal/id>: <block>]* [default: <block>]? }
    - breaks automatically per case unless `fallthrough` is added
    - allows multiple cases stacked (e.g., case X, Y:) 
