// SPDX-License-Identifier: MIT

package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	iec61850 "github.com/otfabric/go-iec61850"
	"github.com/otfabric/go-mms"
	"github.com/otfabric/go-mms/transport/iso"

	"github.com/otfabric/iec61850ctl/pkg/errs"
	"github.com/otfabric/iec61850ctl/pkg/stack/server"
)

// TestServerStartMaxConnections: server start --max-connections N serves N
// connections at once and closes connection N+1 before its association.
// The N connections are held without an association: one source (here
// 127.0.0.1) associates at most N-1 at once (go-mms v1.25.0).
func TestServerStartMaxConnections(t *testing.T) {
	const limit = 2
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	done := make(chan result, 1)
	var stdout, stderr lockedBuffer
	go func() {
		cliMu.Lock()
		defer cliMu.Unlock()
		resetFlags(rootCmd)
		code := ExecuteContext(ctx, []string{"server", "start", "--scl", fixture("interop.icd"), "--host", "127.0.0.1", "--port", "0",
			"--ready-json", "--max-connections", strconvItoa(limit)}, &stdout, &stderr)
		done <- result{stdout: stdout.String(), stderr: stderr.String(), code: code}
	}()
	var ev server.ReadyEvent
	for wait := time.Millisecond; ; wait = min(2*wait, 100*time.Millisecond) {
		if line, _, ok := strings.Cut(stdout.String(), "\n"); ok {
			if err := json.Unmarshal([]byte(line), &ev); err != nil {
				t.Fatalf("ready line %q: %v", line, err)
			}
			break
		}
		select {
		case <-ctx.Done():
			t.Fatalf("no ready event; stderr=%s", stderr.String())
		case <-time.After(wait):
		}
	}

	dial := func() (*iec61850.Client, error) {
		dctx, dcancel := context.WithTimeout(ctx, 5*time.Second)
		defer dcancel()
		return iec61850.Dial(dctx, ev.Address, iec61850.DialOptions{})
	}
	held := make([]mms.Transport, 0, limit)
	defer func() {
		for _, h := range held {
			_ = h.Close()
		}
	}()
	for i := range limit {
		hctx, hcancel := context.WithTimeout(ctx, 5*time.Second)
		h, err := iso.DialTCP(hctx, ev.Address)
		hcancel()
		if err != nil {
			t.Fatalf("connection %d of %d: %v", i+1, limit, err)
		}
		held = append(held, h)
	}
	// Connection N+1 is closed before its association: not refused by it.
	c, err := dial()
	if err == nil {
		_ = c.Close(ctx)
		t.Fatalf("connection %d associated with --max-connections %d", limit+1, limit)
	}
	if _, ok := errors.AsType[*mms.RejectionError](err); ok {
		t.Fatalf("connection %d: %v, want it closed before its association", limit+1, err)
	}
	// Once a connection has closed, the next one associates.
	_ = held[0].Close()
	held = held[1:]
	for wait := time.Millisecond; ; wait = min(2*wait, 100*time.Millisecond) {
		c, err := dial()
		if err == nil {
			_ = c.Close(ctx)
			break
		}
		select {
		case <-ctx.Done():
			t.Fatalf("no association after a connection closed: %v", err)
		case <-time.After(wait):
		}
	}

	cancel()
	select {
	case r := <-done:
		expectCode(t, r, errs.ExitOK)
	case <-time.After(10 * time.Second):
		t.Fatal("server start did not stop on cancel")
	}
}

// TestServerStartMaxConnectionsRange: --max-connections above 65535 is a
// usage error naming the flag and its range, before the SCL is loaded.
func TestServerStartMaxConnectionsRange(t *testing.T) {
	r := runCLI(t, "server", "start", "--scl", fixture("interop.icd"), "--host", "127.0.0.1", "--port", "0",
		"--max-connections", "65536")
	expectCode(t, r, errs.ExitUsage)
	if !strings.Contains(r.stderr, "--max-connections 65536 out of range 1..65535") {
		t.Fatalf("stderr %q does not name the flag and its range", r.stderr)
	}
}
