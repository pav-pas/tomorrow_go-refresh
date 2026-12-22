package main

import (
	"os"

	"go-refresh/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:]))
}
