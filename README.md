# tree-sitter-protobuf

[mitchellh/tree-sitter-proto](https://github.com/mitchellh/tree-sitter-proto)
(MIT, see `LICENSE`), packaged for Go and used by
[Gortex](https://github.com/zzet/gortex). The tree-sitter symbol is
`tree_sitter_proto`.

Upstream commit: `42d82fa18f8afe59b5fc0b16c207ee4f84cb185f` (2021-06-12).

## What is from upstream

`LICENSE`, and `src/parser.c` and `src/tree_sitter/parser.h`, copied
unchanged. The grammar has no external scanner.

## What is ours

`go.mod`, `bindings/go/binding.go` and this file.

## Refresh

```sh
git clone https://github.com/mitchellh/tree-sitter-proto upstream
git -C upstream log -1 --format=%H
cp upstream/src/parser.c src/
cp upstream/src/tree_sitter/parser.h src/tree_sitter/
cp upstream/LICENSE .
```

Put the new commit in this file, and test with Gortex through a local
`replace` before tagging.
