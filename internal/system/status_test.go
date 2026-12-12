// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package system

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeProcFile(t *testing.T, root, name, content string) {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSamplerReadsStatusAndCalculatesRates(t *testing.T) {
	root := t.TempDir()
	writeProcFile(t, root, "uptime", "123.90 456.00\n")
	writeProcFile(t, root, "meminfo", "MemTotal:       8192000 kB\nMemAvailable:   6144000 kB\nMemFree:        1024000 kB\nBuffers:         100000 kB\nCached:         2000000 kB\n")
	writeProcFile(t, root, "stat", "cpu  100 0 100 800 0 0 0 0 0 0\ncpu0 100 0 100 800 0 0 0 0 0 0\n")
	writeProcFile(t, root, "loadavg", "0.42 0.31 0.20 1/100 1234\n")
	writeProcFile(t, root, "net/dev", "Inter-|   Receive                                                |  Transmit\n face |bytes    packets errs drop fifo frame compressed multicast|bytes    packets errs drop fifo colls carrier compressed\n    lo:  999999 0 0 0 0 0 0 0 999999 0 0 0 0 0 0 0\n  eth0:   1000 0 0 0 0 0 0 0   2000 0 0 0 0 0 0 0\n")

	now := time.Unix(1700000000, 0)
	sampler := newSampler(root, func() time.Time { return now })
	first := sampler.Sample()
	if first.UptimeSeconds != 123 {
		t.Fatalf("uptime = %d", first.UptimeSeconds)
	}
	if first.RAM.TotalBytes != 8192000*1024 || first.RAM.UsedBytes != 2048000*1024 {
		t.Fatalf("ram = %#v", first.RAM)
	}
	if first.RAM.Percent != 25 {
		t.Fatalf("ram percent = %v", first.RAM.Percent)
	}
	if first.CPU.Percent != 0 || first.CPU.Load1 != 0.42 {
		t.Fatalf("first cpu = %#v", first.CPU)
	}
	if first.Network.RXBytes != 1000 || first.Network.TXBytes != 2000 || first.Network.RXRate != 0 || first.Network.TXRate != 0 {
		t.Fatalf("first network = %#v", first.Network)
	}
	if len(first.Errors) != 0 {
		t.Fatalf("errors = %#v", first.Errors)
	}

	now = now.Add(2 * time.Second)
	writeProcFile(t, root, "stat", "cpu  130 0 130 840 0 0 0 0 0 0\n")
	writeProcFile(t, root, "net/dev", "Inter-|   Receive                                                |  Transmit\n face |bytes    packets errs drop fifo frame compressed multicast|bytes    packets errs drop fifo colls carrier compressed\n  eth0:   5000 0 0 0 0 0 0 0   9000 0 0 0 0 0 0 0\n")
	second := sampler.Sample()
	if second.CPU.Percent != 60 {
		t.Fatalf("cpu percent = %v", second.CPU.Percent)
	}
	if second.Network.RXRate != 2000 || second.Network.TXRate != 3500 {
		t.Fatalf("network rates = %#v", second.Network)
	}
}

func TestSamplerReportsMissingProcFiles(t *testing.T) {
	sampler := newSampler(t.TempDir(), func() time.Time { return time.Unix(1700000000, 0) })
	status := sampler.Sample()
	for _, key := range []string{"uptime", "ram", "cpu", "network"} {
		if status.Errors[key] == "" {
			t.Fatalf("missing error for %s: %#v", key, status.Errors)
		}
	}
	if status.UptimeSeconds != 0 || status.RAM.TotalBytes != 0 || status.CPU.Percent != 0 {
		t.Fatalf("unexpected fallback status: %#v", status)
	}
}

func TestSamplerFallsBackToProcessUptime(t *testing.T) {
	now := time.Unix(1700000000, 0)
	sampler := newSampler(t.TempDir(), func() time.Time { return now })
	now = now.Add(90 * time.Second)
	if got := sampler.Sample().UptimeSeconds; got != 90 {
		t.Fatalf("uptime fallback = %d", got)
	}
}
