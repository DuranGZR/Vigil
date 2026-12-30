package docker

import (
	"bytes"
	"context"
	"fmt"
	"path"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/events"
	"github.com/docker/docker/api/types/filters"
	dockerclient "github.com/docker/docker/client"
)

const (
	labelComposeProject = "com.docker.compose.project"
	labelComposeService = "com.docker.compose.service"

	// TargetKindCompose identifies a grouped Docker Compose target.
	TargetKindCompose = "compose"
	// TargetKindContainer identifies a standalone container target.
	TargetKindContainer = "container"
)

// Client wraps the official Docker Engine SDK behind the Reader interface.
type Client struct {
	cli *dockerclient.Client
}

// NewClient initializes a Docker client from environment defaults (Windows pipe or Unix socket).
func NewClient() (*Client, error) {
	cli, err := dockerclient.NewClientWithOpts(
		dockerclient.FromEnv,
		dockerclient.WithAPIVersionNegotiation(),
	)
	if err != nil {
		return nil, fmt.Errorf("create docker client: %w", err)
	}
	return &Client{cli: cli}, nil
}

// Ping verifies connectivity with the Docker daemon.
func (c *Client) Ping(ctx context.Context) error {
	if _, err := c.cli.Ping(ctx); err != nil {
		return fmt.Errorf("ping docker daemon: %w", err)
	}
	return nil
}

// ListTargets returns running containers grouped by Compose project plus standalone containers.
func (c *Client) ListTargets(ctx context.Context) ([]Target, error) {
	raw, err := c.cli.ContainerList(ctx, container.ListOptions{All: false})
	if err != nil {
		return nil, fmt.Errorf("list docker containers: %w", err)
	}

	infos := make([]ContainerInfo, 0, len(raw))
	for _, item := range raw {
		info := ContainerInfo{
			ID:             item.ID,
			ShortID:        shortID(item.ID),
			Name:           cleanContainerName(item.Names),
			Image:          item.Image,
			State:          item.State,
			Status:         item.Status,
			ComposeProject: item.Labels[labelComposeProject],
			ComposeService: item.Labels[labelComposeService],
		}
		for _, m := range item.Mounts {
			if m.Source == "" || m.Destination == "" {
				continue
			}
			info.Mounts = append(info.Mounts, Mount{
				Source:      m.Source,
				Destination: m.Destination,
				ReadOnly:    !m.RW,
			})
		}
		infos = append(infos, info)
	}

	return GroupTargets(infos), nil
}

// InspectContainer retrieves detailed state, mounts, TTY flag, exit code, and OOM status.
func (c *Client) InspectContainer(ctx context.Context, id string) (ContainerInfo, error) {
	raw, err := c.cli.ContainerInspect(ctx, id)
	if err != nil {
		return ContainerInfo{}, fmt.Errorf("inspect container %q: %w", id, err)
	}

	info := ContainerInfo{
		ID:           raw.ID,
		ShortID:      shortID(raw.ID),
		Name:         strings.TrimPrefix(raw.Name, "/"),
		RestartCount: raw.RestartCount,
	}
	if raw.Config != nil {
		info.Image = raw.Config.Image
		info.TTY = raw.Config.Tty
		info.ComposeProject = raw.Config.Labels[labelComposeProject]
		info.ComposeService = raw.Config.Labels[labelComposeService]
	}
	if raw.State != nil {
		info.State = raw.State.Status
		info.ExitCode = raw.State.ExitCode
		info.OOMKilled = raw.State.OOMKilled
	}
	for _, m := range raw.Mounts {
		if m.Source == "" || m.Destination == "" {
			continue
		}
		info.Mounts = append(info.Mounts, Mount{
			Source:      m.Source,
			Destination: m.Destination,
			ReadOnly:    !m.RW,
		})
	}
	return info, nil
}

