### Elephant Files

Find files/folders.

#### Features

- preview text/images/pdf
- open files, folders
- drag&drop files into other programs
- copy file/path
- support for localsend

#### Example `ignored_dirs`

```toml
ignored_dirs = ["/home/andrej/Documents/", "/home/andrej/Videos"]
```

#### Score rules

`score_rules` adjusts the fuzzy score of paths matching a regexp, e.g. to
rank certain extensions above same-named directories. Rules apply in
config order: `score = score*multiply + add`. `multiply` defaults to 1
when omitted (0). Only non-empty queries are adjusted; the empty-query
list stays in recency order.

Additive adjustments are the predictable knob: fuzzy scores grow with
query length (roughly 16 points per matched character plus bonuses), so
a fixed `add` acts like a fixed handicap. `multiply` scales with match
quality instead, so its effect grows with longer queries.

```toml
[[score_rules]]
pattern = '\.code-workspace$'
add = 40

[[score_rules]]
pattern = '/$'
add = -30
```

#### Basename bonus

The full path fuzzy match cannot distinguish "query matches the file
name" from "query matches a parent directory": every file under a
matching directory ties. `basename_weight` (default `1`) therefore
adds the fuzzy score of the basename alone, times the weight, on top
of the full path score before `score_rules` apply. Set it to `0` to
disable, or e.g. `0.5` for a weaker effect.

#### Requirements

- `fd`
