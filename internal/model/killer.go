package model

import (
	"log"
	"strconv"

	"github.com/pankajjs/ports/internal/types"
	"github.com/pankajjs/ports/internal/utils"
)

type Killer struct{}

func (k *Killer) Execute(input types.CmdInput) {
	args := input.Args
	if len(args) != 2 {
		log.Fatalln("Missing PORT")
	}

	port, err := strconv.ParseUint(args[1], 10, 32)
	if err != nil {
		log.Fatalln("Invalid PORT")
	}

	c, err := utils.GetConnection(uint32(port))
	if err != nil {
		log.Fatalln(err)
	}

	p, err := utils.GetProcess(c.Pid)
	if err != nil {
		log.Fatalln(err)
	}

	p.Kill()
}
