package main

import (
	"encoding/json"
	"fmt"
	"io"
	"text/tabwriter"
	"time"
)

// Summary is the per-round healthy/total tally.
type Summary struct {
	Total int `json:"total"`
	OK    int `json:"ok"`
}

// Summarize counts healthy probes.
func Summarize(results []Result) Summary {
	s := Summary{Total: len(results)}
	for _, r := range results {
		if r.OK {
			s.OK++
		}
	}
	return s
}

// RenderTable writes one aligned row per endpoint.
func RenderTable(w io.Writer, results []Result) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "NAME\tSTATE\tCODE\tLATENCY\tDETAIL")
	for _, r := range results {
		state := "ok"
		if !r.OK {
			state = "fail"
		}
		code := "-"
		if r.Status != 0 {
			code = fmt.Sprintf("%d", r.Status)
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", r.Name, state, code, shortDur(r.Latency), r.Err)
	}
	return tw.Flush()
}

// RenderJSON writes a whole round as one JSON object.
func RenderJSON(w io.Writer, results []Result) error {
	payload := struct {
		Summary   Summary  `json:"summary"`
		Endpoints []Result `json:"endpoints"`
	}{Summary: Summarize(results), Endpoints: results}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(payload)
}

func shortDur(d time.Duration) string {
	if d <= 0 {
		return "-"
	}
	return d.Round(time.Millisecond).String()
}
