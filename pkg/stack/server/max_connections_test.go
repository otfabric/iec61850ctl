// SPDX-License-Identifier: MIT

package server

import (
	"context"
	"errors"
	"net"
	"runtime"
	"testing"
	"time"

	iec61850 "github.com/otfabric/go-iec61850"
	"github.com/otfabric/go-mms"
	"github.com/otfabric/go-mms/transport/iso"
)

// TestMaxConnections: the server serves MaxConnections connections at once
// (5 when it is zero or less); one more is closed before its association and
// counted as refused, and a connection is served again once one has closed.
// One source (here 127.0.0.1) holds at most MaxConnections-1 of them when
// MaxConnections is above 1 (go-iec61850 v1.38.0), so another one takes the
// last place, where the system has a second loopback address.
func TestMaxConnections(t *testing.T) {
	for _, c := range []struct {
		name  string
		max   int
		want  int // connections served at once
		share int // connections of one source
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
			// The source holds its share: its next connection is closed
			// before its association, not refused by it. The server counts
			// the refusal after it has closed the connection.
			refused := func(n uint64) {
				t.Helper()
				cl, err := dial()
				if err == nil {
					_ = cl.Close(ctx)
					t.Fatalf("client %d of one source associated, more than its share %d", c.share+1, c.share)
				}
				if _, ok := errors.AsType[*mms.RejectionError](err); ok {
					t.Fatalf("client %d: %v, want its connection closed before the association", c.share+1, err)
				}
				waitFor(ctx, t, "the refused connection counted", func() bool { return r.srv.Stats().ConnectionsRefused == n })
			}
			refused(1)
			waitFor(ctx, t, "the source's share served", func() bool { return r.srv.Stats().Connections == c.share })
			if other := otherSource(t); other != nil && c.share < c.want {
				// Another source takes the last place, and then finds none.
				for range c.want - c.share {
					holdConnection(ctx, t, r.Addr(), other)
				}
				waitFor(ctx, t, "MaxConnections connections served", func() bool { return r.srv.Stats().Connections == c.want })
				dctx, dcancel := context.WithTimeout(ctx, 5*time.Second)
				cl, err := iso.Dial(dctx, r.Addr(), iso.WithDialer(other))
				dcancel()
				if err == nil {
					_ = cl.Close(ctx)
					t.Fatalf("a connection beyond %d associated", c.want)
				}
				waitFor(ctx, t, "ConnectionsRefused = 2", func() bool { return r.srv.Stats().ConnectionsRefused == 2 })
			}
			// The served clients still work.
			for i, cl := range clients {
				if _, err := cl.ListLogicalDevices(ctx); err != nil {
					t.Fatalf("client %d: %v", i+1, err)
				}
			}

			// Once a client has closed, a new one is served.
			served := r.srv.Stats().Connections
			_ = clients[0].Close(ctx)
			clients = clients[1:]
			waitFor(ctx, t, "the closed connection no longer served", func() bool { return r.srv.Stats().Connections < served })
			cl, err := dial()
			if err != nil {
				t.Fatalf("client after a close: %v", err)
			}
			clients = append(clients, cl)
		})
	}
}

type dialFunc = func(ctx context.Context, network, addr string) (net.Conn, error)

// otherSource dials from 127.0.0.2, a source of its own for the server. It
// is nil where the system has no such address (macOS configures 127.0.0.1
// only); Linux, and so CI, has it.
func otherSource(t *testing.T) dialFunc {
	t.Helper()
	d := net.Dialer{LocalAddr: &net.TCPAddr{IP: net.IPv4(127, 0, 0, 2)}}
	ln, err := net.Listen("tcp", "127.0.0.2:0")
	if err != nil {
		if runtime.GOOS == "linux" {
			t.Fatalf("no second loopback address: %v", err)
		}
		t.Logf("one source only: %v", err)
		return nil
	}
	_ = ln.Close()
	return d.DialContext
}

// holdConnection opens a connection to addr from another source up to its COTP handshake,
// without an association: it takes a connection place until the test
// ends.
func holdConnection(ctx context.Context, t *testing.T, addr string, from dialFunc) {
	t.Helper()
	dctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tr, err := iso.DialTCP(dctx, addr, iso.WithDialer(from))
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
