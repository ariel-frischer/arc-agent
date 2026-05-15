package main

import (
	"fmt"
	"io"
)

var logoLines = []string{
	"▄▀█ █▀▄ █▀▀   ▄▀█ █▀▀ █▀▀ █▄ █ ▀█▀",
	"█▀█ █▀▄ █▄▄   █▀█ █▄█ ██▄ █ ▀█  █ ",
}

func printLogo(out io.Writer, colorize func(a ...interface{}) string) error {
	for _, line := range logoLines {
		if _, err := fmt.Fprintln(out, colorize(line)); err != nil {
			return err
		}
	}
	return nil
}
