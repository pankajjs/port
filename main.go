package main

import (
	"log"
	"os"

	"github.com/pankajjs/ports/internal/model"
	"github.com/pankajjs/ports/internal/utils"
)

func main() {
	log.SetFlags(0)
	args := os.Args

	if len(args) == 1 {
		return
	}

	input := model.CmdInput{Args: args[1:]}
	cmd := utils.CmdFactory(input.Args[0])
	cmd.Execute(input)
}
