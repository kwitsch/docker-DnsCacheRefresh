package resolver

import (
	"context"
	"net"
	"slices"
	"testing"
	"time"

	"github.com/kwitsch/docker-DnsCacheRefresh/internal/dnstest"
)

func TestSplit(t *testing.T) {
	t.Parallel()

	for server, want := range map[string][2]string{
		"9.9.9.9":        {"9.9.9.9", "53"},
		"9.9.9.9:5353":   {"9.9.9.9", "5353"},
		"unbound":        {"unbound", "53"},
		"unbound:5353":   {"unbound", "5353"},
		"2620:fe::fe":    {"2620:fe::fe", "53"},
		"[2620:fe::fe]":  {"2620:fe::fe", "53"},
		"[2620:fe::1]:5": {"2620:fe::1", "5"},
	} {
		if host, port := split(server); host != want[0] || port != want[1] {
			t.Errorf("split(%q): got %q, %q, want %q", server, host, port, want)
		}
	}
}

func TestLookupHostAsksTheServer(t *testing.T) {
	t.Parallel()

	server := dnstest.New(t)
	server.Set("cached.example.com", "192.0.2.10")

	got, err := New(server.Addr, nil).LookupHost(t.Context(), "cached.example.com")
	if err != nil {
		t.Fatal(err)
	}

	if want := []string{"192.0.2.10"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}

	_, err = New(server.Addr, nil).LookupHost(t.Context(), "unknown.example.com")
	if want := "lookup unknown.example.com on " + server.Addr + ": no such host"; err == nil || err.Error() != want {
		t.Errorf("got error %v, want %s", err, want)
	}
}

// A DNS server that is restarted, for example as a container, can get another address.
func TestNewFollowsTheAddressOfTheServer(t *testing.T) {
	t.Parallel()

	server, names := dnstest.New(t), dnstest.New(t)
	server.Set("cached.example.com", "192.0.2.10")

	_, port, err := net.SplitHostPort(server.Addr)
	if err != nil {
		t.Fatal(err)
	}

	names.Set("dns.example.com", "127.0.0.2") // nothing listens there

	r := New("dns.example.com:"+port, New(names.Addr, nil))

	if _, err := r.LookupHost(t.Context(), "cached.example.com"); err == nil {
		t.Fatal("lookup at the old address gave no error")
	}

	names.Set("dns.example.com", "127.0.0.1")

	if _, err := r.LookupHost(t.Context(), "cached.example.com"); err != nil {
		t.Error(err)
	}
}

func TestWait(t *testing.T) {
	t.Parallel()

	names := dnstest.New(t)
	names.Set("dns.example.com", "192.0.2.1")
	r := New(names.Addr, nil)

	// Without any time to wait there is still one attempt.
	for _, server := range []string{"192.0.2.1", "192.0.2.1:5353", "2001:db8::1", "dns.example.com", "dns.example.com:5353"} {
		if err := Wait(t.Context(), server, r, 0); err != nil {
			t.Errorf("Wait(%q): %v", server, err)
		}
	}

	if err := Wait(t.Context(), "unknown.example.com", r, 0); err == nil {
		t.Error("unknown host name gave no error")
	}
}

func TestWaitTriesAgain(t *testing.T) {
	t.Parallel()

	names := dnstest.New(t)

	time.AfterFunc(retryDelay/2, func() { names.Set("dns.example.com", "192.0.2.1") })

	if err := Wait(t.Context(), "dns.example.com", New(names.Addr, nil), time.Minute); err != nil {
		t.Error(err)
	}
}

func TestWaitStopsWithTheContext(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()

	start := time.Now()
	if err := Wait(ctx, "unknown.example.com", New(dnstest.New(t).Addr, nil), time.Hour); err == nil {
		t.Error("no error")
	}

	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("stopped after %s", elapsed)
	}
}
