package nat

import (
	"sync"
	"sync/atomic"
	"testing"

	C "github.com/metacubex/mihomo/constant"
)

type testPacketSender struct{ C.PacketSender }

func TestAdmittedSenderReleasesOnceWhenDeleted(t *testing.T) {
	table := New()
	sender := &testPacketSender{}
	var acquired, released atomic.Int32
	admit := func() func() {
		acquired.Add(1)
		return func() { released.Add(1) }
	}
	makeSender := func() C.PacketSender { return sender }

	if got, loaded := table.GetOrCreateAdmitted("flow", admit, makeSender); got != sender || loaded {
		t.Fatal("new flow was not admitted")
	}
	if got, loaded := table.GetOrCreateAdmitted("flow", admit, makeSender); got != sender || !loaded || acquired.Load() != 1 {
		t.Fatal("existing flow acquired another slot")
	}
	var deletes sync.WaitGroup
	for i := 0; i < 2; i++ {
		deletes.Add(1)
		go func() {
			defer deletes.Done()
			table.Delete("flow")
		}()
	}
	deletes.Wait()
	if released.Load() != 1 {
		t.Fatalf("released %d times, want 1", released.Load())
	}
}

func TestRejectedSenderDoesNotCreateNATEntry(t *testing.T) {
	table := New()
	if got, loaded := table.GetOrCreateAdmitted("flow", func() func() { return nil }, func() C.PacketSender {
		t.Fatal("rejected flow tried to create a sender")
		return nil
	}); got != nil || loaded {
		t.Fatal("rejected flow reported a sender")
	}
	sender := &testPacketSender{}
	if got, loaded := table.GetOrCreate("flow", func() C.PacketSender { return sender }); got != sender || loaded {
		t.Fatal("rejected flow left a NAT entry")
	}
}
