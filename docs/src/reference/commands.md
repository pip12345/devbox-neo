# Commands

Prefix commands in the tables with `dbx`. For example, `open <target>` means `dbx open <target>`. Use `dbx <command> --help` for options. For a walkthrough, start with [Getting started](../guides/getting-started.md).

Notation: replace `<placeholders>` and uppercase values such as `NAME` with your own values. `[brackets]` mark optional parts, `|` separates alternatives, and `…` or `...` means an input can repeat. Do not type the notation itself.

## Global options and targets

| Input | Meaning |
|---|---|
| `--home PATH` | Devbox home (overrides `DEVBOX_HOME`, then `~/.devbox-neo`) |
| `DEVBOX_RUNTIME` | `docker` or `podman`. Needed only when real Docker and Podman are both installed. Otherwise Devbox uses the installed runtime, and the `docker` command from `podman-docker` counts as Podman. Keep one runtime per home, because sessions only see containers and images from the runtime that created them |
| `<target>` | A project folder or exact public session name from `list` |
| `--name NAME` | Select a folder-local session instead of the folder default |
| `.` | Current folder |

- A folder alone requires a saved default, even if it has only one session. Use `--name NAME` to select another session in that folder.
- An exact public session name from `dbx list`, such as `dbx-api-123456abcdef.work`, works from any directory. A local name alone, a raw ID, or a Docker name is not a session target.
- Use `./` or an absolute path for a project folder whose basename starts with `dbx-`.

## Interactive frontend

| Command | Opens |
|---|---|
| No subcommand | Session browser |
| `config` | Local and named-config browser |

Enter opens the selected object's menu. It does not launch a harness. Sessions expose lifecycle, config, network, transfer, rename, SSH, and deletion operations directly. See [keyboard controls](output.md#interactive-menus).

These browsers require terminal input/output. Otherwise, including `TERM=dumb`, they show help. Explicit commands remain available for scripts.

## Environment lifecycle

| Command | Effect |
|---|---|
| `create <folder> --name NAME --config REF [--default]` | Create a stopped session. Repeat `--config` for an ordered list |
| `open <target> [-- args...]` | Launch the harness |
| `start <target>` | Keep running until Stop, including after Docker restarts. With Podman, reboot survival needs `systemctl --user enable podman-restart.service` and `loginctl enable-linger` |
| `stop <target> [--force]` | Stop and clear keep-running intent |
| `shell <target>` | Open a shell in `/workspace` |
| `exec <target> -- <argv...>` | Run a command without implicit shell parsing |
| `logs <target> [-f] [--tail N\|all]` | Docker logs (default tail `100`) |
| `recreate <target> [--container] [--harness] [--image] [--force]` | Apply current config, replacing the container/image only as needed |
| `recreate --all [--container] [--harness] [--image] [--force]` | Apply current config to all saved sessions, including missing containers |

Creation selects a folder default only when requested and never launches the harness. In a terminal, missing name/config inputs open the creation form. Scripts must supply both. Container settings belong in configs, not `create` flags.

Only `recreate` replaces a missing container. `open`, `start`, `shell`, `exec`, and `ssh` do not.

Recreate keeps saved history and the previous running/stopped state, but may briefly restart the container. **Container replacement loses local files and tools.**

- `--container` forces container replacement.
- `--harness` refreshes the harness installation and replaces the container. With `--all`, the harness is installed once per image. Earlier image stages, including custom Dockerfiles, may use cache.
- `--image` forces an uncached build of every controlled image stage and container replacement. It takes precedence over `--harness`.
- These options do not permit interruption of attached commands.
- `--force` permits interruption and always replaces the container. After interruption, an automatic session is stopped. An explicitly started session keeps running.

`recreate --all` continues after per-session failures and keeps completed changes. Failures or cancellation return a nonzero exit status. Cancellation stops further attempts.

Open and stop/start do not apply config edits. Docker logs are not harness conversation transcripts.

### Creation and launch options

| Option | Applies to | Meaning |
|---|---|---|
| `--name NAME` | create | Required local name (prompted when omitted in a terminal) |
| `--config REF` | create | Config name/path. Repeat in application order |
| `--default` | create | Make the new session the folder default, replacing any existing selection |
| `--continue`, `-c` | open | Resume the previous harness conversation |
| `--harness-arg ARG` | open | One-off argument (repeatable) |
| `-- args...` | open | One-off arguments appended last |

Configured arguments precede continuation and one-off arguments. One-off arguments are not saved. Without manual Start, the last attached command stops the container. Open, Shell, and Exec allow concurrent attachments, including when the recorded container needs starting.

## Inspection

| Command | Output |
|---|---|
| `list [folder] [--sort folder\|name\|last-active] [--wide] [--json]` | Sessions, including missing containers. Public session names are always shown. `--wide` adds config chains, IDs, storage paths, container names and exact activity details |
| `status [--json]` | Configuration health for all sessions |
| `status <target> [--json]` | One session's state, active commands, and pending changes |

