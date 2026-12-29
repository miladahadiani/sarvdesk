package utils

import (
	"bufio"
	"errors"
	"os"
	"strconv"
	"strings"
	"syscall"
)

// These files describe the whole server, also when they are read inside a container.
const (
	procStat    = "/proc/stat"
	procMemory  = "/proc/meminfo"
	procLoad    = "/proc/loadavg"
	procUptime  = "/proc/uptime"
	procRelease = "/proc/sys/kernel/osrelease"
)

type CpuTimes struct{ Busy, Total uint64 }

type Memory struct {
	Total     uint64 `json:"total"`
	Used      uint64 `json:"used"`
	SwapTotal uint64 `json:"swap_total"`
	SwapUsed  uint64 `json:"swap_used"`
}

func parseCpu(text string) (t CpuTimes, cores int, err error) {
	s := bufio.NewScanner(strings.NewReader(text))
	for s.Scan() {
		f := strings.Fields(s.Text())
		if len(f) < 5 || !strings.HasPrefix(f[0], "cpu") {
			continue
		}
		if f[0] != "cpu" {
			cores++
			continue
		}
		// Guest time is already part of user time.
		for i, v := range f[1:min(len(f), 9)] {
			n, e := strconv.ParseUint(v, 10, 64)
			if e != nil {
				return t, 0, e
			}
			t.Total += n
			if i != 3 && i != 4 { // idle and waiting for a disk
				t.Busy += n
			}
		}
	}
	if t.Total == 0 {
		err = errors.New("no processor times")
	}
	return t, cores, err
}

func parseMemory(text string) (Memory, error) {
	v := map[string]uint64{}
	s := bufio.NewScanner(strings.NewReader(text))
	for s.Scan() {
		if f := strings.Fields(s.Text()); len(f) >= 2 {
			n, _ := strconv.ParseUint(f[1], 10, 64)
			v[strings.TrimSuffix(f[0], ":")] = n * 1024
		}
	}
	if v["MemTotal"] == 0 || v["MemAvailable"] > v["MemTotal"] {
		return Memory{}, errors.New("no memory sizes")
	}
	return Memory{Total: v["MemTotal"], Used: v["MemTotal"] - v["MemAvailable"], SwapTotal: v["SwapTotal"], SwapUsed: v["SwapTotal"] - min(v["SwapFree"], v["SwapTotal"])}, nil
}

// Percent is the share of time between two readings in which the processor worked.
func (t CpuTimes) Percent(before CpuTimes) float64 {
	if t.Total <= before.Total || t.Busy < before.Busy {
		return 0
	}
	return float64(t.Busy-before.Busy) / float64(t.Total-before.Total) * 100
}

func ReadCpu() (CpuTimes, int, error) {
	b, err := os.ReadFile(procStat)
	if err != nil {
		return CpuTimes{}, 0, err
	}
	return parseCpu(string(b))
}

func ReadMemory() (Memory, error) {
	b, err := os.ReadFile(procMemory)
	if err != nil {
		return Memory{}, err
	}
	return parseMemory(string(b))
}

func firstNumbers(file string, n int) []float64 {
	b, _ := os.ReadFile(file)
	list := make([]float64, n)
	for i, f := range strings.Fields(string(b)) {
		if i < n {
			list[i], _ = strconv.ParseFloat(f, 64)
		}
	}
	return list
}

// ReadLoad returns how many programs wanted the processor over 1, 5 and 15 minutes.
func ReadLoad() []float64 { return firstNumbers(procLoad, 3) }

func ReadUptime() int64 { return int64(firstNumbers(procUptime, 1)[0]) }

func ReadKernel() string {
	b, _ := os.ReadFile(procRelease)
	return strings.TrimSpace(string(b))
}

// ReadDisk returns the size of the disk that holds this path, and how much of it is used.
func ReadDisk(path string) (total, used uint64, err error) {
	var s syscall.Statfs_t
	if err = syscall.Statfs(path, &s); err != nil {
		return 0, 0, err
	}
	block := uint64(s.Bsize)
	used = (s.Blocks - s.Bfree) * block
	// Without the part that only root may fill, like df does.
	return used + s.Bavail*block, used, nil
}
