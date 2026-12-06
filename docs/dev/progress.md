# Implementation progress

The approved scope is [rewrite-plan.md](rewrite-plan.md), with the [environment-model changes](environment-model-plan.md) and the replacement [folder-local sessions and explicit configs](generic-config-alternative.md). Legacy chats remain in old Devbox; the legacy Devbox import tool has been removed. Earlier milestone entries below are historical delivery records, not current build instructions.

The executable and completion target are `dbx`; the home remains `~/.devbox-neo`. Schema 8 uses complete 12-character session IDs, metadata-derived public names, and ID-backed data trees. Preceding schemas 6/7 require explicit agreement through the migration gate; there is no automatic adoption or legacy Devbox importer.

The initial session-structure refactor delivered schema 6 with ID-based lookup/locks/leases, independent resource names, metadata-only rename and explicit workspace edits. Its validation passed without a migration/reset path at that stage. The current schema-7 cutover and validation are recorded below.

Local config discovery and CLI/menu rename implemented. Local discovery filters out config-layer parse failures without restricting directory names or requiring runnable settings. Invalid named configs remain visible for repair. `make test-fast` passes, including parser-boundary and picker regressions. Live Docker and manual terminal acceptance remain unrun.

## Podman runtime: implemented, live Docker regression pending

- `DEVBOX_RUNTIME` and automatic selection choose Docker or Podman. The `podman-docker` wrapper counts as Podman. Podman containers get keep-id user mapping, disabled SELinux labels and the `podman` default network. Builds use the Docker format without `--provenance`, and temporary build images are untagged so Podman keeps its layer cache.
- `make test-fast` passes. Integration tests select the runtime the same way as the CLI. Against rootless Podman 5.8 in an Incus container, all live tests pass except the SSH test's `host=true` case: its fixture reaches the container's IP from the host, which rootless Podman networks do not allow.
- Inside Incus, Podman cannot stop a container with live exec sessions unless the Incus container sets `security.syscalls.deny_default=false`, because the default seccomp policy blocks `open_by_handle_at`.
- Live Docker, SELinux enforcement, real `--host-master` targets and manual terminal acceptance remain unrun.

## Session list config visibility

Only config chains move to `--wide`. The other default columns and JSON remain unchanged. Full fast-suite equivalent and CLI vet pass, including column and terminal-marker regressions.

## Deletion review fixes: implemented, live acceptance pending

- Captured retries retain ownership and recheck failures. Deletion work items own phase progress, and partial JSON no longer duplicates the batch report.
- Fast-suite equivalent, repeated regressions, vet and CLI build pass. Live Docker, race and manual terminal acceptance remain unrun.

## Shared target execution and best-effort deletion: implemented, live acceptance pending

- Recreation, networking and deletion share target execution and reporting. Deletion keeps its locks and two confirmation phases, retains partial effects, and continues with unrelated targets after failures.
- Automated regressions, vet and CLI build pass. Live Docker, race and manual terminal acceptance remain unrun.

## Best-effort session batches and all-session networks: implemented, live acceptance pending

- Shared best-effort execution now serves `recreate --all` and all-session network CLI/UI operations. Individual failures no longer block unrelated sessions. Bulk deletion is unchanged.
- Full fast-suite equivalent, repeated regressions, vet and CLI build/help checks pass. Race checks were blocked by the missing C compiler. Live Docker and manual host-terminal acceptance remain unrun.

## Network failure diagnostics: implemented, live acceptance pending

- Failed startup checks actual attached network IDs and reports unavailable endpoints with inspection and explicit container-recreation guidance. Healthy access still skips network preflight, and diagnosis never reconnects or recreates anything.
- A failed in-container facts refresh after a secondary-network change now reports that the attachment change is applied and saved. The next session access retries the refresh without reconciling attachments.
- The full fast-suite equivalent passes using `.tools/go` (`make` is unavailable). Regressions cover stale primary/secondary IDs across access commands, unrelated failures, cancellation, retained Docker exit status and saved state, and connect/disconnect refresh failures without stopping the container. Live Docker and the reported one-off failure remain unverified.

## Harness refresh: implemented, live acceptance pending

- `recreate --harness` uses one fresh cache-busting token per invocation. With `--all`, matching parent images and installation inputs share the refreshed result. Saved-image reuse is bypassed. Earlier controlled stages remain cache-eligible. CLI and menu use the same recreation owner, preserving idle checks, saved history, identity and running intent. Full `--image` rebuilds still take precedence.
- The single-session and all-session Recreate forms expose Rebuild image harness layer, with cache and data-loss consequences before submission. Refresh applies current desired config and replaces containers, not live harness processes.
- The full `make test-fast` equivalent passes using `.tools/go` (`make` is unavailable). Coverage checks shared/fresh tokens, installation boundaries, full-image precedence, replacement/image reuse, failure retention, idle checks, bulk history/lifetime, CLI/menu wiring and cancellation. The real-Docker cache regression fails before the intermediate-attestation fix and passes afterward. Manual host-terminal acceptance remains unrun.

## Update-safe OpenCode launcher: implemented, live acceptance pending

- OpenCode retains its native executable at `.opencode/bin/opencode`. The image-owned launcher and shared-auth wrapper move to `.opencode/devbox/bin`, ahead of the native directory on PATH, so native installer replacement does not overwrite the launcher. Existing containers adopt this layout through explicit recreation. No persisted format change, compatibility fallback or migration was added.
- The full `make test-fast` equivalent passes using `.tools/go` (`make` is unavailable). Simulated native upgrade/update and installer replacement regressions preserve the launcher and auth wrapper and select the new native version. These regressions pass three repeated runs. Affected-package vet, CLI build, shell syntax and diff checks pass. Live Docker, real native updates and manual host-terminal acceptance remain unrun.

## Formatted menu Status screens: implemented, host acceptance pending

- Single-session Status shows grouped changes and all reasons first, then the next command and session/runtime details. All-session Status uses per-session sections instead of a wide text table. Results use green, amber, and red, while reasons remain normal text. Direct CLI text and JSON output are unchanged.
- Shared field rendering supports section headings and success styling. Next-command eligibility remains shared with direct Status output. Session pane focus keeps the same title and context, and folder menus retain their session count. Inactive browser controls retain their header space without advertising unavailable shortcuts.
- The full `make test-fast` equivalent passes using `.tools/go` (`make` is unavailable), along with affected-package vet and diff checks. Focus-layout and native pane-navigation regressions pass three repeated runs, confirming stable rows and no additional Docker calls during left/right navigation. Coverage also checks grouped reasons, scrolling, no-color output, stale-default repair, and direct CLI/JSON contracts. Live Docker and manual host-terminal acceptance remain unrun.

## Menu pending-change indicators — implemented, host acceptance pending

- Session lists show a compact amber `↻` for unapplied config changes. The preview and session menu distinguish runtime updates, container recreation, and image rebuilds, with a normal-text reason and full details in Status. Running/stopped and folder-default indicators stay independent.
- One invocation-local snapshot uses the shared status comparison on first display, explicit Refresh, and after operations. Saved edits invalidate it. Session/folder pane navigation reuses the captured result, with no Docker or config comparison on left/right transitions. Failed refreshes retain the displayed inventory without retrying on navigation. Changes are never applied automatically, and config/status failures leave access and repair actions available.
- The full `make test-fast` equivalent passes using `.tools/go` (`make` is unavailable), along with affected-package vet and diff checks. New regressions pass three repeated runs, covering amber/normal text, narrow/no-color layouts, unchanged default/runtime markers, failure handling, read-only browsing, refreshes, and clearing indicators after explicit recreation, including native-terminal coverage. Live Docker and manual host-terminal acceptance remain unrun.

## First-session default checkbox — implemented, host acceptance pending

- The creation form preselects Make folder default when saved inventory confirms the workspace has no sessions. Folder changes update the suggestion until an explicit checkbox or CLI flag choice takes priority. Cancellation and build retries retain their existing behavior. Direct CLI creation still requires `--default` to select a default.
- Regression coverage includes empty/existing workspaces, explicit choices, unreadable inventory, folder changes, retry preservation, and first creation through the native terminal UI. The full `make test-fast` equivalent passes using `.tools/go` (`make` is unavailable). Live Docker and manual host-terminal acceptance remain unrun.

## OpenCode backend port isolation — implemented, live acceptance pending

- The image-owned wrapper reuses a healthy native backend or selects and configures an available port before initial auth export and pending-write-back recovery. Startup remains under the existing per-store gate. Only the native bind-collision diagnostic permits up to three attempts; other startup failures and timeouts stop without exposing native logs. No Go lifecycle branches, network-mode exceptions, auth resets, or backend supervisor were added.
- Review reproduced two native v2.2.0 regressions: `service set port` can signal an unrelated process through a stale registration, and unconditional preparation starts a managed service despite `disabled: true`. Preparation now respects disabled mode and atomically updates only the port in the effective native config, preserving other fields without invoking the stop-bearing setter. Native read-back verifies the selected port before startup.
- Regressions cover healthy reuse, overlapping clients, collision retries/exhaustion, startup and configuration failures, pending-auth preservation, and native administration passthrough. Native checks cover an occupied default port, a forced bind race, separate stores in one network namespace, disabled mode, and a stale registration referencing only a disposable fixture process. Homes and credentials are synthetic. Existing images require explicit image recreation to adopt the wrapper.
- `make test-fast` passes with released OpenCode v2.2.0 native checks enabled. The stale-registration and disabled-service native regressions pass three repeated runs, and fake-backed auth/backend regressions pass five repeated runs. Affected-package vet, CLI build, shell syntax, formatting, and diff checks pass. Live Docker, real OAuth refresh, and manual host-terminal acceptance remain unrun.

## Recreation progress wording

