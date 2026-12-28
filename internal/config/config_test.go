package config

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

// environ returns a complete environment with the given entries added or replaced.
func environ(entries ...string) []string {
	return append([]string{
		"PATH=/bin",
		"DCR.RESOLVER=unbound",
		"DCR.START=10s",
		"DCR.REFRESH=2h",
		"DCR.DOMAINS[0]=github.com",
	}, entries...)
}

func TestLoad(t *testing.T) {
	t.Parallel()

	got, err := Load(environ(
		"DCR.Resolver= unbound:5353 ",
		"DCR.VERBOSE=True",
		"DCR.DOMAINS[1]=",
		"DCR.domains[7]=hub.docker.com",
		"DCR.UNKNOWN=value",
		"OTHER.RESOLVER=ignored",
	))
	if err != nil {
		t.Fatal(err)
	}

	want := &Config{
		Resolver: "unbound:5353",
		Start:    10 * time.Second,
		Refresh:  2 * time.Hour,
		Verbose:  true,
		Domains:  []string{"github.com", "hub.docker.com"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestVerboseIsOffUnlessItIsTrue(t *testing.T) {
	t.Parallel()

	for entry, want := range map[string]bool{
		"DCR.VERBOSE=true":  true,
		"DCR.VERBOSE=1":     true,
		"DCR.VERBOSE=false": false,
		"DCR.VERBOSE=0":     false,
		"DCR.VERBOSE=":      false,
		"OTHER=true":        false,
	} {
		c, err := Load(environ(entry))
		if err != nil {
			t.Errorf("%s: %v", entry, err)
			continue
		}

		if c.Verbose != want {
			t.Errorf("%s: got %t, want %t", entry, c.Verbose, want)
		}
	}
}

func TestStartMayBeZero(t *testing.T) {
	t.Parallel()

	if _, err := Load(environ("DCR.START=0s")); err != nil {
		t.Error(err)
	}
}

func TestInvalidValueIsNamed(t *testing.T) {
	t.Parallel()

	for entry, name := range map[string]string{
		"DCR.START=10":    "DCR.START",
		"DCR.START=-1s":   "DCR.START",
		"DCR.REFRESH=2":   "DCR.REFRESH",
		"DCR.REFRESH=0s":  "DCR.REFRESH",
		"DCR.REFRESH=-1h": "DCR.REFRESH",
		"DCR.VERBOSE=yes": "DCR.VERBOSE",
	} {
		_, err := Load(environ(entry))
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: got error %v", entry, err)
		}
	}
}

func TestEveryMissingSettingIsNamed(t *testing.T) {
	t.Parallel()

	_, err := Load([]string{"DCR.RESOLVER=", "DCR.DOMAINS[0]= "})
	if err == nil {
		t.Fatal("no error")
	}

	for _, name := range []string{"DCR.RESOLVER", "DCR.START", "DCR.REFRESH", "DCR.DOMAINS[n]"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("%s is not named in %q", name, err)
		}
	}
}
