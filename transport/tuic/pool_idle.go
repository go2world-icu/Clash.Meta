package tuic

import (
	"sync"

	list "github.com/bahlo/generic-list-go"
)

func (t *PoolClient) CloseIdle() {
	closeIdleTUIC(&t.tcpClients, &t.tcpClientsMutex)
	closeIdleTUIC(&t.udpClients, &t.udpClientsMutex)
}

func closeIdleTUIC(clients *list.List[Client], mu *sync.Mutex) {
	mu.Lock()
	defer mu.Unlock()
	for entry := clients.Front(); entry != nil; {
		next := entry.Next()
		if entry.Value != nil && entry.Value.OpenStreams() == 0 {
			entry.Value.Close()
			clients.Remove(entry)
		}
		entry = next
	}
}