- Implemented notices that describe what dbx is doing instead of giving instructions to the user. Replacement notices keep the plain-language data-loss warning on the same line. Runtime-only notices clearly say the existing container is kept. Lifecycle behavior is unchanged.
- Regression coverage checks every notice variant, warning layout, and delivery before Docker changes and child output. Manual host-terminal acceptance remains unrun.

## Concurrent OpenCode clients — implemented, live acceptance pending

- Multiple clients can use one Devbox session. A per-store gate serializes first/last-client transitions; shared locks protect active clients and orphaned foreground children. Only the first client imports shared credentials, and only the last client publishes changes against that original baseline. Separate stores remain concurrent, and conflicts and interrupted write-back retain their existing recovery rules.
- Added regressions for overlapping clients in either exit order, concurrent startup/exit, startup during final publication, terminal signals, killed groups, orphaned clients, write-back failure, and cross-store conflicts. The exact `make test-fast` Go command passes using `.tools/go` (`make` is unavailable); all OpenCode auth regressions pass ten repeated runs. Affected-package vet, shell syntax, formatting, and diff checks pass. Existing images require explicit image recreation to adopt the wrapper. Native OpenCode, live Docker, real OAuth refresh, and manual host-terminal acceptance remain unrun.

## Shared SSH keepalives — implemented, live acceptance pending

- Container and host SSH masters send keepalives after 30 seconds without server traffic and disconnect after 3 unanswered probes. These invocation options override SSH config values; authentication, shared-master ownership, and reconnect behavior are unchanged.
- The exact `make test-fast` Go command passes using `.tools/go` (`make` is unavailable). Subprocess argument coverage checks both keepalive options with and without `--insecure` and passes five repeated runs; affected-package vet, shell syntax, formatting, and diff checks pass. Live Docker and remote-network acceptance remain unrun.

## Remaining mixed-action menu headers — implemented, host acceptance pending

- Recreate, Copy or move, deletion, Manage configs, the config editor, and browser actions use the existing action-group headers. The plain-text config table retains its values and source columns while showing the same groups.
- Action order, numbering, shortcuts, confirmations, and persistence behavior are unchanged. The full fast-suite equivalent passes using `.tools/go` (`make` is unavailable), including group-order, unreadable-config, and existing native-terminal workflow regressions. Manual host-terminal acceptance remains unrun.

## Session creation menu headers — implemented, host acceptance pending

- The creation form uses the existing gutter groups: Name, Configs, Folder, and Create. Action order, draft behavior, and submission are unchanged.
- Group-header, action-order, and existing native-terminal creation tests pass, along with the full fast-suite equivalent using `.tools/go` (`make` is unavailable). Manual host-terminal acceptance remains unrun.

## Saved secondary networks — implemented, live acceptance pending

- dbx connections now survive container replacement. Connections added directly through Docker are not saved.
- Full fast-suite equivalent, repeated regressions, vet, and build pass. Live Docker and manual acceptance remain unrun.

## Invocation-only insecure SSH — implemented, live acceptance pending

- `dbx ssh --insecure` bypasses destination host-key checks in container and host-master modes, ignoring user/global known-host files without changing saved keys. Default checks, ProxyJump policy, authentication, and shared-master lifetime remain unchanged; no menu setting or saved-state change was added.
- The exact `make test-fast` Go command passes using `.tools/go` (`make` is unavailable), including CLI option propagation and subprocess argument coverage. Both new regressions pass five repeated runs; affected-package vet, CLI help/build, and diff checks pass. Tests use temporary homes and fake Docker/SSH; live Docker and manual host-terminal acceptance remain unrun.

## Documentation audience and learning flow — implemented, rendered-site acceptance pending

- The homepage and first-use guide now introduce the benefit, session/config/harness model, build prerequisites, and safety boundary before launching the agent. User references focus on behavior. Architecture sections retain implementation contracts with clearer grouping. Removed redundant menu wording and replaced semicolon-heavy prose in the affected pages with plain sentences.
- Corrected stale menu labels, clarified when saved config edits apply, and added command notation and a minimal custom-definition example. All 54 local links and heading anchors resolve. The example loads through `dbx config show` in a temporary home without Docker.
- The full `make test-fast` equivalent passes using `.tools/go` (`make` is unavailable), including embedded-documentation checks. Rendered-site and manual first-use acceptance remain unrun. No CLI behavior or agent-guide changes were made.

## Recreate force-option wording — implemented

- The recreate form now says “Force replacement even with attached commands”, retaining “Force” without the inconsistent colon. Behavior is unchanged.
- The full `make test-fast` equivalent passes using `.tools/go` (`make` is unavailable), including recreate-label coverage. Manual terminal acceptance remains unrun.

## Readable Docker instance names — implemented, live Docker pending

- New containers capture the public session name plus an eight-character creation suffix. Image aliases retain their existing ID/full-token format independently of display hints. Metadata edits do not rename live containers; explicit replacement adopts current hints without changing saved identity or storage.
- Finish or abort pending Copy/Move operations with the preceding build before updating: their pinned names use its generation rule. No session-data migration, automatic replacement, or old-name compatibility path was added.
- Full fast-suite equivalent, five repeated naming/creation/transfer regressions, affected-package vet, CLI build and diff checks pass using `.tools/go`. Existing opaque-name access and occupied-name failures are covered with fake Docker. Live Docker and race checks remain unrun.

## Integration-test progress and non-interactive opens — implemented, live Docker pending

- Every Docker lifecycle open uses `--version`, avoiding interactive harness startup during pending-config and recreation checks. The integration target uses `-v -p=1`: verbose multi-package output otherwise remains buffered until each package finishes. Lifecycle/SSH stages and command output stream while synchronized capture remains available for assertions and failures.
- Full `make test-fast` equivalent, five repeated output-capture/concurrency regressions, integration-tag compilation, app vet, formatting, and diff checks pass using `.tools/go` (`make` unavailable). A timed two-package comparison verifies that `-p=1` exposes test-start output before completion rather than after it. The host's actual stalled Docker operation remains unidentified; live Docker is unavailable here, and race checks require an unavailable C compiler/CGO.

## ID-only locking API — implemented

- Single and bulk session locks accept only IDs. Removed duplicate lock names, directory-to-ID maps and shared-handle wrappers; sorted unique acquisition, cancellation cleanup and external lock paths are unchanged. Saved formats need no migration.
- Full fast-suite equivalent, five repeated lock regressions, affected-package vet, CLI build and diff checks pass using `.tools/go`. Tests use temporary homes and fake Docker; live Docker and race checks remain unrun.

## Migration save retention and transfer cleanup — implemented

- Conversion uses the record reloaded under its session lock, retaining saves completed while it waited. Transfer completion/abort durably removes the journal before discarding private retry files; interrupted file cleanup no longer strands a committed session.
- Full fast-suite equivalent, five repeated regressions, affected-package vet and diff checks pass using `.tools/go`. Tests use temporary homes and fake Docker. Live Docker and real power-loss acceptance remain unrun.

## ID-backed session model — implemented, live acceptance pending

- One complete 12-character ID identifies each session, directory, lock, lease namespace, default and Docker owner. Public names use the saved workspace hint, that same ID and local name; raw IDs, directory names and Docker names are not public session selectors. Rename/workspace edits leave backing paths untouched.
- Schema 8 stores a validated current data-tree pointer alongside desired settings and applied runtime. Portable Move prepares another tree under the same root and publishes journal authority before its canonical record; committed retries only publish/clean up, never recopy. Copy allocates a new ID. No backing-directory swaps or extra public naming keys were added.
- Listings, completion, receipts and repair suggestions use metadata names. Status exposes the storage mapping and pending applied workspace. Separate `--container-name` and `--incomplete-dir` selectors retain cleanup ownership, scopes, locks and checks.
- Explicit conversion shortens old identities/references, relocates stores/SSH paths, removes linked old-path runtimes, and retains applied comparison baselines and current-namespace owned images where possible. It refuses active commands, unfinished transfers, occupied destinations and unrelated bind users. Default mappings publish before identity/path changes so interrupted conversion cannot lose their original association. No user state or live Docker has been touched.
- Full fast-suite equivalent, five repeated model/transfer/conversion/CLI/PTY regressions, package vet, CLI build/help and diff checks pass using `.tools/go` (`make` is unavailable). No conversion has run against user state. Live Docker and manual host acceptance remain unrun; race checks require CGO/a C compiler, unavailable here.

## Consistent missing-runtime and bind-path guidance — implemented, live acceptance pending

- Missing-container network inspection and connect/disconnect errors now point to Recreate, not Start. Network commands still perform no automatic recovery.
- Relative raw bind errors for both `--volume` and `--mount` point to the config's `mounts` field. Absolute raw binds remain supported; no rename, mount-policy, or storage-layout changes were made.
- Full `make test-fast` equivalent, affected-package vet, and CLI build pass using `.tools/go` (`make` is unavailable). Guidance and no-mutation regressions pass five repeated runs. Live Docker and manual acceptance remain unrun.

## Session-based bulk recreation — implemented, live acceptance pending

- `recreate --all` and the shared menu operation select saved sessions, including missing containers, rather than starting from Docker inventory. The existing locked preflight/application owner still chooses minimal work and retains history, defaults, identity, and running intent.
- Corrupt records, duplicate identities, pending transfers, and invalid/busy session plans block the batch before runtime application. Unmatched containers and incomplete allocations are not saved sessions and remain untouched.
- Updated CLI/menu scope text and the command reference. Full `make test-fast` equivalent, affected-package vet, and CLI build pass using `.tools/go` (`make` is unavailable). Mixed-runtime, preflight, CLI/menu, and post-migration regressions pass five repeated runs. Live Docker and manual acceptance remain unrun. Rename and other audit findings are proposals, not implemented changes.

## Current-folder default focus and installer checksum verification — implemented, live acceptance pending

