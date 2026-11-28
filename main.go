package main

import (
	"os"

	"github.com/hanzxtf/hodoo/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
