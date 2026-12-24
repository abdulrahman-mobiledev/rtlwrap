// Package fonts holds the terminal font installed by rtlwrap --setup.
package fonts

import _ "embed"

const (
	Name = "Cairo Code"
	File = "Cairo-Code.ttf"
)

//go:embed Cairo-Code.ttf
var Data []byte
