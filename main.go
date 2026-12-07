package main

import (
	"flag"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
)

func main() {
	serve := flag.Bool("ssh", false, "serve over SSH")
	listen := flag.String("listen", "127.0.0.1:23234", "SSH listen address")
	flag.Parse()

	var err error
	if *serve {
		err = serveSSH(*listen)
	} else {
		_, err = tea.NewProgram(model{}).Run()
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
