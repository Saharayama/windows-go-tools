package main

import (
	"fmt"
	"io"
	"os"
)

const usage = "Usage: devmode [status|on|off|--help]\n" +
	"Show or change Windows Developer Mode. The default command is status."

type state struct {
	enabled    bool
	configured bool
	managed    bool
}

func (s state) String() string {
	if s.enabled {
		return "ON"
	}
	return "OFF"
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, currentState, setDeveloperMode))
}

func run(args []string, stdout, stderr io.Writer, read func() (state, error), write func(bool) error) int {
	command := "status"
	if len(args) > 0 {
		command = args[0]
	}
	if len(args) > 1 || (command != "status" && command != "on" && command != "off" && command != "--help") {
		fmt.Fprintln(stderr, usage)
		return 1
	}
	if command == "--help" {
		fmt.Fprintln(stdout, usage)
		return 0
	}

	current, err := read()
	if err != nil {
		fmt.Fprintln(stderr, "devmode:", err)
		return 1
	}
	if command == "status" {
		switch {
		case current.managed:
			fmt.Fprintf(stdout, "Developer Mode is %s (managed by Group Policy).\n", current)
		case !current.configured:
			fmt.Fprintln(stdout, "Developer Mode is OFF (local setting not configured).")
		default:
			fmt.Fprintf(stdout, "Developer Mode is %s.\n", current)
		}
		return 0
	}
	if current.managed {
		fmt.Fprintln(stderr, "devmode: Developer Mode is managed by Group Policy. Changes are blocked.")
		return 1
	}
	want := command == "on"
	if current.enabled == want {
		fmt.Fprintf(stdout, "Developer Mode is already %s.\n", current)
		return 0
	}
	if err := write(want); err != nil {
		fmt.Fprintln(stderr, "devmode:", err)
		return 1
	}
	updated, err := read()
	if err != nil {
		fmt.Fprintln(stderr, "devmode: verification failed:", err)
		return 1
	}
	if updated.managed {
		fmt.Fprintln(stderr, "devmode: Developer Mode is now managed by Group Policy.")
		return 1
	}
	if !updated.configured || updated.enabled != want {
		fmt.Fprintln(stderr, "devmode: verification failed: unexpected registry value")
		return 1
	}
	fmt.Fprintf(stdout, "Developer Mode is now %s.\n", updated)
	return 0
}
