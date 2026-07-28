package main

import (
	"bufio"
	"fmt"
	"io"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Defaults applied when a section leaves a key out.
const (
	DefaultExpect  = 200
	DefaultTimeout = 5 * time.Second
)

// Endpoint is one health target parsed from the config file.
type Endpoint struct {
	Name    string
	URL     string
	Expect  int
	Timeout time.Duration
}

// ParseConfig reads an ini-style endpoint file from r.
func ParseConfig(r io.Reader) ([]Endpoint, error) {
	var (
		out     []Endpoint
		current *Endpoint
		line    int
	)
	flush := func() error {
		if current == nil {
			return nil
		}
		if current.URL == "" {
			return fmt.Errorf("section %q: missing url", current.Name)
		}
		if _, err := url.ParseRequestURI(current.URL); err != nil {
			return fmt.Errorf("section %q: bad url: %w", current.Name, err)
		}
		if current.Expect == 0 {
			current.Expect = DefaultExpect
		}
		if current.Timeout == 0 {
			current.Timeout = DefaultTimeout
		}
		out = append(out, *current)
		current = nil
		return nil
	}

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") || strings.HasPrefix(text, ";") {
			continue
		}
		if strings.HasPrefix(text, "[") && strings.HasSuffix(text, "]") {
			if err := flush(); err != nil {
				return nil, err
			}
			name := strings.TrimSpace(text[1 : len(text)-1])
			if name == "" {
				return nil, fmt.Errorf("line %d: empty section name", line)
			}
			current = &Endpoint{Name: name}
			continue
		}
		key, value, ok := strings.Cut(text, "=")
		if !ok {
			return nil, fmt.Errorf("line %d: expected key = value", line)
		}
		if current == nil {
			return nil, fmt.Errorf("line %d: key outside a section", line)
		}
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "url":
			current.URL = strings.TrimSpace(value)
		case "expect":
			n, err := strconv.Atoi(strings.TrimSpace(value))
			if err != nil {
				return nil, fmt.Errorf("line %d: bad expect: %w", line, err)
			}
			current.Expect = n
		case "timeout":
			d, err := time.ParseDuration(strings.TrimSpace(value))
			if err != nil {
				return nil, fmt.Errorf("line %d: bad timeout: %w", line, err)
			}
			current.Timeout = d
		default:
			return nil, fmt.Errorf("line %d: unknown key %q", line, strings.TrimSpace(key))
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if err := flush(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no endpoints found")
	}
	return out, nil
}

// LoadConfig opens path and parses it.
func LoadConfig(path string) ([]Endpoint, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ParseConfig(f)
}
