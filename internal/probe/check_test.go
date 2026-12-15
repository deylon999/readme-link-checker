package probe

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCheckReturnsStatus(t *testing.T) {
	tests := []struct {
		name   string
		status int
	}{
		{name: "OK", status: http.StatusOK},
		{name: "NotFound", status: http.StatusNotFound},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(testCase.status)
			}))
			defer server.Close()

			checker := New(5 * time.Second)
			ctx := context.Background()

			status, _, err := checker.Check(ctx, server.URL)
			if err != nil {
				t.Fatalf("Check вернула ошибку: %v", err)
			}

			if status != testCase.status {
				t.Fatalf("Check вернула %d, ожидали %d", status, testCase.status)
			}
		})
	}
}

func TestCheckFollowsRedirect(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/old":
			http.Redirect(w, r, "/new", http.StatusFound)
		case "/new":
			w.WriteHeader(http.StatusOK)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	checker := New(5 * time.Second)
	ctx := context.Background()

	status, finalURL, err := checker.Check(ctx, server.URL+"/old")

	if err != nil {
		t.Fatalf("Check вернул ошибку: %v", err)
	}

	if status != http.StatusOK {
		t.Fatalf("Check вернула %d, ожидали %d", status, http.StatusOK)
	}

	want := server.URL + "/new"
	if finalURL != want {
		t.Fatalf("Check вернула %q, ожидали %q", finalURL, want)
	}
}

func TestCheckReturnsTimeoutError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
	}))
	defer server.Close()

	checker := New(100 * time.Millisecond)
	ctx := context.Background()

	_, _, err := checker.Check(ctx, server.URL)
	if err == nil {
		t.Fatalf("Check вернула nil, ожидали Timeout")
	}

	var timeoutErr net.Error
	if !errors.As(err, &timeoutErr) || !timeoutErr.Timeout() {
		t.Fatalf("Получили %v, ожидали timeout-ошибку", err)
	}
}

func TestCheckStopsWhenContextCanceled(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(300 * time.Millisecond)
	}))
	defer server.Close()

	checker := New(5 * time.Second)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, _, err := checker.Check(ctx, server.URL)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("получили %v, ожидали context.Canceled", err)
	}
}
