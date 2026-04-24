package tree_sitter_protobuf

// #cgo CFLAGS: -I${SRCDIR}/../../src -std=c11 -fPIC
// #include "../../src/parser.c"
import "C"

import "unsafe"

// Language returns the tree-sitter Language for Protobuf.
func Language() unsafe.Pointer {
	return unsafe.Pointer(C.tree_sitter_proto())
}
