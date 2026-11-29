// Command audit runs dependency audits and renders saved audit evidence.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/zazzcode/zazzles/audit/cli"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(cli.Run(os.Args[1:], cli.Env{
		Context: ctx, Stdin: os.Stdin,
		IsTerminal: func() bool { return terminal(os.Stdin) && terminal(os.Stderr) },
	}, os.Stdout, os.Stderr))
}

func terminal(f *os.File) bool {
	return isTerminal(f)
}
