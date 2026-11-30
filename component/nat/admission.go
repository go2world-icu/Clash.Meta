package nat

import C "github.com/metacubex/mihomo/constant"

func (t *Table) GetOrCreateAdmitted(key string, admit func() func(), makeSender func() C.PacketSender) (C.PacketSender, bool) {
	item, loaded := t.mapping.LoadOrCompute(key, func() (*entry, bool) {
		release := admit()
		if release == nil {
			return nil, true
		}
		sender := makeSender()
		if sender == nil {
			release()
			return nil, true
		}
		return &entry{PacketSender: sender, release: release}, false
	})
	if item == nil {
		return nil, false
	}
	return item.PacketSender, loaded
}
