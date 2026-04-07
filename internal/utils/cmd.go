package utils

import "github.com/pankajjs/ports/internal/model"

type Cmd interface {
	Execute(input model.CmdInput)
}
