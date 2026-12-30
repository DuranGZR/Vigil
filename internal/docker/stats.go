package docker

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/docker/docker/api/types/container"
)

type dockerStatsPayload struct {
	Read      time.Time `json:"read"`
	CPUStats  cpuUsage  `json:"cpu_stats"`
	PreCPU    cpuUsage  `json:"precpu_stats"`
	MemStats  memUsage  `json:"memory_stats"`
	PIDsStats struct {
		Current uint64 `json:"current"`
	} `json:"pids_stats"`
}

type cpuUsage struct {
	CPUUsage struct {
		TotalUsage  uint64   `json:"total_usage"`
		PercpuUsage []uint64 `json:"percpu_usage"`
	} `json:"cpu_usage"`
	SystemCPUUsage uint64 `json:"system_cpu_usage"`
	OnlineCPUs     uint64 `json:"online_cpus"`
}

type memUsage struct {
	Usage uint64            `json:"usage"`
	Limit uint64            `json:"limit"`
	Stats map[string]uint64 `json:"stats"`
}

// ContainerStats retrieves a one-shot CPU/RAM/PIDs snapshot for a running container.
func (c *Client) ContainerStats(ctx context.Context, id string) (ContainerStats, error) {
	resp, err := c.cli.ContainerStatsOneShot(ctx, id)
	if err != nil {
		return ContainerStats{}, fmt.Errorf("stats for container %q: %w", id, err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	if err != nil {
		return ContainerStats{}, fmt.Errorf("read stats for %q: %w", id, err)
	}

	st, err := ParseDockerStatsJSON(body, id, "")
	if err != nil {
		return ContainerStats{}, fmt.Errorf("parse stats for %q: %w", id, err)
	}
	return st, nil
}

// RestartContainer restarts the specified container with a graceful timeout in seconds.
func (c *Client) RestartContainer(ctx context.Context, id string, timeoutSec int) error {
	if timeoutSec <= 0 {
		timeoutSec = 10
	}
	if err := c.cli.ContainerRestart(ctx, id, container.StopOptions{Timeout: &timeoutSec}); err != nil {
		return fmt.Errorf("restart container %q: %w", id, err)
	}
	return nil
}

// ParseDockerStatsJSON computes normalized CPU% and cache-adjusted Mem% from a Docker stats payload.
func ParseDockerStatsJSON(raw []byte, containerID, service string) (ContainerStats, error) {
	var p dockerStatsPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return ContainerStats{}, err
	}

	cpuPct := computeCPUPercent(p.CPUStats, p.PreCPU)

	// Subtract inactive page cache (cgroup v1 "cache" or v2 "inactive_file") to match `docker stats`.
	used := p.MemStats.Usage
	if cache, ok := p.MemStats.Stats["inactive_file"]; ok && cache < used {
		used -= cache
	} else if cache, ok := p.MemStats.Stats["cache"]; ok && cache < used {
		used -= cache
	}

	memPct := 0.0
	if p.MemStats.Limit > 0 {
		memPct = (float64(used) / float64(p.MemStats.Limit)) * 100.0
	}

	ts := p.Read
	if ts.IsZero() {
		ts = time.Now()
	}

	return ContainerStats{
		ContainerID:   containerID,
		Service:       service,
		CPUPercent:    cpuPct,
		MemUsedBytes:  used,
		MemLimitBytes: p.MemStats.Limit,
		MemPercent:    memPct,
		PIDs:          p.PIDsStats.Current,
		Timestamp:     ts,
	}, nil
}

func computeCPUPercent(cur, prev cpuUsage) float64 {
	cpuDelta := float64(cur.CPUUsage.TotalUsage) - float64(prev.CPUUsage.TotalUsage)
	sysDelta := float64(cur.SystemCPUUsage) - float64(prev.SystemCPUUsage)
	if cpuDelta <= 0 || sysDelta <= 0 {
		return 0
	}
	online := float64(cur.OnlineCPUs)
	if online == 0 {
		online = float64(len(cur.CPUUsage.PercpuUsage))
	}
	if online == 0 {
		online = 1
	}
	return (cpuDelta / sysDelta) * online * 100.0
}
