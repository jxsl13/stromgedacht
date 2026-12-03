package client

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"
)

type defaultContextRoundTripper func(*http.Request) (*http.Response, error)

func (f defaultContextRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestClientDefaultContext(t *testing.T) {
	defaultCtx, cancel := context.WithCancel(context.Background())
	cancel()

	liveContext := errors.New("request context is not canceled")
	client, err := New(WithContext(defaultCtx), WithHTTPClient(&http.Client{
		Transport: defaultContextRoundTripper(func(req *http.Request) (*http.Response, error) {
			if err := req.Context().Err(); err != nil {
				return nil, err
			}
			return nil, liveContext
		}),
	}))
	if err != nil {
		t.Fatal(err)
	}

	const zip = "70173"
	now := time.Now()
	t.Run("now", func(t *testing.T) {
		if _, err := client.GetNow(zip); !errors.Is(err, context.Canceled) {
			t.Fatalf("GetNow error = %v, want context.Canceled", err)
		}
	})
	t.Run("states", func(t *testing.T) {
		if _, err := client.GetStates(zip, now, now); !errors.Is(err, context.Canceled) {
			t.Fatalf("GetStates error = %v, want context.Canceled", err)
		}
	})
	t.Run("forecast", func(t *testing.T) {
		if _, err := client.GetForecast(zip, time.Time{}, time.Time{}); !errors.Is(err, context.Canceled) {
			t.Fatalf("GetForecast error = %v, want context.Canceled", err)
		}
	})
	t.Run("explicit context overrides default", func(t *testing.T) {
		if _, err := client.GetNowContext(context.Background(), zip); !errors.Is(err, liveContext) {
			t.Fatalf("GetNowContext error = %v, want uncanceled explicit context", err)
		}
	})
}
