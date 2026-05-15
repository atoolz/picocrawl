package main

import (
	"fmt"
	"os"
)

var version = "0.0.0-dev"

func main() {
	if err := newRootCmd(version).Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "picocrawl:", err)
		os.Exit(1)
	}
}
