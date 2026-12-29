package service

import (
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/lejianwen/rustdesk-api/v2/utils"
)

const (
	systemEvery   = 10 * time.Second
	systemHistory = 360 // one hour
	diskAlert     = 90.0
	memoryAlert   = 95.0
	// A short peak is normal, so the state has to last for this many readings.
	alertAfter = 30
	// The installer mounts the server's own description here.
	hostRelease = "./host-release"
)

type SystemPoint struct {
	At     int64   `json:"at"`
	Cpu    float64 `json:"cpu"`
	Memory float64 `json:"memory"`
}

type SystemPart struct {
	Name string `json:"name"`
	Up   bool   `json:"up"`
}

type SystemState struct {
	Cpu       float64       `json:"cpu"`
	Cores     int           `json:"cores"`
	Memory    utils.Memory  `json:"memory"`
	DiskTotal uint64        `json:"disk_total"`
	DiskUsed  uint64        `json:"disk_used"`
	Load      []float64     `json:"load"`
	Uptime    int64         `json:"uptime"`
	Os        string        `json:"os"`
	Kernel    string        `json:"kernel"`
	Parts     []SystemPart  `json:"parts"`
	History   []SystemPoint `json:"history"`
}

type SystemService struct{}

var systemState = struct {
	sync.Mutex
	SystemState
}{}

// The parts answer under these names inside the server's own network.
var systemParts = [][2]string{{"ID server", "hbbs:21115"}, {"Relay server", "hbbr:21117"}}

func hostName() string {
	b, _ := os.ReadFile(hostRelease)
	for _, line := range strings.Split(string(b), "\n") {
		if v, ok := strings.CutPrefix(line, "PRETTY_NAME="); ok {
			return strings.Trim(v, `"`)
		}
	}
	return ""
}

func partUp(address string) bool {
	c, err := net.DialTimeout("tcp", address, 2*time.Second)
	if err != nil {
		return false
	}
	_ = c.Close()
	return true
}

func share(used, total uint64) float64 {
	if total == 0 {
		return 0
	}
	return float64(used) / float64(total) * 100
}

func (s *SystemService) SystemState() SystemState {
	systemState.Lock()
	defer systemState.Unlock()
	now := systemState.SystemState
	now.History = append([]SystemPoint{}, now.History...)
	return now
}

// WatchSystem reads the server's state while it runs, and reports what needs a person.
func (s *SystemService) WatchSystem() {
	last, _, _ := utils.ReadCpu()
	time.Sleep(time.Second)
	high := map[string]int{}
	// Only a change is reported, so one problem gives one alert.
	report := func(key string, bad bool, subject, text string) {
		if !bad {
			high[key] = 0
			return
		}
		if high[key]++; high[key] == alertAfter {
			AllService.AlertService.SendAlert("system:"+key, subject, text)
		}
	}
	var parts []SystemPart
	hostTask := ""
	for tick := 0; ; tick++ {
		if tick > 0 {
			time.Sleep(systemEvery)
		}
		cpu, cores, err := utils.ReadCpu()
		if err != nil {
			Logger.Warn("Server state: ", err)
			return
		}
		n := SystemState{Cpu: cpu.Percent(last), Cores: cores, Load: utils.ReadLoad(), Uptime: utils.ReadUptime(), Os: hostName(), Kernel: utils.ReadKernel()}
		last = cpu
		n.Memory, _ = utils.ReadMemory()
		n.DiskTotal, n.DiskUsed, _ = utils.ReadDisk("./data")
		// Asking once a minute keeps the other services' logs quiet.
		fresh := tick%6 == 0
		if fresh {
			parts = nil
		}
		for i, p := range systemParts {
			if fresh {
				parts = append(parts, SystemPart{p[0], partUp(p[1])})
			}
			up := parts[i].Up
			report(p[0], !up, p[0]+" does not answer", "The "+p[0]+" has not answered for 5 minutes. Remote sessions may not work.")
		}
		n.Parts = parts
		hostTask = watchHost(hostTask, tick == 0)
		disk, memory := share(n.DiskUsed, n.DiskTotal), share(n.Memory.Used, n.Memory.Total)
		report("disk", disk >= diskAlert, "the disk is almost full", fmt.Sprintf("The server's disk is %.0f%% full. Make room or enlarge it before it fills up.", disk))
		report("memory", memory >= memoryAlert, "the memory is almost full", fmt.Sprintf("The server has used %.0f%% of its memory for 5 minutes.", memory))
		systemState.Lock()
		n.History = append(systemState.History, SystemPoint{time.Now().Unix(), n.Cpu, memory})
		if len(n.History) > systemHistory {
			n.History = append([]SystemPoint{}, n.History[len(n.History)-systemHistory:]...)
		}
		systemState.SystemState = n
		systemState.Unlock()
	}
}
