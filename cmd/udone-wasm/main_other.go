//go:build !(js && wasm)

// Command udone-wasm must be compiled with GOOS=js GOARCH=wasm.
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "udone-wasm must be built with GOOS=js GOARCH=wasm")
	os.Exit(2)
}
