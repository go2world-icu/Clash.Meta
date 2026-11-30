package tunnel

import C "github.com/metacubex/mihomo/constant"

// AdmitFlow returns a release for the new flow or nil when capacity is exhausted.
var AdmitFlow func(network string) func()

func admitFlow(network string) func() {
	if AdmitFlow == nil {
		return func() {}
	}
	return AdmitFlow(network)
}

func getOrAdmitUDPSender(key string, makeSender func() C.PacketSender) (C.PacketSender, bool) {
	if AdmitFlow == nil {
		return natTable.GetOrCreate(key, makeSender)
	}
	return natTable.GetOrCreateAdmitted(key, func() func() { return admitFlow("udp") }, makeSender)
}
