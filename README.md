# Devbox Neo

Run Pi, OpenCode, or Claude Code in a persistent Docker environment for your project. Keep development tools off your host, share settings across projects, and rebuild containers without losing saved harness history.

Your agent can install whatever development tools it needs inside the container, including system packages. It can set up its own environment as it works, without making you install those dependencies on your host.

Devbox handles the Docker setup and organizes your project environments as named sessions. Open a session to work with your agent or use a shell, then return to the same environment the next time you work. You can manage sessions through the TUI or directly from the command line.

Devbox is a convenience tool, **not a security sandbox**. It offers the convenience of a (mostly) isolated agent, without the headaches of a full microVM environment behind a wall of proxies.

Devbox does **NOT** provide:
- Policies
- Proxying
- Firewalls
- Anything in terms of security, really

But that's kind of the point.

## Why not just…

**Run agents on your host?** Every tool a native harness installs lands on your machine. You either approve each install or let it run unchecked. With Devbox, the agent installs freely inside a container and your host stays clean.

**Use x/y/z harness's built-in sandbox?** Sandbox modes such as Claude Code's `/sandbox` limit where the agent can write, not where it runs. Again, it gets limited by not being able to download any tool it needs for the job (at least not without polluting your host).

**Use a dev container?** Dev containers are built around an editor and a config file per repository. Devbox is standalone and works from the terminal, shares configs across projects, keeps several named sessions per project, and keeps harness history when you rebuild.

**Use a cloud agent?** Cloud agents run on someone else's machine, away from your local services, networks, and files. Devbox runs next to them, and makes it easy to share.

**Use a microVM sandbox?** Those isolate much more and are the better choice when you don't trust the agent. They also make it harder to give the agent the local access it needs, for example for embedded development. Devbox tries to find a balance by being 'good enough' at isolating, while still being convenient to use.

## Get started

You need a Linux host (or WSL) with Docker access from a non-root account. Run these commands from a checkout of this repository. `make install-go` installs the local Go toolchain needed to build:

```bash
make install-go
make build
```

Add these lines to `~/.bashrc`, replacing `/path/to/devbox` with your checkout's absolute path:

```bash
export PATH="/path/to/devbox/bin:$PATH"
source <(dbx completion bash)
```

Open a new terminal, then:

```bash
cd /path/to/your/project
dbx
```

Devbox opens a menu for your project. Choose **Create session** to set up its environment. The [getting-started guide](docs/src/guides/getting-started.md) walks you through choosing a coding tool and launching it. The first build can take a while. After setup, run `dbx` whenever you want to return to your saved session.

## Learn more

Once you're working, [everyday use](docs/src/guides/everyday-use.md) covers returning to conversations and using a shell. To shape the environment around your project, see [customization](docs/src/guides/customization.md). [SSH sharing](docs/src/guides/ssh.md) explains how to let the agent use a connection you authenticate.

[All docs](docs/src/index.md) · [Command reference](docs/src/reference/commands.md) · [Config reference](docs/src/reference/configuration.md)
