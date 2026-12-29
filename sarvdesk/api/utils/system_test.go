package utils

import "testing"

func TestParseCpu(t *testing.T) {
	a, cores, err := parseCpu("cpu  100 0 50 800 50 0 0 0 70 0\ncpu0 50 0 25 400 25 0 0 0 0 0\ncpu1 50 0 25 400 25 0 0 0 0 0\nintr 5\n")
	if err != nil || cores != 2 || a.Total != 1000 || a.Busy != 150 {
		t.Fatal(a, cores, err)
	}
	if p := (CpuTimes{Busy: 200, Total: 1100}).Percent(a); p != 50 {
		t.Error(p)
	}
	if p := a.Percent(a); p != 0 {
		t.Error("no time passed", p)
	}
	if _, _, err := parseCpu("nothing"); err == nil {
		t.Error("accepted nothing")
	}
}

func TestParseMemory(t *testing.T) {
	m, err := parseMemory("MemTotal: 1000 kB\nMemFree: 100 kB\nMemAvailable: 600 kB\nSwapTotal: 200 kB\nSwapFree: 150 kB\n")
	if err != nil || m.Total != 1024000 || m.Used != 400*1024 || m.SwapUsed != 50*1024 {
		t.Error(m, err)
	}
	if _, err := parseMemory(""); err == nil {
		t.Error("accepted nothing")
	}
}

func TestReadThisServer(t *testing.T) {
	c, cores, err := ReadCpu()
	if err != nil || cores < 1 || c.Busy > c.Total {
		t.Error(c, cores, err)
	}
	if m, err := ReadMemory(); err != nil || m.Used > m.Total {
		t.Error(m, err)
	}
	if total, used, err := ReadDisk("/"); err != nil || total == 0 || used > total {
		t.Error(total, used, err)
	}
	if ReadUptime() <= 0 || ReadKernel() == "" || len(ReadLoad()) != 3 {
		t.Error("uptime, kernel or load")
	}
}
