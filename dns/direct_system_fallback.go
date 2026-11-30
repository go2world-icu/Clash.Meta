package dns

import (
	"context"
	"runtime"
	"time"

	D "github.com/miekg/dns"
)

const directSystemDNSTimeout = time.Second

type directSystemClient struct{ dnsClient }

func (c directSystemClient) ExchangeContext(ctx context.Context, msg *D.Msg) (*D.Msg, error) {
	ctx, cancel := context.WithTimeout(ctx, directSystemDNSTimeout)
	defer cancel()
	return c.dnsClient.ExchangeContext(ctx, msg)
}

func applyPlatformDirectDNSFallback(direct, profile *Resolver, servers []NameServer) {
	if runtime.GOOS != "ios" {
		return
	}
	for i, server := range servers {
		if server.Net == "system" {
			direct.useSystemFallback(profile, i)
			return
		}
	}
}

func (r *Resolver) useSystemFallback(profile *Resolver, index int) {
	r.fallback = append(append([]dnsClient(nil), r.main[:index]...), r.main[index+1:]...)
	if len(r.fallback) == 0 {
		r.fallback = profile.main
	}
	r.main = []dnsClient{directSystemClient{r.main[index]}}
	r.fallbackLazyQuery = true
}