Checks compare local inputs, not upstream releases. See [output formats](output.md).

## Configuration commands

| Command | Effect |
|---|---|
| `config create [name\|path]` | Create a config through the overview. A supplied destination prefills it |
| `config edit <name\|path>` | Edit settings or add optional files |
| `config list [--json]` | Named configs under the selected home, including invalid entries |
| `config show <name\|path> [--json]` | One config over built-in defaults, with provenance and redaction |
| `config users <name\|path> [--json]` | Saved sessions using the config directory |
| `config delete <name> [--force] [--json]` | Delete an unused named config and its files |
| `edit <folder>` | Choose a session's configs or change the folder default |
| `edit <folder> --name NAME` | Edit a folder-local session's selected configs |
| `edit <session>` | Edit an exact session's selected configs |
| `edit <target> --workspace PATH [--json]` | Save a new workspace reference. Requires explicit recreation and clears a matching old-folder default |
| `edit <target> --show [--json]` | Combined settings (folder targets require `--name`) |
| `edit <target> --config REF [--config REF…] [--json]` | Replace the entire ordered config selection (folder targets require `--name`) |

`--config` requires at least one reference and replaces the list in flag order. Config selection, workspace changes, inspection, and default selection are separate operations. They cannot be combined in one invocation.

`--workspace` requires a public session name or explicit `--name`. It changes the referenced project folder, not the session ID or storage location. Recreate is required to mount the new folder.

Settings edits save immediately. Nested config creation adds its result to the session draft. That config remains saved if the draft is cancelled. [Config reference](configuration.md) covers paths and merge rules.

`config create` rejects an existing `config.json`. Optional-file creation preserves existing files. `config delete` accepts direct named directories only, not symlinks or arbitrary paths. It refuses configs still needed by saved sessions. Its `--force` skips confirmation, not usage checks, and is required with `--json`.

`config create` and `config edit` support these setup flags:

| Flag | Meaning |
|---|---|
| `--harness NAME` | Set the config's harness |
| `--artifact NAME` | Add `harness-config`, `setup.sh`, `before-open.sh`, or `docker/Dockerfile` (repeatable/comma-separated) |
| `--artifact-harness NAME` | Harness whose files to generate (requires `harness-config`) |
| `--json` | Structured result without prompts |

Supplying setup flags runs directly. A destination is required outside interactive creation. Harness-file generation uses `--artifact-harness`, then the config's harness. It fails if neither selects one. Non-interactive edit requires an explicit operation.

## Folder defaults

| Command | Effect |
|---|---|
| `edit <folder>` | Set/Clear default from the folder overview |
| `edit <folder> --name NAME --default` | Select a named session |
| `edit <session> --default` | Select that exact session |
| `edit <target> --clear-default` | Clear without selecting a replacement |

The browser offers Make/Clear folder default in the session menu. Selection does not launch anything. `--clear-default` cannot combine with `--name`, `--default`, `--show`, or `--config`.

## Required migrations

When **Migration required** appears, **Migrate** updates the selected home and continues your command only after success. **Exit** leaves it unchanged.

Review the screen's listed effects before agreeing. **Some migrations move saved data, change session IDs/target names, and remove containers and their local files/tools.** The screen explains what is kept and any required next steps.

Follow the screen's prerequisites and close other Devbox commands before migrating. Do not use older builds with the updated home. If migration fails, fix the reported problem and retry. Scripts and `--json` calls cannot approve migration. Run `dbx` in a terminal with the same home. Help, version and completion remain available. Migration does not import old Devbox data.

## SSH sharing

```sh
dbx ssh <target> <destination> [--host-master] [--insecure]
```

| Option / input | Meaning |
|---|---|
| Destination | Hostname, SSH alias, IP address, or `user@host` |
| Default mode | SSH runs inside the container |
| `--host-master` | Use the host's SSH configuration and network for this invocation |
| `--insecure` | Disable destination host-key verification for this invocation without reading or saving known-host keys |
| Client config | `/devbox/ssh/config` (exact client command printed after authentication) |
| End sharing | Ctrl-C in the host terminal |

Requires a foreground host terminal for authentication. Multiple destinations may be shared. Active duplicates are refused. Normal OpenSSH settings control keys, ports, ProxyJump, agent forwarding, and X11 forwarding. Client forwarding requests require support from the master.

**`--insecure` permits server impersonation.** Use it only when you accept that risk, such as for disposable VMs. It works in either master mode. ProxyJump hosts retain their own SSH checks.

**Host mode grants the container broader host/network access.** Connections are not transferred or automatically reconnected. See the [SSH guide](../guides/ssh.md).

## Networks

