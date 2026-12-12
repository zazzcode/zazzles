// Command native-candidate validates dependency planning requests against a
// trusted local Audit binary. Current unqualified recipes return held attempts.
package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/zazzcode/zazzles/agent/internal/nativecandidate"
	"github.com/zazzcode/zazzles/agent/internal/workflow"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	if len(os.Args) > 1 && os.Args[1] == "workflow" {
		code := workflow.Run(ctx, os.Args[2:], os.Stdout, os.Stderr)
		stop()
		os.Exit(code)
	}
	code := nativecandidate.Run(ctx, nativecandidate.AuditClient{Binary: os.Getenv("ZAZZLES_AUDIT_BIN")}, os.Args[1:], os.Stdout)
	stop()
	os.Exit(code)
}
