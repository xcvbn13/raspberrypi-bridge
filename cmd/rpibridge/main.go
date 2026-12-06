package main

import (
	"fmt"
	"os"

	"github.com/xcvbn13/raspberrypi-bridge/internal/agent"
	"github.com/xcvbn13/raspberrypi-bridge/internal/server"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	switch os.Args[1] {
	case "server":
		server.Run()
	case "agent":
		agent.Run(os.Args[2:])
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `RaspBerryPi-Bridge

  rpibridge server                 Run the web/relay server
  rpibridge agent --token <t> --server <url>   Enroll this Pi
  rpibridge agent                  Connect using the saved config

Agent flags: --config, --server, --token, --name, --vnc-addr, --shell, --shell-user, --file-root`)
	os.Exit(2)
}
