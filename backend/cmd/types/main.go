// Command types writes the TypeScript types of the API into a file, or prints them.
package main

import (
	"fmt"
	"os"

	"latchkey/internal/gateway"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Print(gateway.Types())
		return
	}
	if err := os.WriteFile(os.Args[1], []byte(gateway.Types()), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
