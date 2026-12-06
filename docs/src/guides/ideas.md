# Ways to use Devbox

These are short ideas, not walkthroughs. Run `dbx` to open the session browser, or `dbx config` to edit configs. Each idea links to the guide with the details, and the [command reference](../reference/commands.md) covers the same actions for scripts.

## Configs

### 1. Layer small configs

Keep one `base` config with your harness and everyday tools. Make focused configs for things only some projects need, then add them after `base` in the session's **Selected configs**.

Later configs replace single values such as **Harness** and **Network**. Lists such as **Mounts** and **Environment variables** combine, and each config's Dockerfile builds on the previous image. **Show combined configuration** shows the result. See [Choose configs](configuration.md).

### 2. Give the agent host Docker

Make a `docker` config that shares your host's Docker with the agent, and add it after your own config in any session that needs it. The agent can then build images and run containers for you.

### 3. Let an agent manage your configs

Create a session for the folder `~/.devbox-neo/configs`. Ask its agent to write Dockerfiles, skills, and settings for your other sessions. It can read the config format in `/devbox/docs`. Review the changes, then Recreate the affected sessions.

Edits to `base` reach every session using it on its next Recreate.

### 4. Keep a config in your project

Ask the agent to make a config in a folder of your project, such as `devconfig/`. Devbox lists it under **Workspace configs** when you choose **Selected configs** → **Add existing config**. The config lives and is versioned with the project, and it follows the session when you copy or move it.

### 5. Try another harness on the same project

Create a config with only **Harness** set, for example to Claude Code. Create a second session for the project with `base` first and this config last. Your first session keeps its harness and history.

## External from the container

### 6. Let the agent work on your host for a moment

Choose **SSH** in the session menu, enter `localhost`, and turn on **Use host SSH master**. The agent can then run the occasional host command. Ctrl-C in that terminal takes the access away again.

### 7. Have the agent set up a server

Choose **SSH** and enter a fresh server such as `root@new-server`. You log in, then give the agent the printed command. It can install packages, write configs, and check services over your connection without receiving your keys or password.

### 8. Join your Compose stack

In the session menu, choose **Networks** → **Connect network** and pick the network Compose created, such as `myapp_default`. The agent can then reach your database and services by name. The connection survives stop/start and Recreate. See [Networking](networking.md).

### 9. Give the agent read-only reference code

Add a sibling repository or docs folder under **Mounts** with `:ro`, so the agent can read it but not change it:

```text
../shared-lib:/refs/shared-lib:ro
```

Relative sources start from the project folder.

### 10. Pass a token for one tool

Add `GH_TOKEN=${env:GH_TOKEN}` under **Environment variables** to pass a host variable through without saving its value. The agent can read it, so use a narrowly scoped token. See [host substitution](../reference/configuration.md#host-substitution).

### 11. Let the agent work with hardware

For embedded work, pass a USB serial port or debug probe such as a J-Link into the session, for example `/dev/ttyACM0`. The agent can then flash boards, read serial output, and debug firmware while the toolchain stays off your host. To set it up, just ask the AI to set up a devbox config and load it.

## Sessions

### 12. Use the container as your toolchain

Simply create a session in a codebase, ask the agent to follow the readme and install everything in the container. Then using `shell` or `exec` you can use the container to run your builds (or just ask the AI to do it for you at that point).

### 13. Keep a dev server running

Choose **Start** to keep the container up after you close the harness, even across Docker restarts. Pair it with a [port forward](networking.md#open-a-development-server-in-your-browser).

### 14. Keep package caches across Recreate

Container replacement removes downloaded packages. A named volume under **Mounts** keeps them:

```text
my-cache:/home/devuser/.cache/my-cache
```
