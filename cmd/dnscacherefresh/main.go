// Command dnscacherefresh queries a DNS server for a list of domains at a fixed interval.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/kwitsch/docker-DnsCacheRefresh/internal/config"
	"github.com/kwitsch/docker-DnsCacheRefresh/internal/refresh"
	"github.com/kwitsch/docker-DnsCacheRefresh/internal/resolver"
)

const (
	// dockerDNS is the DNS server that Docker provides in user-defined networks. It knows the names of the services.
	dockerDNS = "127.0.0.11"

	exitConfig   = 2
	exitResolver = 3
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := run(ctx, os.Environ(), dockerDNS)

	stop()
	os.Exit(code)
}

// run queries the domains configured in environ until ctx is done and returns the
// exit code. The host name of the resolver is looked up at the DNS server names.
func run(ctx context.Context, environ []string, names string) int {
	cfg, err := config.Load(environ)
	if err != nil {
		slog.Error("invalid configuration", "error", err)
		return exitConfig
	}

	if cfg.Verbose {
		slog.SetLogLoggerLevel(slog.LevelDebug)
	}

	slog.Info("service started", "resolver", cfg.Resolver, "refresh", cfg.Refresh.String(), "domains", len(cfg.Domains))

	namesResolver := resolver.New(names, nil)

	if err := resolver.Wait(ctx, cfg.Resolver, namesResolver, cfg.Start); err != nil {
		if ctx.Err() != nil {
			return 0
		}

		slog.Error("resolver is not available", "error", err)

		return exitResolver
	}

	refresh.Run(ctx, resolver.New(cfg.Resolver, namesResolver).LookupHost, cfg.Domains, cfg.Refresh)

	return 0
}
