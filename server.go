package main

import (
	"crypto/sha256"
	"encoding/hex"
	"log"
	"net"
	"net/netip"
	"sync"
	"sync/atomic"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/ssh"
	"charm.land/wish/v2"
	"charm.land/wish/v2/bubbletea"
	gossh "golang.org/x/crypto/ssh"
)

const (
	maxConnections = 100
	maxPerAddress  = 5
	maxApps        = 30
	loginTimeout   = 10 * time.Second
	maxVisit       = 30 * time.Minute

	// A visitor can claim any window size, and every cell of it takes memory: a full house has to fit the container.
	maxColumns = 100
	maxRows    = 50
)

type contextKey int

const (
	visitKey contextKey = iota
	keylessKey
)

func newServer(addr, hostKey string, site *Site) (*ssh.Server, error) {
	g := newGate(site)
	return wish.NewServer(
		wish.WithAddress(addr),
		wish.WithHostKeyPath(hostKey),
		wish.WithVersion("doormat"),
		wish.WithMaxTimeout(maxVisit),
		wish.WithIdleTimeout(maxIdle+time.Minute), // for connections without an open app
		wish.WithPublicKeyAuth(func(ssh.Context, ssh.PublicKey) bool { return true }),
		// Asks nothing, so visitors without a key get in too. Any key they offered before was not proved.
		wish.WithKeyboardInteractiveAuth(func(ctx ssh.Context, _ gossh.KeyboardInteractiveChallenge) bool {
			ctx.SetValue(keylessKey, true)
			return true
		}),
		func(s *ssh.Server) error {
			s.HandshakeTimeout = loginTimeout
			s.ConnCallback = func(ctx ssh.Context, conn net.Conn) net.Conn {
				v := g.admit(conn)
				if v == nil {
					return nil
				}
				ctx.SetValue(visitKey, v)
				return v
			}
			s.SessionRequestCallback = func(_ ssh.Session, kind string) bool { return kind == "shell" }
			return nil
		},
		// The last one runs first.
		wish.WithMiddleware(bubbletea.MiddlewareWithProgramHandler(g.program), g.welcome),
	)
}

// gate limits connections and apps, and counts who never got as far as the app.
type gate struct {
	site *Site
	apps chan struct{}

	mu    sync.Mutex
	total int
	from  map[netip.Prefix]int
}

func newGate(site *Site) *gate {
	return &gate{site: site, apps: make(chan struct{}, maxApps), from: map[netip.Prefix]int{}}
}

// visit is one connection.
type visit struct {
	net.Conn
	addr    netip.Addr
	leave   func()
	opened  atomic.Bool // the app was shown at least once
	running atomic.Bool
}

func (v *visit) Close() error {
	v.leave()
	return v.Conn.Close()
}

// admit returns nil when there is no room.
func (g *gate) admit(conn net.Conn) *visit {
	v := &visit{Conn: conn}
	if tcp, ok := conn.RemoteAddr().(*net.TCPAddr); ok {
		v.addr = tcp.AddrPort().Addr().Unmap()
	}
	bits := 32
	if v.addr.Is6() {
		bits = 64 // one IPv6 customer owns at least a /64
	}
	network, _ := v.addr.WithZone("").Prefix(bits)

	g.mu.Lock()
	full := g.total >= maxConnections || g.from[network] >= maxPerAddress
	if !full {
		g.total++
		g.from[network]++
	}
	g.mu.Unlock()
	if full {
		g.turnedAway(v)
		return nil
	}

	v.leave = sync.OnceFunc(func() {
		g.mu.Lock()
		g.total--
		if g.from[network]--; g.from[network] == 0 {
			delete(g.from, network)
		}
		g.mu.Unlock()
		if !v.opened.Load() {
			g.turnedAway(v)
		}
	})
	return v
}

// turnedAway skips private addresses: those are health checks and uptime monitors.
func (g *gate) turnedAway(v *visit) {
	if !v.addr.IsLoopback() && !v.addr.IsPrivate() {
		g.site.bots.Add()
		log.Printf("bot from %s", v.addr)
	}
}

func (g *gate) welcome(next ssh.Handler) ssh.Handler {
	return func(s ssh.Session) {
		v := s.Context().Value(visitKey).(*visit)
		if _, _, ok := s.Pty(); !ok {
			wish.Fatalln(s, "This needs a terminal. Try ssh -t.")
			return
		}
		if !v.running.CompareAndSwap(false, true) {
			wish.Fatalln(s, "It is already open in another window.")
			return
		}
		defer v.running.Store(false)
		select {
		case g.apps <- struct{}{}:
			defer func() { <-g.apps }()
		default:
			wish.Fatalln(s, "Full house right now. Try again in a few minutes.")
			return
		}
		v.opened.Store(true)
		log.Printf("visit from %s", v.addr)
		next(s)
		wish.Println(s, "Thanks for stopping by. There is more at https://www.vageesh.in")
	}
}

func (g *gate) program(s ssh.Session) *tea.Program {
	var id string
	if key := s.PublicKey(); key != nil && s.Context().Value(keylessKey) == nil {
		sum := sha256.Sum256(key.Marshal())
		id = hex.EncodeToString(sum[:])
	}
	pty, _, _ := s.Pty()
	size := clampSize(tea.WindowSizeMsg{Width: pty.Window.Width, Height: pty.Window.Height})
	return tea.NewProgram(newApp(g.site, id, s.User()), append(bubbletea.MakeOptions(s),
		tea.WithWindowSize(size.Width, size.Height),
		tea.WithFilter(func(_ tea.Model, msg tea.Msg) tea.Msg {
			switch msg := msg.(type) {
			case tea.SuspendMsg:
				return nil
			case tea.WindowSizeMsg:
				return clampSize(msg)
			}
			return msg
		}),
	)...)
}

// clampSize also fills in 80x24 for clients that do not know their size and send zero.
func clampSize(w tea.WindowSizeMsg) tea.WindowSizeMsg {
	if w.Width <= 0 {
		w.Width = 80
	}
	if w.Height <= 0 {
		w.Height = 24
	}
	return tea.WindowSizeMsg{Width: min(w.Width, maxColumns), Height: min(w.Height, maxRows)}
}
