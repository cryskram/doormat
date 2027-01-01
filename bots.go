package main

import (
	"errors"
	"io/fs"
	"sync"
	"time"
)

// Bots counts today's connections that never opened the app. Days are UTC.
type Bots struct {
	path string
	now  func() time.Time

	mu    sync.Mutex
	saved tally
	tally tally
}

type tally struct {
	Day   string `json:"day"`
	Count int    `json:"count"`
}

func OpenBots(path string) (*Bots, error) {
	b := &Bots{path: path, now: time.Now}
	if err := readJSON(path, &b.tally); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	b.saved = b.tally
	return b, nil
}

func (b *Bots) today() *tally {
	if day := b.now().UTC().Format(time.DateOnly); b.tally.Day != day {
		b.tally = tally{Day: day}
	}
	return &b.tally
}

func (b *Bots) Add() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.today().Count++
}

func (b *Bots) Today() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.today().Count
}

func (b *Bots) Save() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.tally == b.saved {
		return nil
	}
	if err := writeJSON(b.path, b.tally); err != nil {
		return err
	}
	b.saved = b.tally
	return nil
}
