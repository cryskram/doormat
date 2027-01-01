package main

import (
	"errors"
	"io/fs"
	"sync"
)

// Bots counts the connections that never opened the app, across restarts.
type Bots struct {
	path string

	mu    sync.Mutex
	saved tally
	tally tally
}

type tally struct {
	Count int `json:"count"`
}

func OpenBots(path string) (*Bots, error) {
	b := &Bots{path: path}
	if err := readJSON(path, &b.tally); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	b.saved = b.tally
	return b, nil
}

func (b *Bots) Add() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.tally.Count++
}

func (b *Bots) Total() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.tally.Count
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