- Bare `dbx` initially highlights the canonical invoking folder's saved default when it is present in inventory; without an available default it retains first-session focus. This neither launches the harness nor changes saved defaults, and returning to the browser keeps the user's latest selection.
- Added migration/application regression coverage for harness installer edits. Installation bytes continue to contribute to the image definition digest and appear in Status as a harness-definition change; no checksum or migration behavior was changed.
- Full `make test-fast` equivalent and affected-package vet pass using `.tools/go` (`make` is unavailable). Default-focus unit/PTY and migrated-installer regressions pass five repeated runs. Live Docker and manual host-terminal acceptance remain unrun.

## Transfer abort ordering and manifest validation — implemented

- Abort sorts endpoint directories before acquiring the existing lock set. Clone and move regressions cover a destination that sorts before its source, retaining source history and running intent.
- Existing managed manifests must explicitly contain version 1 and a non-null files map. Missing fields fail before file mutation; absent manifests and valid empty ownership remain supported. Saved formats are unchanged.
- Both regressions reproduce the previous failures and pass five repeated runs after the fixes using the local toolchain. Live Docker and manual acceptance remain unrun.

## Explicit operation contracts — implemented, live acceptance pending

- Selection now returns ordered resource snapshots instead of mutating parallel maps through copied options. Interactive deletion retains captured identities and incomplete-directory snapshots; locks, leases, ownership and phase rechecks remain shared.
- Creation, access, resolution and recreation have separate request types. Compiler repair guidance uses readable session targets rather than ownership IDs; records and journal formats are unchanged, with no compatibility aliases or migration.
- Creation reports confirmed saving independently of later errors. Shared resolution returns warnings; execution and CLI/menu presentation explicitly deliver them without changing JSON data. `edit` parses one operation before validating its requirements and dispatching it.
- Full fast-suite equivalent, vet, CLI build/help checks and integration compilation pass using `.tools/go` (`make` is unavailable). Captured-selection, creation-outcome, warning-channel, edit-operation and lifecycle/terminal regressions pass five repeated runs. Confirmation screens retain queued warnings before approval. Live Docker and manual host-terminal acceptance remain unrun; race checks are unavailable without a C compiler/CGO.

## Stable OpenCode and high-UID image builds — implemented, live acceptance pending

- OpenCode installs the latest stable v2 through the official `https://opencode.ai/v2/install` endpoint instead of compiling a pinned development commit. The released v2.0.23 binary passes isolated synthetic-auth import/export checks with the unchanged shared-auth wrapper; Node.js remains installed. Existing sessions adopt the image changes only through explicit recreation.
- Image preparation uses `useradd --no-log-init` to avoid UID-indexed sparse login logs that Docker layers can expand into huge files. Regression coverage checks ordinary/high UIDs, both image build modes, and fingerprint invalidation. Installer regressions check native/wrapper publication and download/installer failure propagation.
- Fixed the separately approved transfer-migration failure by sorting the complete endpoint directory set before `Store.LockAll`. A deterministic interleaved-endpoint regression fails before the fix and passes afterward; transfer identity, commitment, and idle checks remain unchanged.
- The full `make test-fast` equivalent passes using `.tools/go` (`make` is unavailable), including native released-binary auth checks. Transfer-migration regressions pass five repeated runs; affected-package vet, CLI build, formatting, and diff checks pass. The upstream installer download was verified in a temporary home. Live Docker image builds/high-UID layer handling, real OAuth refresh, and manual host acceptance remain unrun.

## Readable targets and attachment recovery — implemented, live acceptance pending

- Public session targets use exact storage directory names or folders with their existing default/name selection. Help, completion, listings, receipts, config usage and transfer recovery use directory names; internal IDs still own locks and Docker associations. Saved formats are unchanged, with no migration or public hash aliases.
- Ordinary access validates attachment state without demanding idleness. Last-attachment automatic shutdown and explicit keep-running intent are retained. Busy errors and detailed status show command action, host PID and start time.
- Explicit `recreate --force` always replaces the verified runtime and permits interruption. The creation owner retires old leases only after runtime removal/confirmed absence. Late cleanup cannot affect the replacement; interrupted automatic sessions finish stopped. CLI and menu share the same service.
- Full fast-suite equivalent, vet and CLI build/help checks pass using `.tools/go` (`make` is unavailable). Regression coverage includes stopped access with live attachments, automatic/manual shutdown, forced replacement and delayed cleanup, pre-removal failures, directory targeting, public ID rejection and transfer recovery. Live Docker, host-terminal acceptance and race checks remain unrun; this container has no C compiler.

## Contextual menus, compact layout, and local hotkeys — implemented, host acceptance pending

- The browser previews the highlighted object's shared menu actions without running handlers. Enter/Right opens its workflow; browser-wide commands remain separate under `b` Browser actions, with existing `n`/`a`/`r` shortcuts retained.
- Session menus use compact harness/state/lifetime context and Use/Inspect/Container/Manage gutter groups separated by blank rows. Labels share one style regardless of navigation depth; only destructive actions retain red warning text. Shortcuts use a compact adjacent column, and Start keeps its lifetime explanation in help rather than its label. No menu-depth colors, font changes, or text markers remain; unused classification metadata and styling helpers were removed. Frequent session keys are `c`/`o`/`s`/`r`/`i`/`l`/`e`; Recreate's local `r` retains the existing confirmation.
- Page keys move a visible page through lists or scroll read-only views; Home/End jump to endpoints. Ctrl+Page keys preserve independent long-detail scrolling. Snapshot, rendering, keyboard, and fake-Docker PTY regressions pass, including five repeated hotkey/current-folder/creation workflows and color/no-color layouts from 48×20 to 160×44. Updated the inventory and affected navigation docs.
- Uniform-action styling passes the exact `make test-fast` Go command, affected-package vet, CLI build, and diff checks using `.tools/go` (`make` is unavailable). Category spacing shares its row plan with paging; regressions cover separator dispatch, filtered cursors, identical non-destructive action styles/no depth hints, nearby aligned shortcuts, and color/no-color layouts through 200×48. Race checks, live Docker, and manual host-terminal acceptance remain unrun.

## Graphical UI scouting inventory — documented

- Added [tui-inventory.md](tui-inventory.md): current graphical screens, schematic ASCII layouts, complete option/control lists, conditional states, entry points, and per-workflow keystroke/return routes. This is source/test-derived scouting, not an approved redesign or a UI change.
- Screen call sites, conditional controls, document anchors, and source/test references checked. The exact `make test-fast` Go command passes using `.tools/go` (`make` is unavailable), including embedded-documentation checks. No live Docker or manual terminal walkthrough was run.

## OpenCode auth-wrapper hangup — implemented, live acceptance pending

- The image-owned auth wrapper now handles SIGHUP alongside SIGINT/SIGTERM and shields credential publication from repeated hangup. Auth timeouts keep subprocesses in the terminal's process group so they receive hangup rather than delaying cleanup until timeout. Process-group regressions cover prompt exit during initial auth export and foreground use, preserving shared credentials and releasing the store lock for reopening.
- The full `make test-fast` equivalent passes using `.tools/go` (`make` is unavailable). Live Docker, real OpenCode backend shutdown, and manual terminal-close acceptance remain unrun. Existing images need explicit image recreation to adopt the wrapper; the reported first-start `sessionID` error remains undiagnosed.

## Terminal hangup cleanup — implemented, live acceptance pending

- SIGHUP cancels the whole command so normal attachment cleanup releases leases and stops the last automatically started session. Explicit manual-start intent and foreground Ctrl-C routing remain unchanged.
- Subprocess signal regressions cover direct and foreground-operation attachments with automatic and manual lifetimes. The exact `make test-fast` Go command passes using `.tools/go` (`make` is unavailable); hangup and foreground Ctrl-C regressions also pass five repeated runs. Live Docker and manual terminal-close acceptance remain unrun.

## Explicit config application and transfer recovery — implemented, live acceptance pending

- Access uses recorded runtime without resolving desired config or synchronizing managed files. Applied before-open scripts live in the container; missing copies require explicit application, while Shell/Exec remain available. Session schema 7 is unchanged.
- Recreate applies runtime-only changes in place, replaces containers only when needed or requested with `--container`, and retains `--image` for forced uncached builds. Plans precede mutation; running intent, ownership and idle checks remain shared across CLI/menu/bulk paths.
- Uncommitted transfers retry with current config or support explicit Abort; committed transfers remain cleanup-only. The consent gate converts preceding transfer journals without touching runtime/history. Corrupt-journal errors identify the blocking file; no automatic discard or generic repair was added.
- Corrected validation tests that previously stopped at missing-session lookup and added access/application/abort/migration coverage. User docs retain actions, syntax and warnings; implementation and upgrade details stay in contributor docs. The full fast-suite equivalent, vet, integration compilation, CLI build/help and documentation links pass. No migration has run against user state. Live Docker and manual terminal acceptance remain unrun; race checks require a C compiler.

## Harness install files and OpenCode auth — implemented, live acceptance pending

- `install.script` captures harness-owned installation files into the image and recorded definition digest. OpenCode's installer and auth wrapper are installed together, outside the runtime documentation bundle.
- OpenCode uses a pinned `v2` source build with native auth export/import. Parallel sessions use brief snapshot/commit locks and compare-and-swap write-back; unchanged clients skip writes, conflicts retain private recovery copies, and interrupted runs retain their original baseline. Only imports into the same backing database are serialized. Copy/move remains enabled; copied database credentials are replaced on the next launch.
- Source compilation, the full fast-suite equivalent, native auth checks, and CLI build pass. Parallel commit/conflict and killed-run recovery regressions pass ten repeated runs. Live Docker installation, real concurrent OAuth refresh, and host-terminal cancellation remain unrun.

