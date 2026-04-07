package types

type Cmd interface {
	Execute(input CmdInput)
}

