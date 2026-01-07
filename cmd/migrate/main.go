package main

import (
	"os"

	"github.com/Jack4Code/bedrock-migrate/pkg/commands"
)

func main() {
	if err := commands.MigrateCommand().Execute(); err != nil {
		os.Exit(1)
	}
}
