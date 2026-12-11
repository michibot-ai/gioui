//go:build !imelog

// The shipped configuration: nothing is logged and the calls are gone.
package app

import "gioui.org/io/key"

const imeDiagOn = false

func imeDiag(string, ...any) {}

func imeSnipDesc(key.Snippet) string { return "" }
