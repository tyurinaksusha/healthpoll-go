package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Result captures one probe of one endpoint.
type Result struct {
	Name    string        `json:"name"`
	URL     string        `json:"url"`
	Status  int           `json:"status"`
	Latency time.Duration `json:"latency_ns"`
	OK      bool          `json:"ok"`
	Err     string        `json:"error,omitempty"`
}

// Poller probes endpoints with a shared HTTP client.
type Poller struct {
	Client *http.Client
	Now    func() time.Time
}

// NewPoller returns a poller tuned for short, frequent probes.
func NewPoller() *Poller {
	return &Poller{
		Client: &http.Client{
			Transport: &http.Transport{
				MaxIdleConnsPerHost: 4,
				IdleConnTimeout:     30 * time.Second,
				DisableCompression:  true,
			},
		},
		Now: time.Now,
	}
}

// Check probes one endpoint and reports transport errors instead of failing.
func (p *Poller) Check(ctx context.Context, ep Endpoint) Result {
	res := Result{Name: ep.Name, URL: ep.URL}
	reqCtx, cancel := context.WithTimeout(ctx, ep.Timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, ep.URL, nil)
	if err != nil {
		res.Err = trimErr(err)
		return res
	}
	req.Header.Set("User-Agent", "healthpoll/1.0")

	start := p.Now()
	resp, err := p.Client.Do(req)
	res.Latency = p.Now().Sub(start)
	if err != nil {
		res.Err = trimErr(err)
		return res
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))

	res.Status = resp.StatusCode
	res.OK = resp.StatusCode == ep.Expect
	if !res.OK {
		res.Err = fmt.Sprintf("want %d", ep.Expect)
	}
	return res
}

func trimErr(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return "timeout"
	}
	msg := err.Error()
	if len(msg) > 90 {
		msg = msg[:90] + "..."
	}
	return msg
}
