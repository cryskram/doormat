// doormat answers SSH with a portfolio instead of a shell.
package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"charm.land/ssh"
)

const usage = `usage: doormat                     run the server
       doormat pending             entries waiting for review (also: approved, rejected)
       doormat approve|reject ID   the first characters of an ID are enough`

func main() {
	addr := cmp.Or(os.Getenv("ADDR"), ":2222")
	dir := cmp.Or(os.Getenv("DATA_DIR"), "data")
	if err := run(os.Args[1:], addr, dir); err != nil {
		fmt.Fprintln(os.Stderr, "doormat:", err)
		os.Exit(1)
	}
}

func run(args []string, addr, dir string) error {
	switch {
	case len(args) == 0:
		return serve(addr, dir)
	case len(args) == 1 && args[0] == "health":
		return health(addr)
	}
	book, err := OpenGuestbook(dir)
	if err != nil {
		return err
	}
	switch {
	case len(args) == 1 && (args[0] == "pending" || args[0] == "approved" || args[0] == "rejected"):
		entries, err := book.List(args[0])
		for _, e := range entries {
			fmt.Printf("%.12s  %s  %s: %s\n", e.ID, e.At.Format(time.DateOnly), e.Name, e.Message)
		}
		return err
	case len(args) == 2 && (args[0] == "approve" || args[0] == "reject"):
		state := map[string]string{"approve": "approved", "reject": "rejected"}[args[0]]
		e, err := book.Move(args[1], state)
		if err == nil {
			fmt.Printf("%s  %s: %s\n", state, e.Name, e.Message)
		}
		return err
	}
	return errors.New(usage)
}

func serve(addr, dir string) error {
	site, err := OpenSite(dir)
	if err != nil {
		return err
	}
	srv, err := newServer(addr, filepath.Join(dir, "hostkey"), site)
	if err != nil {
		return err
	}

	siteCtx, stopSite := context.WithCancel(context.Background())
	siteDone := make(chan struct{})
	go func() {
		site.Run(siteCtx)
		close(siteDone)
	}()
	defer func() {
		stopSite()
		<-siteDone
	}()

	stop, release := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer release()
	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	log.Printf("listening on %s", addr)

	select {
	case err := <-failed:
		return err
	case <-stop.Done():
	}
	// Open apps get the same signal and restore their visitors' screens.
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
		return srv.Close()
	}
	return nil
}

// health checks that the server introduces itself.
func health(addr string) error {
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	conn, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", port), 2*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(2 * time.Second))
	hello := make([]byte, 8)
	if _, err := io.ReadFull(conn, hello); err != nil {
		return err
	}
	if string(hello) != "SSH-2.0-" {
		return fmt.Errorf("unexpected greeting %q", hello)
	}
	return nil
}
