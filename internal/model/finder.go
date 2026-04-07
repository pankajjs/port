package model

import (
	"log"
	"strconv"

	"github.com/pankajjs/ports/internal/types"
	"github.com/pankajjs/ports/internal/utils"
)

type PortFinder struct{}

func (pf *PortFinder) Execute(input types.CmdInput) {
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

	log.Println(c)
}
