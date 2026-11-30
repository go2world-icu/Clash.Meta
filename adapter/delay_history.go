package adapter

import (
	"sync/atomic"

	"github.com/metacubex/mihomo/common/queue"
	C "github.com/metacubex/mihomo/constant"
)

type delayHistory struct {
	entries atomic.Pointer[queue.Queue[C.DelayHistory]]
}

func (h *delayHistory) snapshot() []C.DelayHistory {
	if entries := h.entries.Load(); entries != nil {
		if history := entries.Copy(); history != nil {
			return history
		}
	}
	return []C.DelayHistory{}
}

func (h *delayHistory) record(record C.DelayHistory) {
	entries := h.entries.Load()
	if entries == nil {
		h.entries.CompareAndSwap(nil, queue.New[C.DelayHistory](defaultHistoriesNum))
		entries = h.entries.Load()
	}
	entries.Put(record)
	if entries.Len() > defaultHistoriesNum {
		entries.Pop()
	}
}
