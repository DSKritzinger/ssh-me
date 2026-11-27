package main

import (
	"fmt"
	"net"
	"os"

	tea "charm.land/bubbletea/v2"
	"charm.land/log/v2"
	"charm.land/ssh"
	"charm.land/wish/v2"
	"charm.land/wish/v2/logging"

	wishtea "charm.land/wish/v2/bubbletea"
)

const (
	host = "127.0.0.1"
	port = "23234"
)

func serveSSH() error {
	if err := os.MkdirAll(".ssh", 0o700); err != nil {
		return fmt.Errorf("create host key directory: %w", err)
	}

	srv, err := wish.NewServer(
		wish.WithAddress(net.JoinHostPort(host, port)),
		wish.WithHostKeyPath(".ssh/id_ed25519"),
		wish.WithMiddleware(
			wishtea.Middleware(newSSHModel),
			logging.Middleware(),
		),
	)

	if err != nil {
		log.Error("configure SSH server", "error", err)
	}

	log.Info("Starting SSH server", "host", host, "port", port)
	return srv.ListenAndServe()
}

func newSSHModel(_ ssh.Session) (tea.Model, []tea.ProgramOption) {
	return model{}, nil
}
