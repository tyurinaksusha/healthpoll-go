package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestParseConfigDefaults(t *testing.T) {
	src := "# comment\n[api]\nurl = http://127.0.0.1:9000/healthz\nexpect = 204\ntimeout = 2s\n\n[db]\nurl = http://127.0.0.1:9001/health\n"
	eps, err := ParseConfig(strings.NewReader(src))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(eps) != 2 {
		t.Fatalf("want 2 endpoints, got %d", len(eps))
	}
	if eps[0].Expect != 204 || eps[0].Timeout != 2*time.Second {
		t.Fatalf("explicit values lost: %+v", eps[0])
	}
	if eps[1].Expect != DefaultExpect || eps[1].Timeout != DefaultTimeout {
		t.Fatalf("defaults not applied: %+v", eps[1])
	}
}

func TestParseConfigRejectsBadURL(t *testing.T) {
	src := "[api]\nurl = not-a-url\n"
	if _, err := ParseConfig(strings.NewReader(src)); err == nil {
		t.Fatal("expected an error for a relative url")
	}
}

func TestCheckHealthy(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	res := NewPoller().Check(context.Background(), Endpoint{Name: "api", URL: srv.URL, Expect: 204, Timeout: time.Second})
	if !res.OK || res.Status != 204 {
		t.Fatalf("want healthy 204, got %+v", res)
	}
}

func TestCheckStatusMismatch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	res := NewPoller().Check(context.Background(), Endpoint{Name: "api", URL: srv.URL, Expect: 200, Timeout: time.Second})
	if res.OK || !strings.Contains(res.Err, "want 200") {
		t.Fatalf("want mismatch detail, got %+v", res)
	}
}

func TestCheckTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(150 * time.Millisecond)
	}))
	defer srv.Close()

	res := NewPoller().Check(context.Background(), Endpoint{Name: "slow", URL: srv.URL, Expect: 200, Timeout: 20 * time.Millisecond})
	if res.OK || res.Err != "timeout" {
		t.Fatalf("want timeout, got %+v", res)
	}
}

func TestSummarize(t *testing.T) {
	got := Summarize([]Result{{OK: true}, {OK: false}, {OK: true}})
	if got.Total != 3 || got.OK != 2 {
		t.Fatalf("bad summary: %+v", got)
	}
}