## Bounded config-tree warnings — implemented

- Each harness defaults/config source tree reports at most ten skipped-entry example paths plus a count of the rest. Regular-file copying and symlink/special-entry skipping are unchanged; no dependency-directory exclusions were added.
- Regression coverage checks zero warnings, the limit, overflow counts, independent source limits, and unchanged regular-file copying. The `make test-fast` equivalent passes using `.tools/go/bin/go` (`make` is unavailable), and `git diff --check` passes. Live Docker and manual host-terminal acceptance remain unrun.

## Interrupted creation cleanup — implemented, live acceptance pending

- CLI and menu deletion support explicit cleanup of incomplete-creation files; images remain retained.
- Fast-suite equivalent and CLI build pass (`make` unavailable). Race checks unavailable without CGO/a C compiler; live Docker and host-terminal acceptance remain unrun.

## Folder defaults and opt-in creation selection — implemented, live acceptance pending

- Defaults use one `state/folder-defaults.json`; clearing/deleting removes the matching selection. The migration gate preserves existing choices without changing containers or history. No migration has run against user state.
- Create session offers an unchecked Make folder default option, mirrored by `create --default`, and identifies the current choice it would replace. Failed builds leave defaults unchanged; a later selection failure retains the created session with repair guidance. No automatic first-session or survivor selection was added.
- Updated the creation guide, command/storage references and contributor contracts. Fast-suite package runs and affected regressions, vet and integration compilation pass. Coverage includes concurrent default changes, opt-in selection, cancellation/partial creation, terminal presentation and migration preservation/retries. Live Docker and manual terminal acceptance remain unrun; race checks require a C compiler.

## Readable sessions and disposable runtime — implemented, live acceptance pending

Delivered the approved [first-phase plan](applied-config-snapshot-plan.md):

- Only explicit Recreate replaces missing runtime, using current configs while retaining session identity, history, defaults and keep-running intent. Healthy-container config application is unchanged. Missing history stores block startup and transfers; committed retries never recopy source state.
- Resource names include folder hints; status and completion identify workspace/name. Compact applied comparisons retain change reasons, and status gives exact recreate guidance for missing containers.
- Managed configs and defaults exclude nested `.git` metadata. Installation files and Docker build contexts keep their existing rules.
- Schema 6 → 7 migration requires agreement before continuing. Saved data remains; container-local files/tools are lost. Interrupted allocations remain available for explicit cleanup. No migration has run against user state.
- User docs cover recreation, migration consequences and managed-file exclusions; implementation contracts remain in architecture. Deferred work is listed in the plan.

Validation: full `make test-fast` equivalent, regression checks, vet, CLI build/smoke checks, integration compilation and diff checks pass using `.tools/go` (`make` is unavailable). Live Docker and manual terminal acceptance remain unrun; race checks require a C compiler.

## Unix socket bind mounts — implemented, validation pending

- Structured `mounts` and raw `--volume` accept existing Unix sockets alongside regular files and directories. Socket sources are recorded explicitly in creation plans and container fingerprints; recovery requires the same source type but permits a replacement socket at the same canonical path. Missing sources, type changes, managed-target overlaps, FIFOs, and devices remain rejected by structured mounts.
- Added parser/rendering and fake-Docker lifecycle regressions, including wrong-type and missing-source recovery with changed desired config. Existing opt-in live-Docker harness tests now connect to a temporary host HTTP socket through a structured mount. Updated the reference mount constraints and contributor ownership notes.
- Validation pending. Live Docker and manual host acceptance remain unrun.

## Current-folder TUI focus and Continue-first — implemented, manual acceptance pending

- On first opening the session browser, `dbx` focuses the first displayed session in the canonical invoking folder. No matching session leaves the existing selection behavior unchanged; this does not set a folder default. Session actions put Continue above Open, so two Enters resume the selected session.
- Continue remains selected immediately after creation too; the harness handles continuation with empty history. No history detection or special initial action was added. Numbered session names remain a design question; creation still requires an explicit name.
- Fake-Docker PTY coverage checks two-Enter continuation in the current folder despite an earlier-sorting parent workspace, exact launch targeting, manual selection retention, unchanged folder defaults, and Continue selected after creation. Unit coverage checks folder ordering and empty folders. The full `make test-fast` equivalent passes using `.tools/go/bin/go` (`make` is unavailable), both affected PTY workflows pass five consecutive runs, and formatting/diff checks pass. Live Docker and manual host-terminal acceptance remain unrun.

## Compact session-browser folders — implemented, manual acceptance pending

- Left-side folder rows show the shortest unique path suffix, adding parent components only to distinguish folders. Empty explicitly opened folders participate; filtering leaves labels unchanged.
- Full paths remain in the detail pane, search, and stable keys. Session rows, folder ordering, and operation targets are unchanged.
- Regression coverage includes duplicate/deep suffixes, root folders, Unicode, empty folders, full-path filtering, narrow layouts, nested navigation, and selection dispatch. The exact `make test-fast` Go command passes using the local toolchain (`make` is unavailable), as does `git diff --check`. Live Docker and manual terminal acceptance remain unrun.

## Legacy importer removal — complete

- Removed the standalone command, migration package/tests/fixtures, build target, local executable, and migration plan. Neo no longer imports old Devbox data; old installations and legacy conversations remain untouched.
- Removed importer-only config previews, source-tree capture, and activity overrides from shared packages. Normal config resolution, image builds, and copy/move destination creation remain supported.
- `make test-fast`, `make build`, and `git diff --check` pass. Live Docker acceptance was not run.

## Session config suggestion groups — implemented, live acceptance pending

- Session creation and config-chain editing suggest named configs first, workspace configs second, and current-directory configs third. Canonical paths deduplicate directory aliases and overlapping search results; the first group retains the reference's fixed/relative semantics.
- Discovered selections resolve against their group's directory. Typed paths and `--config` remain invoking-directory-relative. No automatic selections, new discovery registry, or standalone config-browser changes.
- Regression coverage checks ordering, same-named configs in different roots, explicit path entry, current-selection markers, canonical deduplication, cancellation, and unavailable discovery roots. `make test-fast`, `make build`, and `git diff --check` pass. Live terminal acceptance remains unrun.

## Dedicated Docker build contexts — implemented, live acceptance pending

- Image customization uses only `<config>/docker/Dockerfile`, with `<config>/docker/` as its isolated build context. Settings, harness files, and lifecycle scripts no longer enter context capture or invalidate image fingerprints as unrelated files.
- Artifact discovery, source capture, optional-file generation, CLI/menu labels, and published/installed docs use `docker/Dockerfile`. No root-Dockerfile fallback, alias, or automatic migration was added.
- Regression coverage checks context boundaries, image fingerprints, ignore rules, source-tree paths, symlink rejection, seeding, and ordered independent build stages. `make test-fast`, `make build`, isolated CLI smoke checks, and `git diff --check` pass. Live Docker acceptance remains unrun.

## CLI/TUI alignment and editing UX — implemented, host/live acceptance pending

Implemented the [alignment plan](cli-tui-alignment-plan.md): ordered config replacement and inspection, improved text editing, and consistent failure reporting. Selection keys wrap at list boundaries.

Validation: `make test-fast`, app/CLI/UI/importer race tests, both builds, and `git diff --check` pass. Live Docker and manual host-terminal acceptance remain unrun.

## Documentation reset — complete

- Rewrote the full repository agent guide as a short development contract and reading map. Reduced the installed agent guide to container boundaries, persistence, tools, managed files, network/SSH entry points, and on-demand docs links. Pi/OpenCode skills now point to that guide without repeating it; Claude keeps its one-line import.
- Reassessed every published page. Rewrote README, the docs index, all seven guides, and all five reference pages. Guides follow a progressive task sequence; reference keeps command/field lookup without duplicating walkthroughs. Contributor detail remains in architecture, with terminal ownership moved out of the overview into its own page.
- Corrected the obsolete `create --port` example, aligned navigation labels, and checked local file/heading links. Pinned Zensical site build succeeds in strict mode. `make test-fast` passes, including embedded documentation targets. Local file and heading links pass across all 21 published/contributor-entry pages.

## Session operations and deletion UX — implemented, host/live acceptance pending

- Checkpoint `dc90780` preserves the first object-based frontend. This follow-up removes category menus in favor of direct session operations, returns successful one-shot forms to their parent, and refreshes shared navigation after both successful and failed foreground work. Failed forms keep their inputs.
- Session rows and previews use relative Last active times; the default marker remains without a duplicate session detail. Narrow panes place activity beneath the name.
- Deletion names the target and displays scope/Force inline. Preview and execution use the same scope. The existing service now combines explicit scope and optional per-phase confirmation without releasing its operation-lock set; direct CLI flags and all deletion safeguards remain intact.
- Validation passes: `make test-fast`, race tests for app/cliui/cli/migrator, both builds, and `git diff --check`. Tests cover scoped confirmation/retention/preflight/locks, direct actions, nested snapshot refresh, relative activity layout, and PTY recreation success/partial failure. Rendered session-browser, direct-menu, and deletion-scope captures were inspected. Live Docker/harness/SSH and manual host-terminal acceptance remain unrun.

## Real Bubble Tea frontend — implemented, host/live acceptance pending

