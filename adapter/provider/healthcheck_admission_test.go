package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestDeferredHealthProbeKeepsPreviousResult(t *testing.T) {
	url, _ := slowNoContentServer(t)
	proxies := directProxies("first", "deferred")
	hc := NewHealthCheck(proxies, url, 2000, 0, true, nil)
	t.Cleanup(hc.close)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if _, err := proxies[1].URLTest(ctx, url, nil); err != nil {
		t.Fatal(err)
	}
	previous := proxies[1].ExtraDelayHistories()[url].History

	oldHook := NewHealthProbeAdmission
	t.Cleanup(func() { NewHealthProbeAdmission = oldHook })
	calls := 0
	NewHealthProbeAdmission = func() HealthProbeAdmission {
		return func(context.Context) func() {
			calls++
			if calls == 1 {
				return func() {}
			}
			return nil
		}
	}
	hc.check()

	assertTested(t, proxies[:1], url)
	history := proxies[1].ExtraDelayHistories()[url].History
	if len(history) != 1 || history[0] != previous[0] {
		t.Fatal("deferred probe modified delay history")
	}
}

func TestCancelHealthChecksCancelsActiveProbe(t *testing.T) {
	started := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		select {
		case <-r.Context().Done():
		case <-time.After(3 * time.Second):
		}
	}))
	t.Cleanup(server.Close)
	hc := NewHealthCheck(directProxies("active"), server.URL, 10000, 0, true, nil)
	t.Cleanup(hc.close)
	pd := &baseProvider{healthCheck: hc}

	oldHook := NewHealthProbeAdmission
	t.Cleanup(func() { NewHealthProbeAdmission = oldHook })
	released := make(chan struct{})
	NewHealthProbeAdmission = func() HealthProbeAdmission {
		return func(context.Context) func() { return func() { close(released) } }
	}
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		hc.check()
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("probe never started")
	}
	pd.CancelHealthChecks()
	select {
	case <-finished:
	case <-time.After(2 * time.Second):
		t.Fatal("cancelled round did not stop")
	}
	select {
	case <-released:
	default:
		t.Fatal("cancelled probe did not release its slot")
	}
}
