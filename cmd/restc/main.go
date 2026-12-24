// SPDX-License-Identifier: GPL-3.0-or-later

// Command restc checks .rsl schemas and generates code from them through plugins.
// Run "restc help" for the commands.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/chrubit/restc/internal/command"
)

// main exits with the status of the command line.
func main() {
	os.Exit(run())
}

// run executes the command line and returns the exit status. It is separate from main so the
// signal context is released before the process exits.
func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return command.Run(ctx, os.Args[1:], os.Stdout, os.Stderr)
}
