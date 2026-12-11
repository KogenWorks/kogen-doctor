package main

import (
	"github.com/KogenAI/kogen-executor/executor/claudecode"
	"os"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == claudecode.HookSubcommand {
		os.Exit(claudecode.RunHook(os.Args[2:], os.Stdin, os.Stdout, os.Stderr))
	}
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
