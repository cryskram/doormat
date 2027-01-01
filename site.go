package main

import (
	"context"
	"log"
	"path/filepath"
	"sync/atomic"
	"time"
)

// Site is what all visitors share.
type Site struct {
	book    *Guestbook
	bots    *Bots
	status  *Status
	entries atomic.Pointer[[]Entry]
}

func OpenSite(dir string) (*Site, error) {
	book, err := OpenGuestbook(dir)
	if err != nil {
		return nil, err
	}
	bots, err := OpenBots(filepath.Join(dir, "bots.json"))
	if err != nil {
		return nil, err
	}
	return &Site{book: book, bots: bots, status: &Status{url: statusURL}}, nil
}

// Entries returns the approved entries as of the last reload, newest first.
func (s *Site) Entries() []Entry {
	if entries := s.entries.Load(); entries != nil {
		return *entries
	}
	return nil
}

func (s *Site) loadEntries() error {
	entries, err := s.book.List("approved")
	s.entries.Store(&entries)
	return err
}

// Run keeps the shared data fresh until ctx ends, then saves the bot count a last time.
func (s *Site) Run(ctx context.Context) {
	every := time.NewTicker(30 * time.Second)
	defer every.Stop()
	for {
		if err := s.loadEntries(); err != nil {
			log.Printf("guestbook: %v", err)
		}
		if err := s.status.Refresh(ctx); err != nil && ctx.Err() == nil {
			log.Printf("status: %v", err)
		}
		if err := s.bots.Save(); err != nil {
			log.Printf("bot count: %v", err)
		}
		select {
		case <-ctx.Done():
			if err := s.bots.Save(); err != nil {
				log.Printf("bot count: %v", err)
			}
			return
		case <-every.C:
		}
	}
}
