//go:build linux

package handlers

import (
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type processSystemMetrics struct {
	ProcessCPUPct             *float64 `json:"processCpuPct"`
	ContainerMemoryBytes      *uint64  `json:"containerMemoryBytes"`
	ContainerMemoryLimitBytes *uint64  `json:"containerMemoryLimitBytes"`
	LoadAvg1m                 *float64 `json:"loadAvg1m"`
}

const linuxClockTicksPerSec = 100.0

var procCPUSampler = struct {
	mu           sync.Mutex
	initialized  bool
	lastTicks    uint64
	lastSampleAt time.Time
}{}

func collectProcessSystemMetrics() processSystemMetrics {
	out := processSystemMetrics{}

	if ticks, ok := readProcSelfCPUTicks(); ok {
		now := time.Now()
		procCPUSampler.mu.Lock()
		if procCPUSampler.initialized {
			elapsed := now.Sub(procCPUSampler.lastSampleAt).Seconds()
			if elapsed >= 0.1 && ticks >= procCPUSampler.lastTicks {
				deltaSec := float64(ticks-procCPUSampler.lastTicks) / linuxClockTicksPerSec
				pct := (deltaSec / elapsed) * 100.0
				out.ProcessCPUPct = &pct
			}
		}
		procCPUSampler.initialized = true
		procCPUSampler.lastTicks = ticks
		procCPUSampler.lastSampleAt = now
		procCPUSampler.mu.Unlock()
	}

	if mem, ok := readUint64File("/sys/fs/cgroup/memory.current"); ok {
		out.ContainerMemoryBytes = &mem
	} else if mem, ok := readUint64File("/sys/fs/cgroup/memory/memory.usage_in_bytes"); ok {
		out.ContainerMemoryBytes = &mem
	}

	if limit, ok := readUint64File("/sys/fs/cgroup/memory.max"); ok && limit > 0 && limit < (1<<60) {
		out.ContainerMemoryLimitBytes = &limit
	} else if limit, ok := readUint64File("/sys/fs/cgroup/memory/memory.limit_in_bytes"); ok && limit > 0 && limit < (1<<60) {
		out.ContainerMemoryLimitBytes = &limit
	}

	if data, err := os.ReadFile("/proc/loadavg"); err == nil {
		fields := strings.Fields(string(data))
		if len(fields) > 0 {
			if v, err := strconv.ParseFloat(fields[0], 64); err == nil {
				out.LoadAvg1m = &v
			}
		}
	}

	return out
}

func readProcSelfCPUTicks() (uint64, bool) {
	data, err := os.ReadFile("/proc/self/stat")
	if err != nil {
		return 0, false
	}
	text := string(data)
	closeParen := strings.LastIndexByte(text, ')')
	if closeParen < 0 || closeParen+2 >= len(text) {
		return 0, false
	}
	fields := strings.Fields(text[closeParen+2:])
	// After ") ", field[0] is state (field 3), so utime (14) is index 11 and stime (15) is index 12.
	if len(fields) < 13 {
		return 0, false
	}
	utime, err1 := strconv.ParseUint(fields[11], 10, 64)
	stime, err2 := strconv.ParseUint(fields[12], 10, 64)
	if err1 != nil || err2 != nil {
		return 0, false
	}
	return utime + stime, true
}

func readUint64File(path string) (uint64, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, false
	}
	raw := strings.TrimSpace(string(data))
	if raw == "" || raw == "max" {
		return 0, false
	}
	v, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}