- Host review rejected the first generic action-list presentation. The revised browser separates folder/session/config objects from application actions, previews structured details, and opens object-specific menus with Enter. Navigation snapshots retain the left collection; stable keys preserve selection across refreshes. Top tabs own the Tab hint, shortcuts appear only beside their options, and the UI uses Devbox Neo branding without slogans or background rectangles.
- Session menus offer Make/Clear folder default directly, with no second picker. Folder menus retain creation and clearing unavailable defaults. The direct folder editor and scripting flags remain available.
- First creation starts from an empty-state Create action, prefills an editable folder, and shares nested config setup. Build failures retain the draft; success opens the stopped session menu without a default or launch. Direct commands/flags/JSON remain supported; non-terminal bare entry points show help without opening state.
- The shared runner retains synchronous domain workflows while one Bubble Tea UI goroutine owns terminal interaction. Foreground handoff releases the reader/renderer; results are acknowledged before returning. Operation-scoped SIGINT differs from whole-command termination. No recursive Cobra execution or duplicate lifecycle implementation.
- Forms cover session lifecycle, config/default editing, logs, networks, exec and launch argv, SSH sharing, copy/move with pinned retries, and exact/filtered deletion. Config deletion and status/error/completion presentation are shared with direct commands.
- Validation passes: `make test-fast`, race tests for cliui/cli/migrator, both builds, and `git diff --check`. PTY tests cover the empty browser → nested config creation → stopped session menu → Make/Clear default flow, foreground handoff, raw-termios restoration, and signal routing. Rendered terminal captures were inspected for browser, session/config menus, and creation layouts.
- Repeated race checks exposed reader shutdown races. The dependency now includes Ultraviolet's upstream StreamEvents join fix, and command cancellation requests graceful UI shutdown rather than Bubble Tea's force-exit path. A deterministic reader-join regression test and twelve repeated race runs of affected terminal workflows pass.
- Live Docker/harness/SSH acceptance and manual host-terminal acceptance of the redesign remain unrun. PTY fixtures and rendered captures do not establish those results.

## Config creation overview and stable default picker — implemented, manual acceptance pending

- Standalone and nested config creation share an editable destination/harness/files overview with an explicit Create config action. Bare `config create` opens it; supplied destinations prefill it. Automation still requires a destination and never prompts.
- Default selection reuses the folder overview's header, session layout, status styling, and default marker. Set/Clear remain folder-level actions; successful changes update the header/marker and exit receipt without shifting rows with a notice.
- Final `make test-fast` passes, including draft preservation, no pre-create writes, bare/named/path-based entry points, automation requirements, shared nested setup, and plain/styled default-picker row alignment and cancellation. Manual host-terminal acceptance remains unrun.

## Readable session listings — implemented, manual acceptance pending

- Compact global and folder lists show local session names; wide lists add `FULL NAME`. Exact identifiers remain in single-target status, JSON, and diagnostics, with identity and sorting unchanged.
- Final `make test-fast` passes, covering compact/wide global and folder views, duplicate local names, JSON/status identity, ordering, and escaped display values. Manual host-terminal acceptance remains unrun.

## Claude Code built-in — implemented, live acceptance pending

- Promoted the existing Claude definition and defaults into `internal/harness/builtin/claude/` unchanged. Registry discovery, config setup, completion, runtime storage, and recorded recovery use the existing generic mechanisms; harness selection still starts unset and user overrides retain precedence.
- The supplied launch bypasses Claude permission prompts and continuation uses `--continue`. Its environment store is `.claude`; `.credentials.json` and `.claude.json` use separate shared auth mounts. Bundled settings own `tui`/`pluginConfigs`, and `CLAUDE.md` imports runtime guidance.
- Final `make test-fast` passes, including definition/defaults, completion, interactive setup, artifact generation, and fake-backed lifecycle/storage/recovery coverage. Native installer execution, live authentication, Claude's fullscreen/plugin behavior, and live conversation continuation/copy remain unverified; fake-backed tests do not establish those upstream behaviors.

## Shared synchronous CLI screens — implemented, manual acceptance pending

- `internal/cliui` owns the command-scoped reader, terminal lifecycle, screen dispatch, selection/toggle markers, text validation, and confirmations. Main CLI and migrator menus use handler-bound actions; workflows retain ordinary local state and service-owned mutations.
- Session creation always offers Create session and explains missing inputs. Create config reuses standalone setup and adds the result; empty pickers offer the same workflow. Cancellation preserves the parent draft, created configs persist independently, reorder needs two configs, and combined configuration is a separate Back-only view.
- Final `make test-fast` passes, including shared-runner, workflow, pseudo-terminal, and migrator tests. Live Docker and manual host-terminal acceptance remain unrun; automated tests do not establish those results.

## Workspace-only session-name hash — clean development-state cutover

- The 12-hex portion of a full session/container name now hashes only the canonical workspace path. Case-sensitive local names remain distinct in the suffix; sessions in one workspace display the same hash. Identity validation, lookup, creation, transfer targets, and Docker ownership checks use the shared naming function.
- Existing rewrite sessions with names made by the previous rule are not renamed or adopted. Users must remove old development state themselves before using the new names; no reset or migration code was added. Focused naming/app/migration tests and `make test-fast` pass; live Docker acceptance remains unrun.

## CLI status and config-selection UX — live Docker acceptance pending

- Bare `status` now performs the existing bulk check; the redundant `--all` flag is removed. Config edits that save changes point to one bare `status` command. Single-target status gives a short container-restart note for pending managed files and a recreation hint for image/container changes.
- Both list views show the saved automatic/keep-running lifetime apart from live container state. Create/edit menus consistently call the selected directories `configs` in headings, actions, save receipts, and repair hints. The picker displays named references in a fixed-path table and keeps typed-path selection immediate, without a confirmation screen; selected config lists and transfer results display only the ordered label and resolved path. Help and user/embedded docs explain `start` as a keep-running choice.
- Fake-backed CLI tests cover saved/unchanged editor receipts, bulk status and JSON, managed-file/recreation guidance, lifecycle lifetime display, and reference selection. `make test-fast`, integration-tag compilation, and `git diff --check` pass. Live Docker behavior is still untested.

## OpenCode 2 built-in — live Docker acceptance pending

- The built-in OpenCode harness now installs from the v2 endpoint. Its launch config uses a v2 provider policy to keep the `opencode` provider disabled; sharing remains disabled. The v2.0.6 CLI was checked for the `opencode` executable, `-c` continuation flag, and environment config loading. The v2.0.6 path diagnostic reports the existing config, data, and cache targets and puts its database under the data mount. The initial definition incorrectly retained the v1 `auth.json` mount; it did not establish working v2 authentication. The credential-API integration above replaces that mount without reading legacy auth.
- Existing sessions require explicit recreation for the changed image input; no automatic OpenCode state or config migration was added. `make test-fast` and integration-tag compilation pass. `make test-integration` fails because this environment has no Docker CLI/daemon; live installation, authentication, and conversation continuation remain untested.

## Folder-local sessions and explicit configs — implemented, live acceptance pending

- First checkpoint adds explicit config-reference capture/expansion and folder-default persistence. Relative arguments resolve against the invoking directory and remain workspace-relative; fixed references retain their absolute target. Named references use the selected Devbox home. Runtime resolution rejects duplicate canonical directories, including symlink aliases, while saved-reference validation does not require accessible sources.
- Folder defaults use a path-keyed state record and stable external workspace lock. Selection pins full name plus durable ID; matching-default cleanup works from a saved identity even after the source record or workspace disappears. Absent reads/clears do not seed a default record, and malformed state fails without replacement.
- The config-directory service now creates a new `config.json` without replacement, accepts preexisting directories without overwriting their artifacts, rejects repeat creation before setup, and adds optional files to existing configs. Harness-file generation is separate from the persistent harness setting and accepts a different or unset selection. Artifact planning/publication is shared by creation and editing rather than duplicated. Tests cover concurrent creators, validation before mutation, repeated artifact preservation, independent harness trees, inherited skills, and retained source expressions.
- The cutover now connects these owners to creation, lifecycle lookup, defaults, source-chain editing, transfer, and the CLI. Session schema 5 records case-sensitive local names and relative/fixed desired references. Applied input snapshots separately retain the committed absolute source directories used to authorize environment recovery. Profile/project discovery, global settings, inheritance cutoffs, and their commands/flags have been removed without runtime compatibility readers.
- `config create`, `config edit`, `create`, and `edit` have separate entry points; `edit` also manages folder defaults. Config setup supports explicit flags/JSON; menus retain canonical line input and immediate setting/source edits. Creation leaves containers stopped and never selects a default. Read-only completion uses the selected home and folder-scoped local names without seeding state.
- Transfer journal schema 2 pins named endpoints. `copy --as` and `copy --move --as` support same-folder and cross-folder transfers. Whole-session deletion and committed move cleanup clear only a matching default under the external workspace lock; container deletion does not. Tests cover stale name reuse, concurrent default selection/deletion, incomplete source repair, source-edit conflicts, and preserved committed recovery inputs.
- The standalone importer now publishes old profiles under `configs/`, converts global settings into an ordinary `imported-global` config, and records explicit source references and initial named identities. Its own journal is schema 2; old staged runs require fresh preparation, not a compatibility reader. Existing source-format conversion remains confined to migration files. Imported sessions do not select defaults.
- Final review also retained the durable source ID across transfer folder/default lookup and setup, so a replacement using the same name cannot become an already-selected transfer's source.
- Guides, references, architecture, CLI/importer wording, completion, embedded agent guidance, and contributor instructions now use the named-session model. Earlier design documents are explicitly marked as superseded where they describe the old selection model.
- Validation passed: `make check` (format, full unit suite, full race suite, CLI build), `make build-migrate`, `go vet ./...`, integration-tag compilation, and `git diff --check`. Pseudo-terminal tests cover canonical input and styling. Docker is unavailable here, so the Docker-based documentation-site build, live Docker lifecycle/importer tests, and manual host acceptance remain unrun. Compilation and fake-backed tests are not live acceptance.

## Behavior-preserving cleanup — implemented, live Docker acceptance pending

