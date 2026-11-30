package outbound

import (
	"context"
	"sync"
	"time"

	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/constant/features"
)

type probeKey struct{}

func WithProbeSession(ctx context.Context) context.Context {
	return context.WithValue(ctx, probeKey{}, true)
}

type idleSessions struct {
	mu          sync.Mutex
	reclaim     func()
	timer       *time.Timer
	uses        int
	generation  uint64
	userTraffic bool
	stopped     bool
}

func (s *idleSessions) begin(ctx context.Context) func() {
	s.mu.Lock()
	s.generation++
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	s.uses++
	s.userTraffic = s.userTraffic || ctx.Value(probeKey{}) != true
	s.mu.Unlock()

	return sync.OnceFunc(func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.uses--
		if s.uses != 0 || s.stopped {
			return
		}
		delay := time.Duration(0)
		if s.userTraffic {
			delay = 30 * time.Second
		}
		generation := s.generation
		s.timer = time.AfterFunc(delay, func() {
			s.mu.Lock()
			defer s.mu.Unlock()
			if s.stopped || s.generation != generation {
				return
			}
			s.reclaim()
			s.timer = nil
			s.userTraffic = false
		})
	})
}

func (s *idleSessions) stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopped = true
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
}

type idleProxyAdapter struct {
	ProxyAdapter
	idle idleSessions
}

func wrapIdleSessions(adapter ProxyAdapter) ProxyAdapter {
	if features.WithLowMemory {
		if idle, ok := adapter.(interface{ reclaimIdleSessions() }); ok {
			return &idleProxyAdapter{
				ProxyAdapter: adapter,
				idle:         idleSessions{reclaim: idle.reclaimIdleSessions},
			}
		}
	}
	return adapter
}

func (a *idleProxyAdapter) DialContext(ctx context.Context, metadata *C.Metadata) (C.Conn, error) {
	done := a.idle.begin(ctx)
	c, err := a.ProxyAdapter.DialContext(ctx, metadata)
	if err != nil {
		done()
		return nil, err
	}
	if tracked, ok := c.(*conn); ok {
		return &idleConn{conn: tracked, done: done}, nil
	}
	if c != nil {
		a.idle.stop()
	}
	done()
	return c, nil
}

func (a *idleProxyAdapter) ListenPacketContext(ctx context.Context, metadata *C.Metadata) (C.PacketConn, error) {
	done := a.idle.begin(ctx)
	pc, err := a.ProxyAdapter.ListenPacketContext(ctx, metadata)
	if err != nil {
		done()
		return nil, err
	}
	if tracked, ok := pc.(*packetConn); ok {
		return &idlePacketConn{packetConn: tracked, done: done}, nil
	}
	if pc != nil {
		a.idle.stop()
	}
	done()
	return pc, nil
}

func (a *idleProxyAdapter) Close() error {
	a.idle.stop()
	return a.ProxyAdapter.Close()
}

type idleConn struct {
	*conn
	done func()
}

func (c *idleConn) Close() error {
	defer c.done()
	return c.conn.Close()
}

type idlePacketConn struct {
	*packetConn
	done func()
}

func (pc *idlePacketConn) Close() error {
	defer pc.done()
	return pc.packetConn.Close()
}
