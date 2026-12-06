package docker

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"devbox/internal/commanderror"
)

// Kind names the container CLI that Runtime drives. Podman accepts the same
// commands as Docker, so the differences live in a few Podman-only arguments
// below rather than in a separate implementation.
type Kind string

const (
	Docker Kind = "docker"
	Podman Kind = "podman"
)

// RuntimeEnv overrides automatic runtime selection.
const RuntimeEnv = "DEVBOX_RUNTIME"

// Select picks the container CLI. An override must name docker or podman.
// Without one, the only installed CLI is used. When both are installed,
// "docker" may be Podman's compatibility wrapper (the podman-docker package).
// Podman is then the only real runtime, so it is used. Two real runtimes are
// ambiguous, so the user must set the override. An override of docker that
// names the wrapper is refused, because Docker handling would skip the Podman
// options and break workspace access and builds.
//
// dockerVersion reports `docker --version` output. It runs only when both
// commands are installed. If it fails, docker is treated as real Docker.
//
// A selection failure becomes a Runtime whose commands all fail with
// docker_unavailable, the same code as a CLI that cannot be executed, so
// callers report the selection problem instead of a generic access failure.
// Commands that never touch containers, such as config editing, keep working.
func Select(override string, lookPath func(string) (string, error), dockerVersion func() (string, error)) Runtime {
	kind, err := selectKind(override, lookPath, dockerVersion)
	if err != nil {
		return Runtime{Runner: failingRunner{err}}
	}
	return Runtime{Kind: kind, Runner: ExecRunner{Binary: string(kind)}}
}

// SelectInstalled applies Select to the process environment and PATH.
func SelectInstalled(getenv func(string) string) Runtime {
	return Select(getenv(RuntimeEnv), exec.LookPath, installedDockerVersion)
}

func installedDockerVersion() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, string(Docker), "--version").Output()
	return string(out), err
}

func selectKind(override string, lookPath func(string) (string, error), dockerVersion func() (string, error)) (Kind, error) {
	switch Kind(override) {
	case Docker, Podman, "":
	default:
		return "", commanderror.New("docker_unavailable", fmt.Sprintf("%s must be docker or podman, not %q.", RuntimeEnv, override), "", nil)
	}
	_, dockerErr := lookPath(string(Docker))
	_, podmanErr := lookPath(string(Podman))
	// The wrapper needs podman, so only installations with both can have it.
	wrapper := false
	if dockerErr == nil && podmanErr == nil && Kind(override) != Podman {
		// Podman prints "podman version X" and Docker prints "Docker version X".
		version, err := dockerVersion()
		wrapper = err == nil && strings.HasPrefix(strings.ToLower(strings.TrimSpace(version)), "podman ")
	}
	switch {
	case Kind(override) == Docker && wrapper:
		return "", commanderror.New("docker_unavailable", fmt.Sprintf("docker is Podman's compatibility wrapper (podman-docker). Set %s=podman.", RuntimeEnv), "", nil)
	case override != "":
		return Kind(override), nil
	case wrapper:
		return Podman, nil
	case dockerErr == nil && podmanErr == nil:
		return "", commanderror.New("docker_unavailable", fmt.Sprintf("Both docker and podman are installed. Set %s=docker or %s=podman.", RuntimeEnv, RuntimeEnv), "", nil)
	case podmanErr == nil:
		return Podman, nil
	case dockerErr == nil:
		return Docker, nil
	}
	return "", commanderror.New("docker_unavailable", "Cannot find docker or podman on PATH.", "", dockerErr)
}

type failingRunner struct{ err error }

func (f failingRunner) Run(context.Context, Command) error { return f.err }

// binary is the command shown in suggested next steps.
func (r Runtime) binary() string {
	if r.Kind == Podman {
		return string(Podman)
	}
	return string(Docker)
}

// DefaultNetwork names the network a container joins when its config selects
// "default". Rootless Podman's own default (pasta) cannot attach secondary
// networks, so Podman sessions use Podman's bridge network instead.
func (r Runtime) DefaultNetwork() string {
	if r.Kind == Podman {
		return "podman"
	}
	return "bridge"
}

// podmanCreateArgs make rootless Podman containers behave like Docker ones:
//   - keep-id maps the host user to the same UID inside the container. Without
//     it, bind-mounted workspace and state files appear root-owned and the
//     development user cannot write them.
//   - label=disable stops SELinux from blocking access to bind mounts from the
//     user's home, such as the workspace and the SSH socket.
func (r Runtime) podmanCreateArgs(network string) []string {
	if r.Kind != Podman {
		return nil
	}
	args := []string{"--userns=keep-id", "--security-opt=label=disable"}
	if network == "default" {
		args = append(args, "--network", r.DefaultNetwork())
	}
	return args
}

// untagArgs remove a Devbox image tag without discarding build cache.
// Docker BuildKit keeps its cache apart from images, so image rm is safe there.
// Podman's layer cache is made of image records, and image rm deletes the
// tagged image together with its untagged parents. Later builds would then
// rebuild every stage, so Podman only drops the name. `podman image prune`
// reclaims the space, as `docker builder prune` does for Docker.
func (r Runtime) untagArgs(tag string) []string {
	if r.Kind == Podman {
		return []string{"image", "untag", tag, tag}
	}
	return []string{"image", "rm", tag}
}

// podmanBuildArgs keep Dockerfile SHELL instructions working. Podman's default
// OCI image format ignores them, so RUN steps would silently use /bin/sh.
func (r Runtime) podmanBuildArgs() []string {
	if r.Kind != Podman {
		return nil
	}
	return []string{"--format", "docker"}
}
