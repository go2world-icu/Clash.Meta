package outbound

import (
	"context"
	"net"
	"testing"
	"testing/synctest"
	"time"

	N "github.com/metacubex/mihomo/common/net"
	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/constant/features"
)

func TestIdleSessionsReleaseOnlyAfterLastUse(t *testing.T) {
	t.Setenv("GODEBUG", "asynctimerchan=0")
	synctest.Test(t, func(t *testing.T) {
		var reclaimed int
		sessions := idleSessions{reclaim: func() { reclaimed++ }}
		active := sessions.begin(t.Context())
		probe := sessions.begin(WithProbeSession(t.Context()))
		probe()
		synctest.Wait()
		if reclaimed != 0 {
			t.Fatal("probe caused a live session to be released")
		}

		active()
		time.Sleep(29 * time.Second)
		synctest.Wait()
		if reclaimed != 0 {
			t.Fatal("session was released before the idle interval")
		}

		next := sessions.begin(t.Context())
		time.Sleep(2 * time.Second)
		synctest.Wait()
		if reclaimed != 0 {
			t.Fatal("stale timer released a session reused by the next dial")
		}
		next()
		time.Sleep(31 * time.Second)
		synctest.Wait()
		if reclaimed != 1 {
			t.Fatalf("reclaimed %d times after all connections closed", reclaimed)
		}
	})
}

func TestIdleSessionsReleaseProbeOnlySessionImmediately(t *testing.T) {
	t.Setenv("GODEBUG", "asynctimerchan=0")
	synctest.Test(t, func(t *testing.T) {
		var reclaimed int
		sessions := idleSessions{reclaim: func() { reclaimed++ }}
		probe := sessions.begin(WithProbeSession(t.Context()))
		probe()
		synctest.Wait()
		if reclaimed != 1 {
			t.Fatalf("reclaimed %d times after probe closed", reclaimed)
		}
	})
}

type idleTestAdapter struct {
	Base
	netConn net.Conn
	reclaim func()
}

func (a *idleTestAdapter) DialContext(context.Context, *C.Metadata) (C.Conn, error) {
	return &conn{ExtendedConn: N.NewExtendedConn(a.netConn)}, nil
}

func (a *idleTestAdapter) reclaimIdleSessions() { a.reclaim() }

func TestAutoCloseAdapterKeepsReferencesOnIdleTrackedConnection(t *testing.T) {
	if !features.WithLowMemory {
		t.Skip("idle tracking is enabled by with_low_memory")
	}
	t.Setenv("GODEBUG", "asynctimerchan=0")
	synctest.Test(t, func(t *testing.T) {
		left, right := net.Pipe()
		defer right.Close()
		reclaimed := 0
		p := NewAutoCloseProxyAdapter(&idleTestAdapter{netConn: left, reclaim: func() { reclaimed++ }})
		defer p.Close()
		c, err := p.DialContext(WithProbeSession(t.Context()), &C.Metadata{})
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := c.(AddRef); !ok {
			t.Fatal("idle connection lost the auto-close adapter reference hook")
		}
		synctest.Wait()
		if reclaimed != 0 {
			t.Fatal("a live connection was reclaimed")
		}
		_ = c.Close()
		_ = c.Close()
		synctest.Wait()
		if reclaimed != 1 {
			t.Fatalf("reclaimed %d times after close, want 1", reclaimed)
		}
	})
}
