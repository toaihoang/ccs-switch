// Command ccs switches Claude Code (CLI and VS Code) between saved accounts.
package main

import (
	"os"

	"claude-switch/internal/cli"
)

// version is set at build time: go build -ldflags "-X main.version=1.2.0".
var version = "dev"

func main() {
	os.Exit(cli.Main(os.Args[1:], version))
}
