package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"time"
)

const statusURL = "https://nightjar.vageesh.in/api/status"

// Status holds the latest answer of Nightjar's public status page, shared by all visitors.
type Status struct {
	url   string
	marks atomic.Pointer[map[string]string]
}

// Of returns "up", "down" or "unknown". A failed fetch makes everything unknown.
func (s *Status) Of(name string) string {
	if marks := s.marks.Load(); marks != nil {
		if mark := (*marks)[name]; mark == "up" || mark == "down" {
			return mark
		}
	}
	return "unknown"
}

func (s *Status) Refresh(ctx context.Context) error {
	marks, err := s.fetch(ctx)
	s.marks.Store(&marks)
	return err
}

func (s *Status) fetch(ctx context.Context) (map[string]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.url, nil)
	if err != nil {
		return nil, err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status page answered %s", res.Status)
	}
	var page struct {
		Monitors []struct{ Name, Status string }
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&page); err != nil {
		return nil, err
	}
	if len(page.Monitors) == 0 {
		return nil, errors.New("status page lists no monitors")
	}
	// Nightjar does not watch itself: that it answered is its mark.
	marks := map[string]string{"nightjar": "up"}
	for _, m := range page.Monitors {
		marks[strings.ToLower(m.Name)] = m.Status
	}
	return marks, nil
}
