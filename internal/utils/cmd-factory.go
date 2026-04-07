package utils

import (
	"log"

	m "github.com/pankajjs/ports/internal/model"
)

func CmdFactory(name string) Cmd {
	switch name {
	case string(m.FIND), string(m.FIND_FLAG):
		return &m.PortFinder{}
	case string(m.KILL), string(m.KILL_FLAG):
		return &m.Killer{}
	default:
		log.Fatalln("Unknown command")
	}
	return nil
}
