package model

import (
	"log"
	"strconv"

	"github.com/pankajjs/ports/internal/types"
	"github.com/shirou/gopsutil/v4/net"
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

	con, err := net.Connections("all")
	if err != nil {
		log.Fatalln(err)
	}

	for _, c := range con {
		if c.Laddr.Port == uint32(port) {
			log.Println(c)
			return
		}
	}
}
