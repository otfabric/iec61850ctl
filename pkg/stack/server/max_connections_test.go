// SPDX-License-Identifier: MIT

package server

import (
	"context"
	"testing"
	"time"

	iec61850 "github.com/otfabric/go-iec61850"
	"github.com/otfabric/go-mms/transport/iso"
)

// TestMaxConnections: the server serves MaxConnections connections at once
// (5 when it is zero or less); one more is closed before its association and
// counted as refused, and a connection is served again once one has closed.
// One source (here 127.0.0.1) holds at most MaxConnections-1 associations
// when MaxConnections is above 1 (go-mms v1.25.0): its next association is
// refused, so the last place is taken by a connection that does not
// associate.
func TestMaxConnections(t *testing.T) {
	for _, c := range []struct {
		name  string
		max   int
		want  int // connections served at once
		share int // associations of one source
	}{
		{"1", 1, 1, 1},
		{"2", 2, 2, 1},
		{"default", 0, 5, 4},
		{"negative", -1, 5, 4},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			r, err := Start(ctx, RunConfig{SclPath: interopICD(t), Host: "127.0.0.1", MaxConnections: c.max})
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = r.Close() }()

			dial := func() (*iec61850.Client, error) {
				dctx, dcancel := context.WithTimeout(ctx, 5*time.Second)
				defer dcancel()
				return iec61850.Dial(dctx, r.Addr(), iec61850.DialOptions{})
			}
			clients := make([]*iec61850.Client, 0, c.share)
			defer func() {
				for _, cl := range clients {
					_ = cl.Close(ctx)
				}
			}()
			for i := range c.share {
				cl, err := dial()
				if err != nil {
					t.Fatalf("client %d of %d: %v", i+1, c.share, err)
				}
				clients = append(clients, cl)
			}
			if c.share < c.want {
				// The source holds its share: its next association is
				// refused, its connection is not.
				if cl, err := dial(); err == nil {
					_ = cl.Close(ctx)
					t.Fatalf("client %d of one source associated, more than its share %d", c.share+1, c.share)
				}
				waitFor(ctx, t, "the refused association's connection closed", func() bool { return r.srv.Stats().Connections == c.share })
				if n := r.srv.Stats().ConnectionsRefused; n != 0 {
					t.Fatalf("ConnectionsRefused = %d after a refused association, want 0", n)
				}
				for range c.want - c.share {
					holdConnection(ctx, t, r.Addr())
				}
			}
			waitFor(ctx, t, "MaxConnections connections served", func() bool { return r.srv.Stats().Connections == c.want })
			if cl, err := dial(); err == nil {
				_ = cl.Close(ctx)
				t.Fatalf("a connection beyond %d associated", c.want)
			}
			// The server counts the refusal after it has closed the
			// connection.
			waitFor(ctx, t, "ConnectionsRefused = 1", func() bool { return r.srv.Stats().ConnectionsRefused == 1 })
			// The served clients still work.
			for i, cl := range clients {
				if _, err := cl.ListLogicalDevices(ctx); err != nil {
					t.Fatalf("client %d: %v", i+1, err)
				}
			}

			// Once a client has closed, a new one is served.
			_ = clients[0].Close(ctx)
			clients = clients[1:]
			waitFor(ctx, t, "the closed connection no longer served", func() bool { return r.srv.Stats().Connections < c.want })
			cl, err := dial()
			if err != nil {
				t.Fatalf("client after a close: %v", err)
			}
			clients = append(clients, cl)
		})
	}
}

// holdConnection opens a connection to addr up to its COTP handshake,
// without an association: it takes a connection place until the test
// ends.
func holdConnection(ctx context.Context, t *testing.T, addr string) {
	t.Helper()
	dctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tr, err := iso.DialTCP(dctx, addr)
	if err != nil {
		t.Fatalf("connection without an association: %v", err)
	}
	t.Cleanup(func() { _ = tr.Close() })
}

// waitFor polls cond with a growing pause until it holds or ctx is done.
func waitFor(ctx context.Context, t *testing.T, what string, cond func() bool) {
	t.Helper()
	for wait := time.Millisecond; !cond(); wait = min(2*wait, 100*time.Millisecond) {
		select {
		case <-ctx.Done():
			t.Fatalf("not reached: %s", what)
		case <-time.After(wait):
		}
	}
}