- Split `app/engine.go` into same-package opening, creation, mount-planning, recovery, and attachment owners. Moved function bodies remain unchanged except the planned record-construction and diagnostic-delivery extractions; lifecycle sequencing, locks, cleanup, and Docker calls remain intact.
- Extracted side-effect-free creation-record assembly with explicit clock inputs. Added pre-extraction parity coverage for ordinary creation, recreation, prepared destinations, and saved JSON, retaining failed-commit and recovery tests.
- Typed diagnostics now use synchronous `Engine.OnDiagnostic` delivery and CLI-owned rendering. Resolution warnings and child streams remain unchanged. Tests retain immediate-delivery/cancellation coverage and verify exact text, stream routing, ordering, nil callbacks, and root CLI wiring. Migration callers remain intentionally silent; Docker integration tests explicitly log structured diagnostics.
- Validation passed: `make test`, `make test-race`, `go vet ./...`, `make build build-migrate`, integration-tag compilation with `go test -tags integration -run '^$' ./...`, and `git diff --check`. The Docker CLI is unavailable here; live Docker lifecycle, recovery, and transfer acceptance remain unrun. Compilation is not live acceptance.

## Config sources and image/hook chains — implemented, live Docker acceptance pending

- Profiles/projects remain the public interface over shared source composition. Configs have no `name` field. Generic `inherit: false` replaces `inherit_profile` and cuts preceding sources before reading their settings/artifacts, including explicitly selected profiles.
- Project configuration is fixed at `<workspace>/.devbox/`. The optional external-directory feature and saved-binding lookup/recreation machinery were removed from scope. Transfers use the destination workspace's project source; profile/project composition and image/hook chains remain.
- Session schema 4 records ordered source references, image stages, and setup/before-open inputs. Development state requires a clean reset; no runtime migration, old-format reader, or alias was added.
- `base_image` feeds a prepared development-user/runtime image. Profile/project Dockerfiles then chain with separate contexts, image-ancestry checks, and restored user/home/workdir/shell boundaries. Custom PATH survives harness finalization. All intermediate tags have ownership-checked cleanup; forced rebuild disables cache across stages.
- `setup.sh` and `before-open.sh` run in source order, stop on failure, and keep workspace effects explicit. Config menus, seeding, inspection, completion, runtime guidance, and human docs use the new contracts. The separate import utility was adjusted to emit/use the current APIs; it does not migrate existing rewrite state or rewrite arbitrary old Dockerfiles.
- Initial validation passed: `make check` (format, full unit suite, race suite, CLI build), `go vet ./...`, integration-tagged app test compilation, `make build-migrate`, and `git diff --check`. Fake-backed tests cover generic composition, cutoffs, project-source access/editing/recovery, profile-only separation, script order/failure, image contexts/boundaries, ancestry rejection, and destination project sources. External-directory removal validation passed: `make test`, focused race tests for source selection, recreation, transfers, resource editing, and CLI rejection, plus `git diff --check`. No compatibility reader or migration was added.
- Docker is unavailable in this container. Real Debian/Ubuntu builds, cache reuse, UID conflict behavior, user-tool installation, and live transfer/recovery remain unrun acceptance gates. Fake builds do not establish those results.

## Environment model — implemented, live reboot acceptance pending

- Profile plus project is a distinct identity (`.profile-NAME.project`). Explicit profiles retain project overrides; `--ignore-project` excludes them. Standalone projects discard preceding profiles through `inherit: false`. All folder-targeted session commands select one exact combination or fail, without scanning other sessions. Exact names and recreation pin recorded participation. Slot selectors, filtering, completion, ownership validation, and transfer retries support compound identities.
- Removed container-setting flags from create/recreate and removed workspace read-only mode. Config fields are `mounts`, `ports`, `env`, `shell`, and `ignore_project`, without runtime aliases. Sparse configuration and existing menus remain authoritative. Configured `harness_args` requires a local harness; mismatching harness layers contribute no arguments. One-off open arguments are not saved.
- Removed `on_exit` from config, CLI, records, and leases. Manual start records keep-running intent until stop and uses Docker's `unless-stopped` policy; automatic sessions use `no` and stop after their last attachment. Attachments do not change intent. Recreation/recovery and relocation preserve manual intent; clones start automatic. Raw Docker restart options are rejected. Status exposes the lifetime choice.
- Session schema is now 4 and lease schema is 2; existing development sessions require a clean reset with the previous build. No compatibility readers, aliases, automatic adoption, or live state deletion were added. The separately approved importer emits current fields/identities and reports removed settings while retaining its explicit review process.
- Regression coverage includes exact missing-target failures, unrelated corrupt records, pinned recreation after defaults change, harness filtering, source-field validation, concurrent manual start and final-attachment cleanup, policy update/stop failures, and a fake-daemon reboot model. Validation: `make check` (format, full unit and race suites, CLI build), `make build-migrate`, `go vet ./...`, integration-tagged test compilation, and `git diff --check` pass.
- Live Docker daemon/host reboot, real container recreation/recovery, provider continuation, and live importer acceptance remain unrun. The fake reboot test verifies policy mapping, not real daemon startup, host mount availability, or Docker's restart-manager timing. Docs container build is also unrun here.

Earlier milestones below describe their delivery checkpoints; the current environment model above supersedes their old selection, schema, and shutdown-policy descriptions.

## Foreground SSH sharing — implemented, live-Docker acceptance pending

- Added `ssh <target> <destination>` with a container-side master by default and invocation-only `--host-master`. The user authenticates in a foreground host terminal; generated in-container SSH config reuses the connection without fallback login. Host mode prints the agreed host/network-access warning before authentication. Normal SSH configuration, including ProxyJump, agent and X11 forwarding, is honored; no keys/config are copied and there is no identity/detach flag.
- Shared startup and attached-command lease ownership cover both modes. A per-invocation flock supervisor terminates the actual master after controller loss, including during authentication; a lifetime lock makes cleanup wait before releasing the environment lease. Host masters also end on forced container stop/removal or unavailable Docker. Runtime sockets/config live in a private `/devbox/ssh` mount, are excluded from transfers, and are excluded from runtime asset permission changes. Existing environments need explicit recreation to acquire the mount.
- Added unit/process tests for validation, duplicate/concurrent connections, unavailable-socket failure, actual master teardown, long home paths, startup/lease/on-exit behavior, host authentication failure, forced stop, and CLI warning/terminal behavior. Added an isolated real-Docker test for both modes through ProxyJump with generated fixture credentials and strict known-host verification. The Docker CLI is unavailable in the assistant container: the new Docker test has compiled, not run. The user subsequently demonstrated successful container-mode password authentication. MFA, graphical forwarding, and the corrected terminal/disconnect UX still need manual acceptance.
- The user's host run exposed staircase SSH status output, Ctrl-C reported as Docker exit 130, and escaped multiline Cobra suggestions. SSH now uses raw-terminal-aware status output, restores terminal settings, and treats expected foreground interruption as a normal disconnect without hiding cleanup failures. Unknown group commands use structured suggestion steps. Added pseudo-terminal, cancellation/cleanup, and command-validation regressions; host rerun of these fixes remains pending.
- Validation: rewrite `make check` (format, unit tests, race tests, build), parent `make test`, `go vet ./...`, and integration-tag compilation pass. The new live-Docker and manual SSH checks above remain unpassed here.
- The user reported `make test` and `make test-integration` passing on the host for the preceding environment/startup/cleanup commit `21e86ac`. That is not a live-Docker acceptance claim for the new SSH implementation; earlier checkpoint notes below are historical.

## Phase 0 — complete

- Independent Go module; Makefile targets for format, unit/race tests, build, and opt-in Docker integration.
- Linux-only implementation and toolchain installer.
- Development binary `bin/devbox-neo`, default home `~/.devbox-neo`, and separate Docker resource names/ownership labels.
- `--home` > `DEVBOX_HOME` > development default; the conventional `~/.devbox` and its descendants are rejected.
- Cobra smoke tests, process-boundary Docker recorder, and a stateful Docker fake.

## Phase 1 — initial automated Docker gate reported passed

Implemented and covered by unit/fake-backed tests:

- Parsed embedded Pi definition, generic stores/auth, and ordinary/`json-keys` managed configuration.
- Pure layer/artifact selection, explicit-profile isolation, and standalone project inheritance exclusion.
- Immutable resolved inputs, keyed env/definition fingerprints, and actual image ID in the applied container fingerprint.
- One strict session record, atomic writes, stable installation identity, external operation/record locks, Linux PID/start/boot leases, and last-attached-command cleanup.
- Installation-owned image builds, session-specific final tags, and exact container ownership/instance checks.
- Explicit `create` prepares a new environment and leaves it stopped without launching its harness. `open`/`start` require an existing session and never create a new one. Container-setting flags are limited to `create`/`recreate`; `open` retains launch settings, continuation, and harness arguments. Both retain recorded missing-container recovery. Unit/fake-backed tests cover missing-session rejection, creation/reopen, concurrency, refusal of existing/invalid state, recovery, and final-stop failure. `make test` and focused app/CLI/resource race tests pass. The real-Docker lifecycle now uses standalone create followed by plain open; it compiles with integration tags, but this updated path has not been executed here.
- Non-blocking creation drift, stopped-only config synchronization, running-container deferral, and explicit recreation with durable state preserved.
- No-cache forced rebuilds; explicit recreation builds a missing image, whereas recorded recovery refuses it.
- Per-container setup and every-open entrypoint scripts. Setup inputs belong to creation fingerprints because synchronization cannot claim a changed setup script already ran.
- Config-independent running-container start/shell/exec and recorded recovery for the currently supported inputs. The startup-consolidation follow-up now resolves and synchronizes valid runtime config for stopped-container access. Definition-sourced env values are not stored in session JSON. Terminal display variables are forwarded at creation/recovery and refreshed for attached commands without entering session records or fingerprints; unit/fake-backed coverage passes, while the added live-Docker forwarding check and manual Bash prompt rerun remain pending.
- Failure propagation, failed-commit cleanup, cancellation cleanup, concurrent-lease safety, and preserved foreground exit/signal status.
- A custom fixture already exercises the same generic engine; this does not complete the full Phase 2 schema/acceptance gate.

