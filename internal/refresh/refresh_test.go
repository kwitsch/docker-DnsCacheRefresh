package refresh

import (
	"context"
	"errors"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

func TestRunQueriesEveryDomainInEachRound(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 150*time.Minute)
		defer cancel()

		start := time.Now()

		var got []string

		Run(ctx, func(_ context.Context, domain string) ([]string, error) {
			got = append(got, time.Since(start).String()+" "+domain)
			if domain == "broken.example.com" {
				return nil, errors.New("no such host")
			}

			return []string{"192.0.2.1"}, nil
		}, []string{"broken.example.com", "example.com"}, time.Hour)

		want := []string{
			"0s broken.example.com", "0s example.com",
			"1h0m0s broken.example.com", "1h0m0s example.com",
			"2h0m0s broken.example.com", "2h0m0s example.com",
		}
		if !slices.Equal(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}

		if elapsed := time.Since(start); elapsed != 150*time.Minute {
			t.Errorf("ended after %s", elapsed)
		}
	})
}

func TestRunStopsWithinARound(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	queries := 0

	Run(ctx, func(ctx context.Context, _ string) ([]string, error) {
		queries++

		cancel()

		return nil, ctx.Err()
	}, []string{"a.example.com", "b.example.com"}, time.Hour)

	if queries != 1 {
		t.Errorf("got %d queries, want 1", queries)
	}
}
