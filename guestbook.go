package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	maxName    = 24
	maxMessage = 80
	maxPending = 200
)

var (
	states = []string{"pending", "approved", "rejected"}

	errSigned = errors.New("this key has already signed")
	errFull   = errors.New("too many entries are waiting for review, try again later")
	errEmpty  = errors.New("the message is empty")
)

type Entry struct {
	ID      string    `json:"-"`
	Name    string    `json:"name"`
	Message string    `json:"message"`
	At      time.Time `json:"at"`
}

// Guestbook keeps one file per key, in a folder named after the entry's state.
type Guestbook struct {
	dir string
	mu  sync.Mutex
}

func OpenGuestbook(dir string) (*Guestbook, error) {
	for _, state := range states {
		if err := os.MkdirAll(filepath.Join(dir, state), 0o700); err != nil {
			return nil, err
		}
	}
	return &Guestbook{dir: dir}, nil
}

func (g *Guestbook) path(state, id string) string {
	return filepath.Join(g.dir, state, id+".json")
}

func (g *Guestbook) Signed(id string) bool {
	return slices.ContainsFunc(states, func(state string) bool {
		_, err := os.Stat(g.path(state, id))
		return err == nil
	})
}

func (g *Guestbook) Sign(id, name, message string) error {
	e := Entry{Name: clean(name, maxName), Message: clean(message, maxMessage), At: time.Now().UTC()}
	if e.Message == "" {
		return errEmpty
	}
	if e.Name == "" {
		e.Name = "a stranger"
	}

	g.mu.Lock()
	defer g.mu.Unlock()
	if g.Signed(id) {
		return errSigned
	}
	waiting, err := os.ReadDir(filepath.Join(g.dir, "pending"))
	if err != nil {
		return err
	}
	if len(waiting) >= maxPending {
		return errFull
	}
	return writeJSON(g.path("pending", id), e)
}

// List returns the readable entries, newest first, along with an error for any it could not read.
func (g *Guestbook) List(state string) ([]Entry, error) {
	files, err := filepath.Glob(g.path(state, "*"))
	if err != nil {
		return nil, err
	}
	var entries []Entry
	var errs []error
	for _, file := range files {
		e := Entry{ID: strings.TrimSuffix(filepath.Base(file), ".json")}
		if err := readJSON(file, &e); err != nil {
			errs = append(errs, err)
			continue
		}
		entries = append(entries, e)
	}
	slices.SortFunc(entries, func(a, b Entry) int { return b.At.Compare(a.At) })
	return entries, errors.Join(errs...)
}

// Move puts the one entry whose ID starts with prefix into another state.
func (g *Guestbook) Move(prefix, to string) (Entry, error) {
	var found []Entry
	var from string
	for _, state := range states {
		if state == to || prefix == "" {
			continue
		}
		entries, err := g.List(state)
		if err != nil {
			return Entry{}, err
		}
		for _, e := range entries {
			if strings.HasPrefix(e.ID, prefix) {
				found, from = append(found, e), state
			}
		}
	}
	if len(found) != 1 {
		return Entry{}, fmt.Errorf("%d entries match %q, need exactly one", len(found), prefix)
	}
	return found[0], os.Rename(g.path(from, found[0].ID), g.path(to, found[0].ID))
}

// clean keeps printable text only: entries are shown in other people's terminals, including the reviewer's.
func clean(s string, limit int) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return ' '
		case r == utf8.RuneError || !unicode.IsPrint(r):
			return -1
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > limit {
		s = strings.TrimSpace(string(r[:limit]))
	}
	return s
}

func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// writeJSON replaces the file in one step, so a reader never sees half of it.
func writeJSON(path string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
