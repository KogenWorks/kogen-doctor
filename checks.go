package main

import (
	"fmt"
	"github.com/KogenAI/kogen-loop/sys"
	"io"
	"os"
	"strings"
)

func run(args []string, stdout, stderr io.Writer) int {
	fail := func(code int, message string) int {
		fmt.Fprintln(stderr, strings.Join(strings.Fields(message), " "))
		return code
	}
	usage := "usage: kogen-doctor <repo-dir> [<path>...] [--out <file>]"
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return fail(2, usage)
	}
	repo := args[0]
	var paths []string
	out := ""
	hasOut := false
	for i := 1; i < len(args); i++ {
		arg := args[i]
		if arg == "--out" || strings.HasPrefix(arg, "--out=") {
			if hasOut {
				return fail(2, usage)
			}
			hasOut = true
			if arg == "--out" {
				if i+1 == len(args) || strings.HasPrefix(args[i+1], "-") {
					return fail(2, usage)
				}
				i++
				out = args[i]
			} else {
				out = strings.TrimPrefix(arg, "--out=")
			}
			if out == "" {
				return fail(2, usage)
			}
		} else if strings.HasPrefix(arg, "-") {
			return fail(2, usage)
		} else {
			paths = append(paths, arg)
		}
	}
	info, err := os.Stat(repo)
	if err != nil {
		return fail(2, err.Error())
	}
	if !info.IsDir() {
		return fail(2, "not a directory: "+repo)
	}
	scope, err := makeScope(repo, paths)
	if err != nil {
		fmt.Fprintln(stderr, strings.ReplaceAll(err.Error(), "\n", `\n`))
		return 2
	}
	session := sys.New()
	stop := session.WatchSignals()
	report, complete := reviewSource(session.Context(), repo, scope)
	stop()
	if in, ok := session.Err().(*sys.Interrupted); ok {
		return fail(in.ExitCode(), in.Error())
	}
	if hasOut {
		err = os.WriteFile(out, []byte(report), 0644)
	} else {
		_, err = io.WriteString(stdout, report)
	}
	if err != nil {
		return fail(1, err.Error())
	}
	if !complete {
		return 1
	}
	return 0
}
