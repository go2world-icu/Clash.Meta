//go:build ios && cgo

package dns

/*
#cgo LDFLAGS: -lresolv
#include <netdb.h>
#include <resolv.h>

enum { dns_server_count = 16, dns_host_size = 64 };

static int read_dns_servers(char (*hosts)[dns_host_size]) {
	struct __res_state state = {0};
	if (res_ninit(&state) != 0) {
		return -1;
	}
	union res_sockaddr_union servers[dns_server_count];
	int count = res_getservers(&state, servers, dns_server_count);
	res_ndestroy(&state);
	int size = 0;
	for (int i = 0; i < count && i < dns_server_count; i++) {
		const struct sockaddr *address = (const struct sockaddr *)&servers[i];
		if (address->sa_family != AF_INET && address->sa_family != AF_INET6) {
			continue;
		}
		if (getnameinfo(address, address->sa_len, hosts[size], dns_host_size,
		                NULL, 0, NI_NUMERICHOST) == 0) {
			size++;
		}
	}
	return size;
}
*/
import "C"

import (
	"errors"
	"net/netip"
)

func dnsReadConfig() ([]string, error) {
	var hosts [C.dns_server_count][C.dns_host_size]C.char
	count := int(C.read_dns_servers(&hosts[0]))
	if count < 0 {
		return nil, errors.New("could not read the iOS system DNS")
	}
	servers := make([]string, 0, count)
	for i := 0; i < count; i++ {
		addr, err := netip.ParseAddr(C.GoString(&hosts[i][0]))
		if err != nil {
			continue
		}
		addr = addr.Unmap()
		if !addr.IsUnspecified() && !addr.IsLoopback() {
			servers = append(servers, addr.String())
		}
	}
	return servers, nil
}
