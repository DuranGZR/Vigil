package docker

import (
	"context"
	"time"
)

// Mount describes a bind or volume mount mapping a host path into a container.
type Mount struct {
	Source      string
	Destination string
	ReadOnly    bool
}

// ContainerInfo captures the metadata vigil needs for listing, log streaming, and diagnostics.
type ContainerInfo struct {
	ID             string
	ShortID        string
	Name           string
	Image          string
	State          string
	Status         string
	ComposeProject string
	ComposeService string
	TTY            bool
	Mounts         []Mount
	ExitCode       int
	OOMKilled      bool
	RestartCount   int
}

// ContainerStats holds a normalized snapshot of live container CPU, memory, and PID usage.
type ContainerStats struct {
	ContainerID   string
	Service       string
	CPUPercent    float64
	MemUsedBytes  uint64
	MemLimitBytes uint64
	MemPercent    float64
	PIDs          uint64
	Timestamp     time.Time
}

// Target is either a Docker Compose project group ("compose") or a standalone container ("container").
type Target struct {
	Kind       string
	Name       string
	Containers []ContainerInfo
}

// LogLine represents a single parsed line from a container stdout/stderr stream.
type LogLine struct {
	ContainerID   string
	ContainerName string
	Service       string
	Stream        string
	Timestamp     time.Time
	Message       string
}

// LifecycleEvent represents a Docker container lifecycle event such as die, oom, start, or restart.
type LifecycleEvent struct {
	ContainerID    string
	ContainerName  string
	ComposeService string
	Action         string
	ExitCode       string
	Timestamp      time.Time
}

// LogOptions configures live or historical Docker log retrieval.
type LogOptions struct {
	Since  time.Time
	Tail   string
	Follow bool
}

// Reader abstracts Docker Engine operations so upper layers and tests stay decoupled from the daemon.
type Reader interface {
	Ping(ctx context.Context) error
	ListTargets(ctx context.Context) ([]Target, error)
	InspectContainer(ctx context.Context, id string) (ContainerInfo, error)
	ContainerStats(ctx context.Context, id string) (ContainerStats, error)
	RestartContainer(ctx context.Context, id string, timeoutSec int) error
	StreamLogs(ctx context.Context, id string, opts LogOptions) (<-chan LogLine, <-chan error)
	FetchLogs(ctx context.Context, id string, opts LogOptions) ([]LogLine, error)
	WatchEvents(ctx context.Context, ids []string) (<-chan LifecycleEvent, <-chan error)
	Close() error
}