The user reported the original Pi real-Docker lifecycle test passing on their Linux host. That test exercised non-interactive version launch and state preservation, not provider login or conversation continuation. Those manual checks remain unverified. The user explicitly approved continuing implementation rather than blocking on them.

## Phase 2 — candidate implemented, expanded Docker acceptance pending

- Added the OpenCode definition, separate config/data stores, shared cache, managed auth, and continuation/transfer declarations.
- Built-in and user defaults share one recursive regular-file reader. Harness config trees now warn and skip symlinks and other non-regular entries instead of blocking open; source copying and seeding also report omissions. Root symlinks and read errors remain fatal. Unit/fake-backed coverage checks skips and warning propagation; real-Docker extension behavior remains unverified.
- Registry enumeration reports invalid overrides separately and retains valid choices; selected loading remains isolated from unrelated invalid definitions.
- Pi, OpenCode, and a third custom fixture pass the same fake-backed lifecycle, storage mapping, auth/cache preservation, recreation, and recovery tests.
- The real-Docker suite now covers all three definitions, creates profiles through the resource service, and checks in-container auth writes and preservation. These expanded cases have compiled but have not been executed here; schema freeze remains pending acceptance.

## Configuration-owner workflow — implemented

- `profile create|init|list|set|delete` and `project create|init` are available without hand-written JSON.
- Create publishes sparse config with no implicit harness or default profile. Init accepts explicit automation flags and terminal choices, keeps existing selections, and never overwrites artifacts.
- Optional seeds: harness config, `setup.sh`, `entrypoint.sh`, and `Dockerfile`. Existing artifacts are never overwritten.
- `project create --from-profile` copies supported source artifacts once, preserves expressions, and writes `inherit_profile: false`. It refuses existing destinations, including empty directories.
- Configuration mutations use external owner locks; Linux no-replace publication prevents replacement races. Source edits do not flatten global/host values.
- Project inheritance preview uses the normal resolver. Create/init return structured next steps scoped to the selected home.

## Layered images and container/session commands — implemented

- User-approved simplification: removed `Dockerfile.full`. Custom Debian-compatible bases always receive the Devbox runtime and harness layer.
- One immutable image plan captures the selected Dockerfile, context files/permissions, ignore rules, host-ID build arguments, and runtime layer. Forced rebuilds disable cache for both stages; temporary intermediate tags are ownership-checked before cleanup.
- Artifact-only projects participate through the shared resolver. Source copies preserve the active build context without mistaking excluded directories for harness configuration.
- List/status/logs/delete, bulk recreation, and network inspect/env/connect/disconnect are wired into the CLI. Inventory batches Docker inspection; status reports broken desired config separately from live state. The later top-level environment consolidation makes list/status session-based and retains optional exact activity/creation times and last action. Stopped/missing rows are dimmed after alignment while running rows and separate diagnostics stay undimmed; terminal capability/opt-out checks preserve plain output.
- Exact `open` targets keep their recorded slots, and explicit-profile access avoids unrelated corrupt session records.
- Container deletion preserves durable state and image tags; complete selection locks and preflight precede bulk mutations. Fully labelled recordless owned containers can be deleted without adoption.
- Saved-environment list/status and deletion are wired. Single-target status combines the saved contract and live leases with container/configuration checks; the separate show command is removed. Config errors retain saved details, and exact pending-transfer endpoints remain inspectable without records. Bulk status stays compact. The startup/cleanup consolidation removes reset and folds prune's filters into delete. Dry runs do not reap leases or change files.
- Saved-state deletion requires container absence, verifies image-tag association, and keeps external locks stable. Filtered delete requires explicit scope outside interactive mode and rechecks age under lock.
- These additions pass unit/fake-backed checks; real-Docker acceptance for the new image/network/session cases remains outstanding.

## Configuration and environment — implemented

- User-approved sensitivity rule: env/auth values are sensitive; ordinary configuration names, paths, networks, argv, and Docker arguments are public fields, including their substitutions.
- `${env:NAME}` expands decoded strings from a captured host snapshot, not keys/raw JSON. Unset references fail; empty values are present; replacement text is not expanded recursively.
- Global passthrough and layer/CLI env are supported. Config env recovery uses verified source entries; CLI-only values remain unavailable for exact missing-container recovery. Session records never contain env values.
- Extra bind/volume mounts, published ports, protected raw Docker options, IDE metadata, and root/recreate creation flags are implemented. Host networking rejects published ports and managed targets/labels/env remain protected.
- Scoped global/profile/project config `--show` and JSON output use the shared resolver, expose origins/exclusions/references, and redact env. Numbered settings menus support scalar/list edits and reset-to-inherited without new dependencies. Each valid operation saves immediately; Back only navigates, with no draft or confirmation stage. Source edits use owner locks and same-field conflict checks, retain expressions and unrelated concurrent edits, and never save redacted display values. Resolution errors remain visible while local editing stays available. Config submenus, profile/project init, and profile selection share bold headings, aligned choices, wrapped text, and dim secondary instructions without changing input rules. Automated coverage includes Linux pseudo-terminal config/init commands and styled/plain list/menu checks; manual terminal usability acceptance remains pending.

## Runtime documentation and network files — implemented

- Optional browser docs use direct Zensical Docker Make targets. The actual Docker build/serve smoke check remains unrun here; Docker is unavailable.

- Embedded human docs, linked development notes, and `/devbox/AGENTS.md` are copied into verified running containers with root ownership and read-only access for the container user.
- `/devbox/network/env` and `/devbox/network/inspect.json` use fresh Docker facts, not persisted session authority. Preparation/access and managed network changes refresh them.
- Pi/OpenCode defaults include the generic `devbox` skill pointing to the runtime docs. Init leaves it inherited rather than copying it into profile/project config; explicit user overrides still take precedence. Init remains non-overwriting.
- Unit tests cover bundle links, network contents/refresh, staging cleanup, failed-copy launch prevention, and updated seed counts. The real-Docker suite now checks runtime file readability/permissions, but has only been compiled here.

## Phase 5 — transfers implemented, broader acceptance pending

- `copy` and `copy --move` share one explicit state machine, sorted endpoint locks, and a single external journal reserving both names. Copy allocates a new ID and requires a stopped/absent source; move preserves ID and restores running intent. The old command names are removed without aliases; internal journal/JSON modes and harness capability fields remain `clone`/`relocate`.
- Copies declared environment stores and managed-config ownership manifests. Auth overlays, shared caches, leases, workspace files, and container-layer data are excluded. Opaque links are preserved without traversal; unsupported special files fail clearly.
- Destination creation resolves normal destination configuration. Same-folder `--from`/`--to` slots map exactly to profiles or `.project`; cross-folder copy without `--move` may override the destination profile. Dry run does not create session state or journals.
- Preparation failures attempt bounded destination cleanup and source restart. Pending retries preserve the allocated identity and recopy the authoritative source with unchanged destination inputs. Committed retries use recorded destination recovery and finish source cleanup without recopying or consulting desired config.
- Pending state appears in inventory/status and blocks ordinary mutations, including forced deletion. External journals remain discoverable after source-directory deletion; completion removes the journal without permanent lineage.
- Fake-backed tests cover running/stopped rules, IDs/state, same-folder slots, dry run, ownership/lease rejection, portability policy, auth/cache exclusions, cancellation, incomplete preparation, retained prepared destinations, committed cleanup interruption, and recovery after source deletion/container loss.
- Real-Docker transfer acceptance and process-kill/power-loss testing remain unrun; fake-backed failures are not evidence of those gates passing.

## Mount-parent permissions — regression fix awaiting Docker rerun

- The user's expanded Linux Docker run failed in OpenCode 1.18.29: `EACCES` creating `/home/devuser/.local/state` after a successful image build. The generated image had not prepared `.local/share`, the parent of its data mount.
- Generic mount-parent planning now separates image-owned ancestors from ancestors inside other managed mounts. The runtime layer creates/checks image parents as `devuser`; recorded create/start prepares nested parents in host store/auth/cache sources. No recursive chown, new mounts, or persistence mapping changes were added.
- Unit tests cover parent ownership classification, literal path arguments, both image build modes, nested auth/cache parents, restoration of missing nested parents before startup, and rejection of missing roots/symlinks. The Docker gate probes sibling-directory creation for all three harnesses before and after recreation/start; the custom fixture now uses nested state/auth targets.
- The corrected Docker gate has not been rerun here. The reported failure is not marked resolved by a real-Docker pass.

## Layered-build base reference — regression fix awaiting Docker rerun

- The user's custom-base build succeeded, but BuildKit interpreted the runtime's `FROM sha256:...` as a Docker Hub reference and failed to pull it.
- The runtime build now references the unique temporary base tag; cleanup still verifies the recorded image ID and installation ownership. Regression tests check the generated reference and cleanup after success or runtime-build failure.
- A real-Docker rerun of this fix remains pending; fake-backed tests do not validate BuildKit resolution.

## Tools, session listing, and completion — implemented

