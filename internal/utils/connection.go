package utils

import (
	"fmt"

	"github.com/shirou/gopsutil/v4/net"
	"github.com/shirou/gopsutil/v4/process"
)

func GetProcess(pid int32) (*process.Process, error) {
	ps, err := process.Processes()
	if err != nil {
		return nil, err
	}

	for _, p := range ps {
		if p.Pid == pid {
			return p, nil
		}
	}

	return nil, fmt.Errorf("Process not found\n")
}

func GetConnection(port uint32) (net.ConnectionStat, error) {
	con, err := net.Connections("all")

	if err != nil {
		return net.ConnectionStat{}, err
	}

	for _, c := range con {
		if c.Laddr.Port == port {
			return c, nil
		}
	}

	return net.ConnectionStat{}, fmt.Errorf("Connection not found with PORT: %d\n", port)
}
