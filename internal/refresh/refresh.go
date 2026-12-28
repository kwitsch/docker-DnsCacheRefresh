// Package refresh repeats DNS queries, so that the answers stay in the cache of the DNS server.
package refresh

import (
	"context"
	"log/slog"
	"time"
)

// Lookup resolves a host name to its addresses, as (*net.Resolver).LookupHost does.
type Lookup func(ctx context.Context, host string) ([]string, error)

// Run looks up all domains, pauses for interval and starts again until ctx is
// done. A failed lookup is logged and tried again in the next round.
func Run(ctx context.Context, lookup Lookup, domains []string, interval time.Duration) {
	for {
		for _, domain := range domains {
			addresses, err := lookup(ctx, domain)

			switch {
			case ctx.Err() != nil:
				return
			case err != nil:
				slog.WarnContext(ctx, "lookup failed", "domain", domain, "error", err)
			default:
				slog.DebugContext(ctx, "lookup", "domain", domain, "addresses", addresses)
			}
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(interval):
		}
	}
}
