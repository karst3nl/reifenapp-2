// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

// Package system samples machine health data from the Linux proc filesystem.
// Every reader is best effort: unsupported or missing files are reported in the
// status errors map instead of failing the whole sample.
package system

import (
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Status is the public, customer-free system snapshot used by the start page.
type Status struct {
	UptimeSeconds int64             `json:"uptime_seconds"`
	RAM           RAM               `json:"ram"`
	CPU           CPU               `json:"cpu"`
	Network       Network           `json:"network"`
	Errors        map[string]string `json:"errors"`
}

type RAM struct {
	UsedBytes  uint64  `json:"used_bytes"`
	TotalBytes uint64  `json:"total_bytes"`
	Percent    float64 `json:"percent"`
}

type CPU struct {
	Percent float64 `json:"percent"`
	Load1   float64 `json:"load1"`
}

type Network struct {
	RXBytes uint64  `json:"rx_bytes"`
	TXBytes uint64  `json:"tx_bytes"`
	RXRate  float64 `json:"rx_rate"`
	TXRate  float64 `json:"tx_rate"`
}

type cpuSample struct {
	total uint64
	idle  uint64
	valid bool
}

type netSample struct {
	rx    uint64
	tx    uint64
	valid bool
}

// Sampler keeps the previous CPU and network counters so rates can be derived
// from two consecutive samples. It is safe for concurrent use.
type Sampler struct {
	mu       sync.Mutex
	root     string
	now      func() time.Time
	started  time.Time
	previous *snapshot
}

type snapshot struct {
	at  time.Time
	cpu cpuSample
	net netSample
}

// NewSampler samples the real /proc filesystem.
func NewSampler() *Sampler {
	return newSampler("/proc", time.Now)
}

func newSampler(root string, now func() time.Time) *Sampler {
	if now == nil {
		now = time.Now
	}
	return &Sampler{root: root, now: now, started: now()}
}

// Sample reads the current counters and calculates CPU and network rates since
// the previous call. The first call therefore reports rate 0.
func (s *Sampler) Sample() Status {
	s.mu.Lock()
	defer s.mu.Unlock()

	current := s.now()
	status := Status{Errors: map[string]string{}}
	next := snapshot{at: current}

	if uptime, err := readUptime(filepath.Join(s.root, "uptime")); err != nil {
		status.Errors["uptime"] = "Systemlaufzeit derzeit nicht verfügbar."
		status.UptimeSeconds = int64(math.Max(0, current.Sub(s.started).Seconds()))
	} else {
		status.UptimeSeconds = uptime
	}

	if ram, err := readRAM(filepath.Join(s.root, "meminfo")); err != nil {
		status.Errors["ram"] = "Arbeitsspeicher derzeit nicht verfügbar."
	} else {
		status.RAM = ram
	}

	if cpu, err := readCPU(filepath.Join(s.root, "stat")); err != nil {
		status.Errors["cpu"] = "Prozessorlast derzeit nicht verfügbar."
	} else {
		next.cpu = cpu
		if s.previous != nil && s.previous.cpu.valid && cpu.total >= s.previous.cpu.total && cpu.idle >= s.previous.cpu.idle {
			deltaTotal := cpu.total - s.previous.cpu.total
			deltaIdle := cpu.idle - s.previous.cpu.idle
			if deltaTotal > 0 {
				status.CPU.Percent = clampPercent(float64(deltaTotal-deltaIdle) * 100 / float64(deltaTotal))
			}
		}
		status.CPU.Load1 = readLoad(filepath.Join(s.root, "loadavg"))
	}

	if network, err := readNetwork(filepath.Join(s.root, "net", "dev")); err != nil {
		status.Errors["network"] = "Netzwerkstatistik derzeit nicht verfügbar."
	} else {
		next.net = network
		status.Network.RXBytes = network.rx
		status.Network.TXBytes = network.tx
		if s.previous != nil && s.previous.net.valid {
			seconds := current.Sub(s.previous.at).Seconds()
			if seconds > 0 && network.rx >= s.previous.net.rx && network.tx >= s.previous.net.tx {
				status.Network.RXRate = float64(network.rx-s.previous.net.rx) / seconds
				status.Network.TXRate = float64(network.tx-s.previous.net.tx) / seconds
			}
		}
	}

	s.previous = &next
	return status
}

func readUptime(path string) (int64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	fields := strings.Fields(string(data))
	if len(fields) == 0 {
		return 0, strconv.ErrSyntax
	}
	seconds, err := strconv.ParseFloat(fields[0], 64)
	if err != nil || math.IsNaN(seconds) || seconds < 0 {
		return 0, strconv.ErrSyntax
	}
	return int64(seconds), nil
}

func readRAM(path string) (RAM, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return RAM{}, err
	}
	values := map[string]uint64{}
	for _, line := range strings.Split(string(data), "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		fields := strings.Fields(value)
		if len(fields) == 0 {
			continue
		}
		number, err := strconv.ParseUint(fields[0], 10, 64)
		if err != nil {
			continue
		}
		values[key] = number * 1024
	}
	total := values["MemTotal"]
	if total == 0 {
		return RAM{}, strconv.ErrSyntax
	}
	available := values["MemAvailable"]
	if available == 0 {
		available = values["MemFree"] + values["Buffers"] + values["Cached"]
	}
	if available > total {
		available = total
	}
	used := total - available
	return RAM{UsedBytes: used, TotalBytes: total, Percent: clampPercent(float64(used) * 100 / float64(total))}, nil
}

func readCPU(path string) (cpuSample, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return cpuSample{}, err
	}
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 5 || fields[0] != "cpu" {
			continue
		}
		var total uint64
		values := make([]uint64, 0, len(fields)-1)
		for _, field := range fields[1:] {
			number, err := strconv.ParseUint(field, 10, 64)
			if err != nil {
				return cpuSample{}, err
			}
			values = append(values, number)
			total += number
		}
		idle := values[3]
		if len(values) > 4 {
			idle += values[4] // iowait counts as idle time for the busy percentage.
		}
		return cpuSample{total: total, idle: idle, valid: true}, nil
	}
	return cpuSample{}, strconv.ErrSyntax
}

func readLoad(path string) float64 {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	fields := strings.Fields(string(data))
	if len(fields) == 0 {
		return 0
	}
	load, err := strconv.ParseFloat(fields[0], 64)
	if err != nil || math.IsNaN(load) || math.IsInf(load, 0) {
		return 0
	}
	return load
}

func readNetwork(path string) (netSample, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return netSample{}, err
	}
	var result netSample
	for _, line := range strings.Split(string(data), "\n") {
		name, counters, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		name = strings.TrimSpace(name)
		if name == "" || name == "lo" {
			continue
		}
		fields := strings.Fields(counters)
		if len(fields) < 9 {
			continue
		}
		rx, err := strconv.ParseUint(fields[0], 10, 64)
		if err != nil {
			return netSample{}, err
		}
		tx, err := strconv.ParseUint(fields[8], 10, 64)
		if err != nil {
			return netSample{}, err
		}
		result.rx += rx
		result.tx += tx
		result.valid = true
	}
	if !result.valid {
		return netSample{}, strconv.ErrSyntax
	}
	return result, nil
}

func clampPercent(value float64) float64 {
	if math.IsNaN(value) || value < 0 {
		return 0
	}
	if value > 100 {
		return 100
	}
	return math.Round(value*10) / 10
}
