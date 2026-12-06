package docker_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"devbox/internal/docker"
	"devbox/internal/docker/dockertest"
)

func TestSelectRuntime(t *testing.T) {
	installed := func(names ...string) func(string) (string, error) {
		return func(name string) (string, error) {
			if slices.Contains(names, name) {
				return "/usr/bin/" + name, nil
			}
			return "", errors.New("not found")
		}
	}
	realDocker := func() (string, error) { return "Docker version 27.3.1, build ce12230\n", nil }
	wrapper := func() (string, error) { return "podman version 5.8.10\n", nil }
	broken := func() (string, error) { return "", errors.New("exit status 1") }
	for _, tc := range []struct {
		name      string
		override  string
		installed []string
		version   func() (string, error)
		want      docker.Kind
		failure   string
	}{
		{name: "only docker", installed: []string{"docker"}, want: docker.Docker},
		{name: "only podman", installed: []string{"podman"}, want: docker.Podman},
		{name: "two real runtimes need an override", installed: []string{"docker", "podman"}, version: realDocker, failure: "Both docker and podman"},
		{name: "unreadable docker version needs an override", installed: []string{"docker", "podman"}, version: broken, failure: "Both docker and podman"},
		{name: "podman-docker wrapper selects podman", installed: []string{"docker", "podman"}, version: wrapper, want: docker.Podman},
		{name: "docker override refuses the wrapper", override: "docker", installed: []string{"docker", "podman"}, version: wrapper, failure: "compatibility wrapper"},
		{name: "docker override with real docker", override: "docker", installed: []string{"docker", "podman"}, version: realDocker, want: docker.Docker},
		{name: "docker override with unreadable version", override: "docker", installed: []string{"docker", "podman"}, version: broken, want: docker.Docker},
		{name: "podman override skips the probe", override: "podman", installed: []string{"docker", "podman"}, want: docker.Podman},
		{name: "override needs no lookup", override: "docker", want: docker.Docker},
		{name: "neither", failure: "Cannot find docker or podman"},
		{name: "invalid override", override: "nerdctl", installed: []string{"docker"}, failure: "must be docker or podman"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			version := tc.version
			if version == nil {
				version = func() (string, error) {
					t.Fatal("docker --version must only run when both runtimes are installed")
					return "", nil
				}
			}
			runtime := docker.Select(tc.override, installed(tc.installed...), version)
			err := runtime.Runner.Run(context.Background(), docker.Command{Args: []string{"version"}})
			if tc.failure != "" {
				if err == nil || !strings.Contains(err.Error(), tc.failure) {
					t.Fatalf("got %v, want failure containing %q", err, tc.failure)
				}
				return
			}
			if runtime.Kind != tc.want || runtime.Runner != (docker.ExecRunner{Binary: string(tc.want)}) {
				t.Fatalf("got %+v, want %s", runtime, tc.want)
			}
		})
	}
}

func createArgs(t *testing.T, kind docker.Kind, network string) []string {
	t.Helper()
	d := &dockertest.Daemon{}
	runtime := docker.Runtime{Runner: d, Kind: kind}
	plan := docker.CreatePlan{Name: "dbx-test", Image: "image", Network: network}
	owner := docker.Owner{Installation: strings.Repeat("a", 32), Session: strings.Repeat("b", 32), Workspace: "/work", LocalName: "project"}
	if _, err := runtime.Create(context.Background(), plan, owner); err != nil {
		t.Fatal(err)
	}
	return d.History()[0]
}

func TestPodmanCreateMatchesDockerBehavior(t *testing.T) {
	args := createArgs(t, docker.Podman, "default")
	for _, want := range []string{"--userns=keep-id", "--security-opt=label=disable"} {
		if !slices.Contains(args, want) {
			t.Fatalf("missing %s in %q", want, args)
		}
	}
	if i := slices.Index(args, "--network"); i < 0 || args[i+1] != "podman" {
		t.Fatalf("default network must be Podman's bridge network: %q", args)
	}
	args = createArgs(t, docker.Podman, "backend")
	if i := slices.Index(args, "--network"); i < 0 || args[i+1] != "backend" || slices.Contains(args[i+1:], "--network") {
		t.Fatalf("a configured network must be the only network flag: %q", args)
	}
	for _, arg := range createArgs(t, docker.Docker, "default") {
		if arg == "--network" || strings.HasPrefix(arg, "--userns") || strings.HasPrefix(arg, "--security-opt") {
			t.Fatalf("Docker create gained Podman option %q", arg)
		}
	}
}

