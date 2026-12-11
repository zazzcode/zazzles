// Command native-candidate validates dependency planning requests against a
// trusted local Audit binary. Current unqualified recipes return held attempts.
package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/zazzcode/zazzles/agent/internal/nativecandidate"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := nativecandidate.Run(ctx, nativecandidate.AuditClient{Binary: os.Getenv("ZAZZLES_AUDIT_BIN")}, os.Args[1:], os.Stdout)
	stop()
	os.Exit(code)
}
