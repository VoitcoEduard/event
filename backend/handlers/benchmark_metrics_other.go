//go:build !linux

package handlers

type processSystemMetrics struct {
	ProcessCPUPct             *float64 `json:"processCpuPct"`
	ContainerMemoryBytes      *uint64  `json:"containerMemoryBytes"`
	ContainerMemoryLimitBytes *uint64  `json:"containerMemoryLimitBytes"`
	LoadAvg1m                 *float64 `json:"loadAvg1m"`
}

func collectProcessSystemMetrics() processSystemMetrics {
	return processSystemMetrics{}
}
