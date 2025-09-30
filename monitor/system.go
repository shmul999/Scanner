package monitor

import (
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"
)

type SystemStats struct {
	CPUUsage    float64
	MemoryUsage float64
	DiskTotal   uint64
	DiskUsed    uint64
	DiskFree    uint64
}

func GetStats() (SystemStats, error) {
	cpuPerc, err := cpu.Percent(time.Second, false)
	if err != nil {
		return SystemStats{}, err
	}

	vm, err := mem.VirtualMemory()
	if err != nil {
		return SystemStats{}, err
	}

	d, err := disk.Usage("/")
	if err != nil {
		return SystemStats{}, err
	}

	return SystemStats{
		CPUUsage:    cpuPerc[0],
		MemoryUsage: vm.UsedPercent,
		DiskTotal:   d.Total,
		DiskUsed:    d.Used,
		DiskFree:    d.Free,
	}, nil
}