// StreamLogs opens a live log stream for a single container and emits parsed LogLine records.
func (c *Client) StreamLogs(ctx context.Context, id string, opts LogOptions) (<-chan LogLine, <-chan error) {
	out := make(chan LogLine, 128)
	errCh := make(chan error, 1)

	go func() {
		defer close(out)
		defer close(errCh)

		info, err := c.InspectContainer(ctx, id)
		if err != nil {
			errCh <- err
			return
		}

		logOpts := container.LogsOptions{
			ShowStdout: true,
			ShowStderr: true,
			Follow:     opts.Follow,
			Timestamps: true,
			Tail:       opts.Tail,
		}
		if !opts.Since.IsZero() {
			logOpts.Since = opts.Since.UTC().Format(time.RFC3339Nano)
		}

		rc, err := c.cli.ContainerLogs(ctx, id, logOpts)
		if err != nil {
			errCh <- fmt.Errorf("stream logs for %q: %w", id, err)
			return
		}
		defer func() { _ = rc.Close() }()
		stopClose := CloseOnCancel(ctx, rc)
		defer stopClose()

		if err := DemuxStream(ctx, rc, info.TTY, info, out); err != nil && ctx.Err() == nil {
			errCh <- err
		}
	}()

	return out, errCh
}

// FetchLogs reads a bounded snapshot of logs for a container without following indefinitely.
func (c *Client) FetchLogs(ctx context.Context, id string, opts LogOptions) ([]LogLine, error) {
	opts.Follow = false
	info, err := c.InspectContainer(ctx, id)
	if err != nil {
		return nil, err
	}

	logOpts := container.LogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Follow:     false,
		Timestamps: true,
		Tail:       opts.Tail,
	}
	if !opts.Since.IsZero() {
		logOpts.Since = opts.Since.UTC().Format(time.RFC3339Nano)
	}

	rc, err := c.cli.ContainerLogs(ctx, id, logOpts)
	if err != nil {
		return nil, fmt.Errorf("fetch logs for %q: %w", id, err)
	}
	defer func() { _ = rc.Close() }()

	// Drain into memory via DemuxStream so TTY and multiplexed formats share one code path.
	var buf bytes.Buffer
	if _, err := buf.ReadFrom(rc); err != nil {
		return nil, fmt.Errorf("read logs for %q: %w", id, err)
	}

	out := make(chan LogLine, 256)
	done := make(chan error, 1)
	go func() {
		defer close(out)
		done <- DemuxStream(ctx, &buf, info.TTY, info, out)
	}()

	var lines []LogLine
	for l := range out {
		lines = append(lines, l)
	}
	if err := <-done; err != nil && ctx.Err() == nil {
		return nil, err
	}
	return lines, nil
}