- The mandatory runtime layer restores vim, zip, unzip, jq, net-tools, iputils-ping, and interactive Bash aliases `ll='ls -alF'` / `vi='vim'`. Both image modes share these inputs; ordinary recreation rebuilds when they change. No lifecycle changes or tmux installation were added.
- Session listing now has name, harness, profile, last activity, container cross-reference, and folder columns. It shares existing formatting/styling and name/activity sorting, retains missing-container/corrupt/pending entries, and applies the same sorting to JSON. Prune flags and deletion behavior are unchanged.
- Cobra completion suggests session/live-container targets, profiles, harnesses, transfer slots, and fixed option values. It bypasses initialization and locking readers, honors home selection, and uses bounded read-only Docker inventory. Tests verify no host writes, source-failure handling, invalid overrides, argument positions, and installation isolation.
- Guide/reference/architecture docs and embedded guidance are aligned. A general doctor command is [not planned](doctor-plan.md); status and actionable command failures cover the selected workflows.
- Rewrite `make check` and parent `make test` pass; `go vet ./...` passes and integration-tagged tests compile. The added real-Docker tool/alias check is unrun because this workspace has no Docker CLI. Actual shell completion in an interactive host shell also remains a manual acceptance check; automated tests exercise Cobra's completion protocol. Generated scripts now register both `devbox-neo` and an existing `dbx` shortcut without defining aliases. Bash subprocess tests cover alias/function preservation and flag forwarding; all four shell generators and `--no-descriptions` are covered. Live Zsh/Fish/PowerShell checks remain unrun.

## Bulk status and early drift warning — implemented

- `status --all [--profile NAME] [--json]` shares inventory ownership/instance checks and single-target desired comparison. The later environment consolidation includes missing-container sessions and reports unmatched containers separately. Ordinary listing remains free of desired resolution.
- Container/image drift recommends ordinary recreation; runtime changes do not imply rebuilding. `environment.Inputs` now supplies both fingerprints and detailed reasons shared by open and single/bulk status, including safe setting values, changed files/permissions, and env variable names without values. Upstream-version discovery and general doctor checks remain out of scope.
- Session schema 2 requires a complete applied-input snapshot and validates it against committed fingerprints. Creation/recreation commits all inputs; runtime application advances its snapshot and hash together, including recovery. Transfers commit destination inputs. Older development records require a clean reset; no compatibility, migration, or guessed baselines were added.
- Open reports creation drift before resolution warnings, recovery, synchronization, startup, and entrypoint/harness output, then continues immediately without an artificial delay.
- Fake-backed tests cover drift classifications, broken records/config, pending transfers, profile selection, Docker inventory failure, JSON/table output, warning ordering, immediate continuation, cancellation, detailed reason coverage/redaction, strict record validation, baseline commit/failure/defer behavior, and transfer destination baselines. Rewrite `make test` and `make check`, plus parent `make test`, pass. Live-Docker acceptance has not been run because this workspace has no Docker CLI.

## Shared command errors and Pi fullscreen — implemented

- Resource and lifecycle failures share `commanderror.Error`/`Step`; the process boundary prints errors once. Existing JSON commands emit structured failures on stdout, while streaming commands keep human stderr and unchanged child output. Codes/targets/next steps come from owners, not message matching; causes and foreground exit statuses are retained. Unknown errors remain `command_failed` rather than guessed categories.
- Human errors now use short `Error:` messages and separate target context, without internal code/operation banners. Existing step reasons label copyable commands, with `Then`/`Or` distinguishing sequences and alternatives; generic creation guidance shows only `create`. Missing-environment and project-owner hints preserve entered folder paths while filesystem identity remains canonical. These hints omit profile flags and use normal configuration selection; profile-default setup is labeled optional. Resource success guidance shares the labeled renderer. JSON fields, error codes, private causes, and exit statuses remain intact. Exact-output, action-label escaping, and existing JSON/privacy tests pass, along with `make test`, affected-package race tests, vet, build, and integration-test compilation. A temporary-home CLI smoke check confirms the missing-environment output and nonzero exit; live Docker remains unrun.
- Added actionable handling for configuration/harness selection, missing/ambiguous targets, invalid records, missing containers, active leases, ownership/instance failures, managed-file conflicts, recovery, pending transfers, and Docker failures. Retry argv uses journal endpoints and retains explicit home selection. No automatic repair or force-next-step behavior was added.
- Pi defaults to `--tui-mode fullscreen` through its built-in launch definition; profile/project harness arguments or one-off `--tui-mode regular` override it. Existing recorded environments require recreation to adopt the definition. Fullscreen is experimental upstream; live Pi acceptance remains unrun here.
- Unit tests cover JSON/human routing, private causes, next-step scoping, cleanup diagnostics, exit codes, absence/corruption boundaries, transfer retry commands, and Pi launch/override ordering. Rewrite `make test`/`make check`, vet, integration-test compilation, and parent `make test` pass. Live Docker and fullscreen UI checks remain unrun here.
- The executable remains `devbox-neo`. The obsolete rename task and deferred doctor scope were removed.

## Top-level environments and explicit deletion — implemented

- Moved saved-environment commands to the root and removed the `session` group. The later consolidation removes reset and folds prune into delete. List and status now describe saved environments, including missing containers. There are no command aliases or container-only list/status views.
- List and bulk status warn separately about installation-owned containers with no session record. Corrupt records remain session diagnostics. JSON has `sessions` and `unmatched_containers` arrays; single status remains one object. List keeps activity sorting and optional wide details; status reuses existing drift checks without a doctor or upstream-version discovery.
- Delete uses one complete operation-lock set across container removal and optional saved-data deletion. Interactive prompts default to no. The later cleanup consolidation replaces the initial include/yes flags with explicit `--container`/`--session` scopes; `--force` only permits interrupting attached container commands. Saved-state deletion still requires idle sessions. Explicit saved-state scope is preflighted before container removal and container absence is checked afterward. Dry runs never prompt or delete.
- Completion, actionable next steps, help, runtime guidance, and guide/reference/architecture docs use the top-level commands. No saved-record or config schema migration is involved.
- Rewrite `make check` (unit tests, race tests, build), parent `make test`, vet, and integration-test compilation pass. Fake-backed regression tests cover missing-container drift/config errors, unmatched versus corrupt records, profile selection, explicit/default deletion scope, full-set preflight, cancellation, prompt locking, image-tag reassociation, and container reappearance. CLI tests exercise the two-stage and combined confirmations through Linux pseudo-terminals, top-level completion, JSON diagnostics, and removal of the old command group. No live-Docker execution of the changed deletion flow was performed here.

## Authoritative startup configuration and consolidated cleanup — implemented

- Ordinary managed files now follow source bytes/modes even after local edits; obsolete managed files are removed. Unmanaged files/history remain untouched. Pi's declared-key JSON merge is unchanged; malformed live JSON remains a blocking conflict.
- Shared `startAccess` preparation synchronizes before stopped-container open/start/shell/exec, including compatible current runtime config during ordinary recorded recovery. Running attachments do not sync. Invalid participating config blocks startup; creation inputs and incompatible harness layouts still require recreation. Transaction rollback and committed-transfer recovery retain their recorded contracts.
- Removed reset and its `reset_preserve` harness field. Custom definitions must remove that field; existing environments require recreation to adopt changed built-ins. No automatic migration or schema fallback was added.
- Delete has mutually exclusive, non-prompting `--container` and `--session` scopes. Unscoped interactive calls retain two choices; scripts/JSON/dry runs require scope. Removed `--yes`, `--include-session`, and prune. Delete owns intersecting all/stopped/orphaned/age filters, rechecked under lock before its own activity update. Force remains separate from saved-state idle safety.
- Rewrite `make check` (unit tests, race tests, build), parent `make test`, vet, and integration-test compilation pass. Tests cover authoritative ordinary-file content/mode/removal, Pi-key preservation, each access command's stopped/running boundary, invalid startup config/shared JSON, runtime baseline commits, intersecting deletion filters, stale activity/orphan rechecks, explicit scope, and removed commands/flags. Live-Docker execution of this follow-up was not performed here.

## Validation

- `make check`: unit tests, race tests, and build pass.
- Terminal forwarding and list/menu styling update: `make test`, `make test-race`, and `make build` pass; integration-tagged tests compile. Live terminal/Docker acceptance remains pending.
- `go vet ./...`: passes.
- `make install-go`: downloaded and checksum-verified the pinned Linux amd64 toolchain successfully; arm64 has a verified official checksum but was not executed here.
- Integration-tagged tests compile.
- Original Pi `make test-integration`: **passed on the user's Linux host, per user report**.
- Expanded Pi/OpenCode/custom `make test-integration`: **not run here** because this workspace has no Docker CLI/socket. The target fails explicitly rather than reporting a skipped gate as a pass.
- The parent repository's `make test` remains a separate check; it does not validate the rewrite.

Run the gate on a Linux host as a non-root user with Docker access:

```sh
cd rewrite
make test-integration
```

It uses temporary homes and rewrite-only ownership labels, not the existing installation or the persistent `~/.devbox-neo` home.

## Remaining work

Continue the runtime/configuration work; do not claim interactive harness acceptance or schema freeze from fake-backed tests.

- Phase 2: expanded real-Docker built-in/custom mapping and auth acceptance, provider login/continuation checks, and schema freeze.
- Phase 3: remaining source-snapshot/provenance hardening and real-Docker acceptance for expanded creation inputs.
- Phase 4: remaining target/creation-option integration, runtime-copy performance hardening, and expanded real-Docker lifecycle/crash testing.
- Phase 5: real-Docker transfer/kill-point acceptance and additional acceptance coverage for filtered deletion.
- Phase 6: remaining guided artifact workflow audit, menu usability acceptance, and documentation coverage; shared error/next-step handling is implemented and a doctor command is not planned.
- Phase 7: release hardening, performance/secret audits, and remaining acceptance tests.
- Legacy migration: removed; use old Devbox for legacy conversations.

Container creation env uses a private temporary env file, keeping configured sensitive values out of process arguments and avoiding container-env overrides of the host Docker client's environment. Attached commands forward only the captured terminal display allowlist through Docker exec env arguments. Multiline/NUL env values are rejected before Docker work.

Unsupported inputs are rejected instead of being silently ignored. Initial-creation failures can leave uncommitted host state when it cannot be safely classified; retries refuse to adopt it. This is not a production-ready cutover build.
