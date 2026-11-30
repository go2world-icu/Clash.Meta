package outbound

import (
	"errors"

	"github.com/metacubex/mihomo/constant/features"
)

func (h *Hysteria2) reclaimIdleSessions() {
	_ = h.client.CloseWithError(errors.New("idle proxy session"))
}

func (t *Tuic) reclaimIdleSessions() {
	if t.client != nil {
		t.client.CloseIdle()
	}
}

func (t *Tuic) Close() error {
	if features.WithLowMemory {
		t.reclaimIdleSessions()
	}
	return nil
}
