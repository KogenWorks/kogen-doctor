package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "usage: kogen-doctor <command>")
	os.Exit(2)
}
