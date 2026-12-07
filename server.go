package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"charm.land/log/v2"
	"charm.land/ssh"
	"charm.land/wish/v2"
	"charm.land/wish/v2/logging"

	wishtea "charm.land/wish/v2/bubbletea"
)

func serveSSH(address string) error {
	if err := os.MkdirAll(".ssh", 0o700); err != nil {
		return fmt.Errorf("create host key directory: %w", err)
	}

	srv, err := wish.NewServer(
		wish.WithAddress(address),
		wish.WithHostKeyPath(".ssh/id_ed25519"),
		wish.WithMiddleware(
			wishtea.Middleware(newSSHModel),
			logging.Middleware(),
		),
	)

	if err != nil {
		log.Error("configure SSH server", "error", err)
	}

	log.Info("Starting SSH server", "address", address)
	return srv.ListenAndServe()
}

func newSSHModel(_ ssh.Session) (tea.Model, []tea.ProgramOption) {
	return model{}, nil
}