// WatchEvents monitors container lifecycle events (start, stop, die, oom, restart, kill).
func (c *Client) WatchEvents(ctx context.Context, ids []string) (<-chan LifecycleEvent, <-chan error) {
	out := make(chan LifecycleEvent, 32)
	errCh := make(chan error, 1)

	go func() {
		defer close(out)
		defer close(errCh)

		f := filters.NewArgs()
		f.Add("type", string(events.ContainerEventType))
		for _, id := range ids {
			if strings.TrimSpace(id) != "" {
				f.Add("container", id)
			}
		}

		msgCh, eCh := c.cli.Events(ctx, events.ListOptions{Filters: f})
		for {
			select {
			case <-ctx.Done():
				return
			case err, ok := <-eCh:
				if !ok {
					return
				}
				if err != nil && ctx.Err() == nil {
					errCh <- err
					return
				}
			case msg, ok := <-msgCh:
				if !ok {
					return
				}
				action := string(msg.Action)
				switch action {
				case "die", "oom", "stop", "start", "restart", "kill":
				default:
					continue
				}
				ts := time.Unix(0, msg.TimeNano)
				if msg.TimeNano == 0 {
					ts = time.Unix(msg.Time, 0)
				}
				ev := LifecycleEvent{
					ContainerID:    msg.Actor.ID,
					ContainerName:  msg.Actor.Attributes["name"],
					ComposeService: msg.Actor.Attributes["com.docker.compose.service"],
					Action:         action,
					ExitCode:       msg.Actor.Attributes["exitCode"],
					Timestamp:      ts,
				}
				select {
				case out <- ev:
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	return out, errCh
}

type targetEventWatcher interface {
	WatchTargetEvents(ctx context.Context, t Target) (<-chan LifecycleEvent, <-chan error)
}

// WatchEventsForTarget watches lifecycle events across a Compose project (including newly rebuilt containers)
// when supported by reader, falling back to container-ID filtering otherwise.
func WatchEventsForTarget(ctx context.Context, reader Reader, t Target) (<-chan LifecycleEvent, <-chan error) {
	if tw, ok := reader.(targetEventWatcher); ok {
		return tw.WatchTargetEvents(ctx, t)
	}
	ids := make([]string, 0, len(t.Containers))
	for _, c := range t.Containers {
		ids = append(ids, c.ID)
	}
	return reader.WatchEvents(ctx, ids)
}

// WatchTargetEvents monitors container lifecycle events by Compose project label so rebuilt containers are detected automatically.
func (c *Client) WatchTargetEvents(ctx context.Context, t Target) (<-chan LifecycleEvent, <-chan error) {
	if t.Kind != TargetKindCompose || strings.TrimSpace(t.Name) == "" {
		ids := make([]string, 0, len(t.Containers))
		for _, info := range t.Containers {
			ids = append(ids, info.ID)
		}
		return c.WatchEvents(ctx, ids)
	}

	out := make(chan LifecycleEvent, 32)
	errCh := make(chan error, 1)

	go func() {
		defer close(out)
		defer close(errCh)

		f := filters.NewArgs()
		f.Add("type", string(events.ContainerEventType))
		f.Add("label", "com.docker.compose.project="+t.Name)

		msgCh, eCh := c.cli.Events(ctx, events.ListOptions{Filters: f})
		for {
			select {
			case <-ctx.Done():
				return
			case err, ok := <-eCh:
				if !ok {
					return
				}
				if err != nil && ctx.Err() == nil {
					errCh <- err
					return
				}
			case msg, ok := <-msgCh:
				if !ok {
					return
				}
				action := string(msg.Action)
				switch action {
				case "die", "oom", "stop", "start", "restart", "kill":
				default:
					continue
				}
				ts := time.Unix(0, msg.TimeNano)
				if msg.TimeNano == 0 {
					ts = time.Unix(msg.Time, 0)
				}
				ev := LifecycleEvent{
					ContainerID:    msg.Actor.ID,
					ContainerName:  msg.Actor.Attributes["name"],
					ComposeService: msg.Actor.Attributes["com.docker.compose.service"],
					Action:         action,
					ExitCode:       msg.Actor.Attributes["exitCode"],
					Timestamp:      ts,
				}
				select {
				case out <- ev:
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	return out, errCh
}

// Close releases underlying Docker SDK HTTP connections.
func (c *Client) Close() error {
	return c.cli.Close()
}

// GroupTargets groups Compose containers by project and returns Compose targets before standalone ones.
func GroupTargets(containers []ContainerInfo) []Target {
	composeGroups := make(map[string][]ContainerInfo)
	var standalone []ContainerInfo

	for _, c := range containers {
		if strings.TrimSpace(c.ComposeProject) != "" {
			composeGroups[c.ComposeProject] = append(composeGroups[c.ComposeProject], c)
		} else {
			standalone = append(standalone, c)
		}
	}

	projects := make([]string, 0, len(composeGroups))
	for p := range composeGroups {
		projects = append(projects, p)
	}
	sort.Strings(projects)

	targets := make([]Target, 0, len(projects)+len(standalone))
	for _, p := range projects {
		members := composeGroups[p]
		sort.Slice(members, func(i, j int) bool {
			if members[i].ComposeService != members[j].ComposeService {
				return members[i].ComposeService < members[j].ComposeService
			}
			return members[i].Name < members[j].Name
		})
		targets = append(targets, Target{
			Kind:       TargetKindCompose,
			Name:       p,
			Containers: members,
		})
	}

	sort.Slice(standalone, func(i, j int) bool {
		return standalone[i].Name < standalone[j].Name
	})
	for _, c := range standalone {
		targets = append(targets, Target{
			Kind:       TargetKindContainer,
			Name:       c.Name,
			Containers: []ContainerInfo{c},
		})
	}

	return targets
}

// ResolveHostPath maps a container POSIX path to a host path using the longest matching bind mount.
// If no mount matches and fallbackRoot is non-empty, the cleaned relative path is joined under fallbackRoot.
func ResolveHostPath(mounts []Mount, containerPath string, fallbackRoot string) string {
	normTarget := path.Clean(strings.ReplaceAll(strings.TrimSpace(containerPath), "\\", "/"))
	if normTarget == "." || normTarget == "" {
		return ""
	}

	var bestMount Mount
	bestLen := -1
	for _, m := range mounts {
		dest := path.Clean(strings.ReplaceAll(strings.TrimSpace(m.Destination), "\\", "/"))
		if dest == "" || dest == "." || dest == "/" {
			continue
		}
		if normTarget == dest || strings.HasPrefix(normTarget, dest+"/") {
			if len(dest) > bestLen {
				bestLen = len(dest)
				bestMount = m
			}
		}
	}

	if bestLen >= 0 {
		dest := path.Clean(strings.ReplaceAll(bestMount.Destination, "\\", "/"))
		rel := strings.TrimPrefix(normTarget, dest)
		rel = strings.TrimPrefix(rel, "/")
		hostSrc := normalizeMountSource(bestMount.Source, runtime.GOOS)
		return filepath.Join(hostSrc, filepath.FromSlash(rel))
	}

	if strings.TrimSpace(fallbackRoot) != "" {
		rel := strings.TrimPrefix(normTarget, "/")
		// Strip common container app root prefixes like "app/" or "src/" fallback cleanly.
		if idx := strings.Index(rel, "/"); strings.HasPrefix(rel, "app/") && idx >= 0 {
			rel = rel[idx+1:]
		}
		return filepath.Join(fallbackRoot, filepath.FromSlash(rel))
	}

	return ""
}

// normalizeMountSource translates Docker Desktop WSL2 mount prefixes into Windows drive paths.
func normalizeMountSource(src, goos string) string {
	trimmed := strings.TrimSpace(src)
	if goos != "windows" || trimmed == "" {
		return trimmed
	}
	norm := strings.ReplaceAll(trimmed, "\\", "/")
	for _, prefix := range []string{"/run/desktop/mnt/host/", "/host_mnt/", "/mnt/"} {
		if len(norm) > len(prefix) && strings.HasPrefix(strings.ToLower(norm), prefix) {
			rest := norm[len(prefix):]
			drive := rest[0]
			if (drive >= 'a' && drive <= 'z') || (drive >= 'A' && drive <= 'Z') {
				if len(rest) == 1 {
					return strings.ToUpper(string(drive)) + `:\`
				}
				if rest[1] == '/' {
					tail := strings.ReplaceAll(strings.TrimPrefix(rest[2:], "/"), "/", `\`)
					if tail == "" {
						return strings.ToUpper(string(drive)) + `:\`
					}
					return strings.ToUpper(string(drive)) + `:\` + tail
				}
			}
		}
	}
	return trimmed
}

func cleanContainerName(names []string) string {
	if len(names) == 0 {
		return ""
	}
	return strings.TrimPrefix(names[0], "/")
}

func shortID(id string) string {
	if len(id) > 12 {
		return id[:12]
	}
	return id
}
