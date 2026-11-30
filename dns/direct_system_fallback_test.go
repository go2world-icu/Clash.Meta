package dns

import (
	"context"
	"testing"

	D "github.com/miekg/dns"
)

func TestDirectSystemDNSPrefersSystemAndFallsBack(t *testing.T) {
	system := &answeringClient{address: "system", ip: "198.51.100.1"}
	profile := &Resolver{main: []dnsClient{
		&answeringClient{address: "profile", ip: "198.51.100.2"},
	}}
	custom := &answeringClient{address: "custom", ip: "198.51.100.3"}
	query := new(D.Msg).SetQuestion("direct.example.", D.TypeA)
	for _, test := range []struct {
		upstreams   []dnsClient
		systemIndex int
		want        string
	}{
		{[]dnsClient{system, custom}, 0, "198.51.100.1"},
		{[]dnsClient{failingClient{}}, 0, "198.51.100.2"},
		{[]dnsClient{custom, failingClient{}}, 1, "198.51.100.3"},
	} {
		direct := &Resolver{main: test.upstreams}
		direct.useSystemFallback(profile, test.systemIndex)
		answer, err := direct.ipExchange(context.Background(), query)
		if err != nil {
			t.Fatal(err)
		}
		if got := answer.Answer[0].(*D.A).A.String(); got != test.want {
			t.Errorf("address = %s, want %s", got, test.want)
		}
	}
}