| Command | Effect |
|---|---|
| `network inspect <target>` | Networks, addresses, and gateways as JSON |
| `network env <target> [--get NAME]` | Shell exports, or one raw value |
| `network connect <network> <target>` | Attach and save an existing secondary network |
| `network disconnect <network> <target>` | Detach and forget a secondary network |
| `network inspect --all` | Per-session network facts, failures and summary as JSON |
| `network connect <network> --all` | Attach and save the network for all eligible current sessions |
| `network disconnect <network> --all` | Detach and forget the network for all eligible current sessions |

Connections made through dbx survive stop/start and container replacement. Connections added directly through Docker are not saved unless selected with `network connect`. Repeated requests are unchanged once the attachment and saved choice match. The primary network cannot be detached. Host networking rejects port publishing and secondary attachments. Devbox does not create user networks.

Network `--all`:

- Selects current sessions in the chosen home. Cannot combine with a target or `--name`.
- Never starts or recreates containers.
- Skips missing containers. Connect/disconnect also skips host-network containers and primary-network disconnects.
- Continues after failures and keeps completed changes. Failures or cancellation return a nonzero exit status. Cancellation stops further attempts.

Exports include `DEVBOX_HOST`, `DEVBOX_NETWORK`, `DEVBOX_PRIMARY_NETWORK`, and `DEVBOX_DEFAULT_GATEWAY_IP`. Container copies live under `/devbox/network/` and refresh during Devbox access/preparation and network changes.

## Transfers

```sh
dbx copy <target> [destination-folder] [--as NAME] [--move]
dbx copy <source-session> --abort [--json]
dbx rename <target> --to NAME [--dry-run] [--json]
```

| Option | Meaning |
|---|---|
| `--name NAME` | Source session within a folder target |
| `--as NAME` | Destination local name (defaults to the source name) |
| `--move` | Remove the source after the destination is ready |
| `--abort` | Discard an incomplete copy and keep the source |
| `--dry-run` | Preview without transferring |
| `--json` | Structured result |

Omitting the destination keeps the source workspace. Starting a transfer requires an unused destination, no active commands in either session, and valid destination configs. Copy requires a stopped/absent source and leaves the destination stopped. Move preserves its running/stopped state.

Only declared harness state transfers. Project/config files, container-local tools, auth, caches, and live connections do not. Relative config references follow the destination. Fixed ones keep their paths. Neither operation selects a destination default.

`--abort` is available only before the destination is ready. It requires the exact public source session name and cannot combine with a destination, `--as`, `--move`, `--name`, or `--dry-run`. Otherwise, fix the error and retry the original transfer command.

JSON uses `clone` for Copy and `relocate` for Move. Successful abort adds `aborted: true`.

`rename --to NAME` changes the local and public session name. Its ID, storage, container, history, and default are unchanged. The old public name is not retained as an alias. It accepts `--name` for source selection, `--dry-run`, and `--json`, and runs without prompting.

## Deletion

```sh
dbx delete <target>... [--container|--session]
dbx delete [filters...] --container|--session
dbx delete --container-name NAME --container
dbx delete --incomplete-dir DIRECTORY --session
```

| Flag | Meaning |
|---|---|
| `--container-name NAME` | Select an unmatched managed Docker instance (requires `--container`) |
| `--incomplete-dir DIRECTORY` | Select files under `sessions/` without a record (requires `--session`) |
| `--container` | Remove containers, retaining saved session data and images |
| `--session` | Remove containers, saved data/history, and session image tags |
| `--force` | Allow interruption of attached container commands |
| `--dry-run` | Preview |
| `--json` | Structured result |
| `--all` | All saved sessions and unmatched managed containers |
| `--stopped` | Existing stopped containers |
| `--orphaned` | Saved sessions without containers |
| `--older-than DURATION` | Recorded inactivity longer than a positive duration, such as `720h` |

**Scope flags skip confirmation** and are required for scripts, JSON, and dry runs. Without one, a terminal asks about containers first, then saved data. Declining the second question does not undo container removal.

The browser instead displays the chosen scope and confirms its applicable phases. Container only never removes saved data.

- Choose one scope: `--container` or `--session`, not both.
- Exact targets cannot combine with filters. When several filters are supplied, a target must match all of them.
- `--name` requires an explicit target.
- Force does not expand scope or bypass saved-data idle checks.

Project files, configs, auth, and caches are outside both deletion scopes.

## Completion

For persistent Bash setup, add these lines to `~/.bashrc`, replacing the checkout path:

```bash
export PATH="/path/to/devbox/bin:$PATH"
source <(dbx completion bash)
```

Reload with `source ~/.bashrc`. Other shells use `completion zsh`, `completion fish`, or `completion powershell`.

Completion is read-only. Regenerate and reload scripts after updating the CLI.

## Version

`version` prints the build version.
