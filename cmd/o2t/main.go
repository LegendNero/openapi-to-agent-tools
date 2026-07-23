package main

import (
	"os"

	"github.com/legendnero/openapi-to-agent-tools/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
