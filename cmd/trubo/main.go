package main

import (
	"errors"
	"fmt"
	"os"
	"trubo-lang/internal/driver"
)

var (
	errUsage = errors.New("usage: trubo run <file.trb>")
)

func main() {
	err := run(os.Args)
	if err != nil {
		fmt.Fprintln(os.Stderr, "trubo:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) != 3 {
		return errUsage
	}
	switch args[1] {
	case "run":
		src, err := os.ReadFile(args[2])
		if err != nil {
			return err
		}
		return driver.Run(src, os.Stdout)
	default:
		return errUsage
	}
}
