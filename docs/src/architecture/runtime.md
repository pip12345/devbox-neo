# Runtime architecture

Devbox separates **desired configuration** from the **recorded environment** it created. The application engine owns transitions between them. Linux locks, process identity, terminal APIs, and exit status are used directly.

## Component layout

All paths below are under `internal/`.

| Package | Owns |
|---|---|
| `cli`, `cliui` | Commands, synchronous workflows, rendering, terminal ownership |
| `app` | Lifecycle ordering, validation, locks, and external effects |
| `resource` | Config-directory creation, edits, optional files, deletion |
| `config` | Schemas, substitution, validation, merges |
| `artifact` | Ordered composition, provenance, captured build contexts |
| `environment` | Identity, desired specification, image plan, input comparison |
| `harness` | Definitions, defaults, declared mounts and capabilities |
| `store` | Records, external locks, leases, transfer journals |
| `filesync` | Managed file and shared-JSON reconciliation |
| `docker` | Typed Docker/Podman requests, runtime selection, and ownership checks |
| `sshshare` | SSH master processes, publication, revocation |
| `assets` | Installed agent guide, documentation, network-data bundle |
| `commanderror` | Typed failures and suggested next steps |

Commands translate operation-specific requests. They do not implement lifecycle policy. Creation and resolution accept workspace/config inputs. Access and recreation accept session targets. Docker consumes captured plans rather than reloading config. Harness-specific behavior belongs in declarations, not engine branches.

`environment.Request.RepairTarget` supplies a readable target for resolution errors and suggested repair commands. It is not the immutable ID used to authorize session operations.

## Core invariants

- Names locate resources. Labels authorize mutations.
- Container/image absence does not erase saved session identity, history or its comparison baseline. Only explicit recreation rebuilds an existing session from current selected config.
- Inspection never advances applied state.
- Ordinary access uses applied state. Only creation or explicit recreation applies desired configuration.
- Long commands use leases rather than holding operation locks throughout execution.
- Records and diagnostics do not contain env/auth values.
- A committed transfer destination must not be overwritten by recopying its source.

## Follow a subsystem

| Topic | Details |
|---|---|
| Create, start, attach, recover | [Lifecycle and applied state](lifecycle.md) |
| Config resolution, images, managed files | [Configuration and images](configuration.md) |
| Identity, locking, delete, transfer | [State and transactions](state.md) |
| Menus, terminal handoff, completion | [Interactive frontend](interactive.md) |
| Authentication and connection lifetime | [SSH sharing](ssh.md) |

## Container runtimes

`docker.SelectInstalled` picks the CLI once per process. `DEVBOX_RUNTIME` wins. Otherwise the only installed CLI is used, and a `docker` command whose `--version` reports Podman (the `podman-docker` wrapper) counts as Podman. Two real runtimes, or a `docker` override that names the wrapper, fail selection. A failed selection fails only container commands, with `docker_unavailable`.

Podman runs the same commands. `Runtime.Kind` gates its differences in `internal/docker/kind.go`, so callers never branch on the runtime:

- Rootless Podman maps the host user to a different container UID unless created with `--userns=keep-id`, which bind-mounted workspace and state files need.
- SELinux blocks bind mounts from the user's home unless labels are disabled for the container.
- Rootless Podman's default network (pasta) cannot attach secondary networks. Podman's `podman` bridge network stands in for Docker's `bridge` as the `default` primary network.
- Builds use the Docker image format so `SHELL` takes effect, and omit BuildKit's `--provenance`, which Podman rejects.
- Podman's layer cache is made of image records. `image rm` deletes the untagged parents that hold it, so Podman untags temporary build images instead.
- Podman inspection reports image IDs without `sha256:` and lists one row per tag. Inspection results are normalized to the listing form.

Records do not store the runtime. A home used with a different runtime sees its containers and images as missing.

## Error ownership and rendering

Owners return `commanderror.Error` with a code, safe message, target, cause, and optional `Step` values. Preserve filesystem absence through wrapping until the owning layer can distinguish it from corrupt state. Use `errors.Is`. Never classify failures by display text.

`cli.Execute` renders errors. Human failures go to stderr. JSON-capable commands emit a structured object on stdout. Child streams pass through, and a child/Docker exit status stays authoritative when cleanup also fails. CLI-owned partial-result errors retain confirmed deletions or incomplete usage scans alongside the cause. JSON includes `partial_result` in the error document.

`Step.Reason` labels a shell-quoted command. `Then` expresses a sequence and `Or` an alternative. Suggestions are data, never automatic recovery actions or permission to add Force.

Two target forms must survive presentation:

- Missing-session/config hints retain the spelling entered by the user.
- Known sessions and transfer retries retain exact identities/endpoints.

Carry an explicit home into suggested commands. Display metadata must not become an alternative source of configuration or identity.

## Validation

Unit tests use temporary homes and a command-boundary Docker fake to verify ordering, ownership, redaction, locks, recovery, and partial failures. `make test-fast` runs the suite. `make check` also formats, race-tests, and builds.

Real installer execution, provider login, Docker integration, and host-terminal acceptance are separate checks. Record unpassed gates in `docs/dev/progress.md`, not in user onboarding pages.
