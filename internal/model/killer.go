package model

import (
	"log"
	"strconv"

	"github.com/shirou/gopsutil/v4/net"
	"github.com/shirou/gopsutil/v4/process"
)

type Killer struct{}

func (k *Killer) Execute(input CmdInput) {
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

			ps, err := process.Processes()
			if err != nil {
				log.Fatalln(err)
			}

			for _, p := range ps {
				if p.Pid == c.Pid {
					p.Kill()
					return
				}
			}
			return
		}
	}
}
