package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
)

type interruptedError struct {
	sig syscall.Signal
}

func (e *interruptedError) Error() string {
	return "interrupted by " + e.sig.String()
}

func (e *interruptedError) exitCode() int {
	return 128 + int(e.sig)
}

func watchSignals(parent context.Context) (context.Context, func(), func() error) {
	ctx, cancel := context.WithCancel(parent)
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	var mu sync.Mutex
	var cause error
	done := make(chan struct{})
	go func() {
		defer close(done)
		select {
		case sig := <-ch:
			s, ok := sig.(syscall.Signal)
			if !ok {
				s = syscall.SIGINT
			}
			mu.Lock()
			cause = &interruptedError{sig: s}
			mu.Unlock()
			cancel()
		case <-ctx.Done():
		}
	}()
	stop := func() {
		signal.Stop(ch)
		cancel()
		<-done
	}
	interrupted := func() error {
		mu.Lock()
		defer mu.Unlock()
		return cause
	}
	return ctx, stop, interrupted
}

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
	ctx, stop, interrupted := watchSignals(context.Background())
	report, complete := reviewSource(ctx, repo, scope)
	stop()
	var in *interruptedError
	if errors.As(interrupted(), &in) {
		return fail(in.exitCode(), in.Error())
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
