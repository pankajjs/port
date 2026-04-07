package main

import (
	"log"
	"os"

	"github.com/pankajjs/port/internal/factory"
	"github.com/pankajjs/port/internal/types"
)

func main() {
	log.SetFlags(0)
	args := os.Args

	if len(args) == 1 {
		return
	}

	input := types.CmdInput{Args: args[1:]}
	cmd := factory.CmdFactory(input.Args[0])
	cmd.Execute(input)
}
