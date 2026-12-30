package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/DuranGZR/Vigil/internal/docker"
)

const (
	defaultLogTail = 50
	maxLogTail     = 150
)

type dockerLogsArgs struct {
	Container    string `json:"container"`
	Tail         int    `json:"tail"`
	SinceSeconds int    `json:"since_seconds"`
}

type dockerInspectArgs struct {
	Container string `json:"container"`
}

func registerDockerTools(reg *Registry, reader docker.Reader, containers []docker.ContainerInfo) {
	names := make([]string, 0, len(containers))
	for _, c := range containers {
		if c.ComposeService != "" {
			names = append(names, c.ComposeService)
		} else {
			names = append(names, c.Name)
		}
	}
	available := strings.Join(names, ", ")

	reg.Register(ToolDef{
		Name:        "docker_logs",
		Description: fmt.Sprintf("Fetch recent logs from one of the attached containers (%s) to correlate cross-service errors.", available),
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"container": map[string]any{
					"type":        "string",
					"description": "Container name, compose service name, or ID prefix.",
				},
				"tail": map[string]any{
					"type":        "integer",
					"description": "Number of recent lines to fetch (default 50, max 150).",
				},
				"since_seconds": map[string]any{
					"type":        "integer",
					"description": "Optional lookback window in seconds.",
				},
			},
			"required": []string{"container"},
		},
	}, func(ctx context.Context, raw json.RawMessage) (string, error) {
		var args dockerLogsArgs
		if err := json.Unmarshal(raw, &args); err != nil {
			return "", fmt.Errorf("invalid arguments: %w", err)
		}
		target, err := matchContainer(containers, args.Container)
		if err != nil {
			return "", err
		}

		tail := args.Tail
		if tail <= 0 {
			tail = defaultLogTail
		}
		if tail > maxLogTail {
			tail = maxLogTail
		}

		opts := docker.LogOptions{Tail: strconv.Itoa(tail)}
		if args.SinceSeconds > 0 {
			opts.Since = time.Now().Add(-time.Duration(args.SinceSeconds) * time.Second)
		}

		lines, err := reader.FetchLogs(ctx, target.ID, opts)
		if err != nil {
			return "", err
		}
		if len(lines) == 0 {
			return fmt.Sprintf("No recent logs for container %q.", target.Name), nil
		}

		var b strings.Builder
		for _, l := range lines {
			svc := l.Service
			if svc == "" {
				svc = l.ContainerName
			}
			fmt.Fprintf(&b, "[%s] %s %s\n", svc, l.Timestamp.Format(time.RFC3339), l.Message)
		}
		return b.String(), nil
	})

	reg.Register(ToolDef{
		Name:        "docker_inspect",
		Description: fmt.Sprintf("Inspect container state, exit code, OOM status, restart count, and mounts (%s).", available),
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"container": map[string]any{
					"type":        "string",
					"description": "Container name, compose service name, or ID prefix.",
				},
			},
			"required": []string{"container"},
		},
	}, func(ctx context.Context, raw json.RawMessage) (string, error) {
		var args dockerInspectArgs
		if err := json.Unmarshal(raw, &args); err != nil {
			return "", fmt.Errorf("invalid arguments: %w", err)
		}
		target, err := matchContainer(containers, args.Container)
		if err != nil {
			return "", err
		}

		info, err := reader.InspectContainer(ctx, target.ID)
		if err != nil {
			return "", err
		}

		var b strings.Builder
		fmt.Fprintf(&b, "Container: %s (%s)\n", info.Name, info.ShortID)
		if info.ComposeService != "" {
			fmt.Fprintf(&b, "Compose: %s / %s\n", info.ComposeProject, info.ComposeService)
		}
		fmt.Fprintf(&b, "Image: %s\n", info.Image)
		fmt.Fprintf(&b, "State: %s (exit_code=%d, oom_killed=%t, restarts=%d)\n", info.State, info.ExitCode, info.OOMKilled, info.RestartCount)
		if st, sErr := reader.ContainerStats(ctx, target.ID); sErr == nil && st.MemLimitBytes > 0 {
			fmt.Fprintf(&b, "Resources: cpu=%.1f%%, mem=%.1f%% (%.1f MiB / %.1f MiB), pids=%d\n",
				st.CPUPercent,
				st.MemPercent,
				float64(st.MemUsedBytes)/(1024*1024),
				float64(st.MemLimitBytes)/(1024*1024),
				st.PIDs,
			)
		}
		if len(info.Mounts) > 0 {
			b.WriteString("Mounts:\n")
			for _, m := range info.Mounts {
				fmt.Fprintf(&b, "  - %s -> %s (ro=%t)\n", "[host]", m.Destination, m.ReadOnly)
			}
		}
		return b.String(), nil
	})
}

func matchContainer(containers []docker.ContainerInfo, query string) (docker.ContainerInfo, error) {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return docker.ContainerInfo{}, fmt.Errorf("container name must not be empty")
	}

	var matches []docker.ContainerInfo
	for _, c := range containers {
		if strings.EqualFold(c.Name, q) || strings.EqualFold(c.ID, q) {
			return c, nil
		}
		if strings.EqualFold(c.ComposeService, q) || strings.HasPrefix(strings.ToLower(c.ID), q) {
			matches = append(matches, c)
		}
	}
	if len(matches) == 1 {
		return matches[0], nil
	}
	if len(matches) > 1 {
		return docker.ContainerInfo{}, fmt.Errorf("multiple containers match; specify a unique ID")
	}
	return docker.ContainerInfo{}, fmt.Errorf("container %q is not part of the attached target", query)
}
