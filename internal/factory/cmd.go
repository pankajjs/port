package factory

import (
	"log"

	m "github.com/pankajjs/port/internal/model"
	t "github.com/pankajjs/port/internal/types"
)

func CmdFactory(name string) t.Cmd {
	switch name {
	case string(t.FIND), string(t.FIND_FLAG):
		return &m.PortFinder{}
	case string(t.KILL), string(t.KILL_FLAG):
		return &m.Killer{}
	default:
		log.Fatalln("Unknown command")
	}
	return nil
}