func TestPodmanBuildArguments(t *testing.T) {
	for _, kind := range []docker.Kind{docker.Docker, docker.Podman} {
		d := &dockertest.Daemon{}
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "Dockerfile"), []byte("FROM debian\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		installation := strings.Repeat("a", 32)
		plan := docker.BuildPlan{Directory: dir, Dockerfile: filepath.Join(dir, "Dockerfile"), Tag: "dbx/session:test", NoProvenance: true, Installation: installation}
		if _, err := (docker.Runtime{Runner: d, Kind: kind}).Build(context.Background(), plan, &bytes.Buffer{}); err != nil {
			t.Fatal(err)
		}
		args := d.History()[0]
		i := slices.Index(args, "--format")
		if got := i >= 0 && args[i+1] == "docker"; got != (kind == docker.Podman) {
			t.Fatalf("%s build args: %q", kind, args)
		}
		// Podman rejects --provenance, which only Docker BuildKit understands.
		if got := slices.Contains(args, "--provenance=false"); got != (kind == docker.Docker) {
			t.Fatalf("%s provenance args: %q", kind, args)
		}
	}
}

// untagRunner records the removal command after a successful ownership check.
type untagRunner struct{ removal []string }

func (u *untagRunner) Run(_ context.Context, c docker.Command) error {
	if c.Args[0] == "image" && c.Args[1] == "inspect" {
		_, err := c.Stdout.Write([]byte(`[{"Id":"sha256:abc","Config":{"Labels":{"dbx.managed":"true","dbx.ownership":"1","dbx.installation":"` + strings.Repeat("a", 32) + `"}}}]`))
		return err
	}
	u.removal = c.Args
	return nil
}

func TestPodmanUntagKeepsBuildCache(t *testing.T) {
	for kind, want := range map[docker.Kind][]string{
		docker.Docker: {"image", "rm", "dbx/build:x"},
		docker.Podman: {"image", "untag", "dbx/build:x", "dbx/build:x"},
	} {
		runner := &untagRunner{}
		if err := (docker.Runtime{Runner: runner, Kind: kind}).Untag(context.Background(), "dbx/build:x", "sha256:abc", strings.Repeat("a", 32)); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(runner.removal, want) {
			t.Fatalf("%s removal %q, want %q", kind, runner.removal, want)
		}
	}
}

// inspectRunner answers image and container inspection the way Podman does,
// with image IDs that lack the "sha256:" prefix used by image listings.
type inspectRunner struct{}

func (inspectRunner) Run(_ context.Context, c docker.Command) error {
	switch strings.Join(c.Args[:2], " ") {
	case "image inspect":
		_, err := c.Stdout.Write([]byte(`[{"Id":"abc123"}]`))
		return err
	case "container ls":
		_, err := c.Stdout.Write([]byte("c1\n"))
		return err
	case "container inspect":
		_, err := c.Stdout.Write([]byte(`[{"Id":"c1","Name":"box","Image":"abc123"}]`))
		return err
	}
	return errors.New("unexpected command")
}

// multiTagRunner lists one row per tag of the matching image, as Podman does.
type multiTagRunner struct{}

func (multiTagRunner) Run(_ context.Context, c docker.Command) error {
	out := `[{"Id":"abc"}]`
	if c.Args[1] == "ls" {
		out = "sha256:abc\nsha256:abc\n"
	}
	_, err := c.Stdout.Write([]byte(out))
	return err
}

func TestTaggedImageAcceptsRepeatedRowsForOneImage(t *testing.T) {
	image, ok, err := (docker.Runtime{Runner: multiTagRunner{}, Kind: docker.Podman}).TaggedImage(context.Background(), "dbx/session:x")
	if err != nil || !ok || image.ID != "sha256:abc" {
		t.Fatalf("got %q %v %v", image.ID, ok, err)
	}
}

func TestInspectionUsesListingImageIDs(t *testing.T) {
	runtime := docker.Runtime{Runner: inspectRunner{}, Kind: docker.Podman}
	image, err := runtime.InspectImage(context.Background(), "dbx/session:test")
	if err != nil || image.ID != "sha256:abc123" {
		t.Fatalf("image ID %q, %v", image.ID, err)
	}
	c, ok, err := runtime.Inspect(context.Background(), "box")
	if err != nil || !ok || c.Image != "sha256:abc123" {
		t.Fatalf("container image %q, %v %v", c.Image, ok, err)
	}
}
