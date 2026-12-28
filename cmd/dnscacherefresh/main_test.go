package main

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/kwitsch/docker-DnsCacheRefresh/internal/dnstest"
)

func TestRunRefreshesTheDomainsUntilItIsStopped(t *testing.T) {
	t.Parallel()

	server, names := dnstest.New(t), dnstest.New(t)
	server.Set("cached.example.com", "192.0.2.10")
	names.Set("dns.example.com", "127.0.0.1")

	_, port, err := net.SplitHostPort(server.Addr)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	code := make(chan int, 1)

	go func() {
		code <- run(ctx, []string{
			"DCR.RESOLVER=dns.example.com:" + port,
			"DCR.START=10s",
			"DCR.REFRESH=10ms",
			"DCR.VERBOSE=true",
			"DCR.DOMAINS[0]=unknown.example.com",
			"DCR.DOMAINS[1]=cached.example.com",
		}, names.Addr)
	}()

	for deadline := time.Now().Add(10 * time.Second); server.Queries("cached.example.com") < 3; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the domain was not refreshed")
		}
	}

	cancel()

	if got := <-code; got != 0 {
		t.Errorf("exit code %d", got)
	}
}

func TestRunExitCodes(t *testing.T) {
	t.Parallel()

	names := dnstest.New(t)
	stopped, cancel := context.WithCancel(t.Context())
	cancel()

	unknownResolver := []string{
		"DCR.RESOLVER=unknown.example.com",
		"DCR.START=0s",
		"DCR.REFRESH=1h",
		"DCR.DOMAINS[0]=example.com",
	}

	for name, test := range map[string]struct {
		ctx     context.Context
		environ []string
		want    int
	}{
		"invalid configuration":     {t.Context(), nil, 2},
		"unknown resolver":          {t.Context(), unknownResolver, 3},
		"stopped before the lookup": {stopped, unknownResolver, 0},
	} {
		if got := run(test.ctx, test.environ, names.Addr); got != test.want {
			t.Errorf("%s: got exit code %d, want %d", name, got, test.want)
		}
	}
}
