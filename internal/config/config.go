// Package config reads the settings of the service from the environment.
package config

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const prefix = "DCR."

var errMissing = errors.New("is not set")

// Config holds all settings.
type Config struct {
	// Resolver is the DNS server to query: an IP address or a host name with an optional port.
	Resolver string
	// Start is the time the host name of the resolver has to become resolvable.
	Start time.Duration
	// Refresh is the pause between two rounds of queries.
	Refresh time.Duration
	// Verbose enables debug logging.
	Verbose bool
	// Domains are the names to query.
	Domains []string
}

// Load reads the configuration from environ, which has the format of os.Environ.
// The error names every variable that is missing or invalid.
func Load(environ []string) (*Config, error) {
	c := new(Config)
	values := make(map[string]string)

	for _, entry := range environ {
		name, value, _ := strings.Cut(entry, "=")
		value = strings.TrimSpace(value)

		name, ok := strings.CutPrefix(name, prefix)
		if !ok || value == "" {
			continue
		}

		name = strings.ToUpper(name)
		if strings.HasPrefix(name, "DOMAINS[") {
			c.Domains = append(c.Domains, value)
		} else {
			values[name] = value
		}
	}

	var errs []error

	fail := func(name string, err error) {
		if err != nil {
			errs = append(errs, fmt.Errorf("%s%s: %w", prefix, name, err))
		}
	}

	if c.Resolver = values["RESOLVER"]; c.Resolver == "" {
		fail("RESOLVER", errMissing)
	}

	if len(c.Domains) == 0 {
		fail("DOMAINS[n]", errMissing)
	}

	var err error

	c.Start, err = parseDuration(values["START"], 0)
	fail("START", err)

	// Without a pause the service would flood the resolver.
	c.Refresh, err = parseDuration(values["REFRESH"], time.Nanosecond)
	fail("REFRESH", err)

	if verbose := values["VERBOSE"]; verbose != "" {
		c.Verbose, err = strconv.ParseBool(verbose)
		fail("VERBOSE", err)
	}

	if err := errors.Join(errs...); err != nil {
		return nil, err
	}

	return c, nil
}

func parseDuration(value string, minimum time.Duration) (time.Duration, error) {
	if value == "" {
		return 0, errMissing
	}

	d, err := time.ParseDuration(value)
	if err != nil {
		return 0, err
	}

	if d < minimum {
		return 0, fmt.Errorf("%s is too short", value)
	}

	return d, nil
}
