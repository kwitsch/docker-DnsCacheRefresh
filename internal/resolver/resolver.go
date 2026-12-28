// Package resolver provides name resolution through a configured DNS server.
package resolver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strings"
	"time"
)

const (
	dnsPort     = "53"
	dialTimeout = 10 * time.Second
	retryDelay  = time.Second
)

// Resolver sends all queries to one DNS server.
type Resolver struct {
	address  string
	resolver *net.Resolver
}

// New returns a resolver for server, an IP address or a host name with an
// optional port. The host name is looked up with names; an IP address needs none.
func New(server string, names *Resolver) *Resolver {
	address := net.JoinHostPort(split(server))
	dialer := &net.Dialer{Timeout: dialTimeout}

	if names != nil {
		dialer.Resolver = names.resolver
	}

	return &Resolver{
		address: address,
		resolver: &net.Resolver{
			PreferGo: true,
			// The dialer looks up a host name on every call, so the server may change its address.
			Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
				return dialer.DialContext(ctx, network, address)
			},
		},
	}
}

// LookupHost returns the addresses of host.
func (r *Resolver) LookupHost(ctx context.Context, host string) ([]string, error) {
	addresses, err := r.resolver.LookupHost(ctx, host)

	// The standard library names the server from resolv.conf, which was not asked.
	if dnsErr, ok := errors.AsType[*net.DNSError](err); ok {
		named := *dnsErr
		named.Server = r.address
		err = &named
	}

	return addresses, err
}

// Wait returns as soon as names knows the host name of server. It tries at least
// once and gives up after timeout: the container of the DNS server may start
// later than this one.
func Wait(ctx context.Context, server string, names *Resolver, timeout time.Duration) error {
	host, _ := split(server)

	for deadline := time.Now().Add(timeout); ; {
		_, err := names.LookupHost(ctx, host)
		if err == nil {
			return nil
		}

		if !time.Now().Before(deadline) {
			return fmt.Errorf("find resolver: %w", err)
		}

		slog.DebugContext(ctx, "resolver is not available yet", "resolver", host, "error", err)

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(retryDelay):
		}
	}
}

func split(server string) (host, port string) {
	if host, port, err := net.SplitHostPort(server); err == nil {
		return host, port
	}

	return strings.Trim(server, "[]"), dnsPort
}
