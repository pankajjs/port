package model

type CmdName string

const (
	FIND      CmdName = "find"
	FIND_FLAG CmdName = "-f"
	KILL      CmdName = "kill"
	KILL_FLAG CmdName = "-k"
)
