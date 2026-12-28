<div align="center">

<img src="docs/logo.svg" width="112" alt="slackctl logo">

# slackctl

### Slack for your AI agent, with the login you already have.

A single-binary Slack CLI for AI agents and humans.<br>
Read threads, catch up on unreads, search, send messages and watch for replies. Every result is JSON.

[![Release](https://img.shields.io/github/v/release/Cluas/slackctl?label=release&color=4A154B)](https://github.com/Cluas/slackctl/releases/latest) [![CI](https://img.shields.io/github/actions/workflow/status/Cluas/slackctl/ci.yml?branch=main&label=CI)](https://github.com/Cluas/slackctl/actions/workflows/ci.yml) [![Stars](https://img.shields.io/github/stars/Cluas/slackctl?style=flat&color=4A154B)](https://github.com/Cluas/slackctl/stargazers) [![License](https://img.shields.io/badge/license-MIT-4A154B)](LICENSE)<br>
![macOS](https://img.shields.io/badge/macOS-000000?logo=apple&logoColor=white) ![Windows](https://img.shields.io/badge/Windows-0078D4) ![Linux](https://img.shields.io/badge/Linux-FCC624?logo=linux&logoColor=black)

**[Website](https://blog.cluas.eu.org/slackctl/)** &nbsp;·&nbsp; **[Download](https://github.com/Cluas/slackctl/releases/latest)** &nbsp;·&nbsp; **[Commands](skills/slackctl/references/commands.md)** &nbsp;·&nbsp; **[Output shapes](skills/slackctl/references/output.md)** &nbsp;·&nbsp; **English** · [简体中文](README.zh-CN.md)

</div>

<br>

```console
$ slackctl message threads --unread --fetch | jq -c '.[] | [.channel_name, .messages[].text]'
["release","Shipping 2.4 today?","Yes, after the migration"]
["incidents","API latency is up","Rolled back, back to normal"]
```

## Is slackctl for you?

- **No app to install, no bot token to request.** slackctl imports the session from Slack Desktop, Chrome, Brave or Firefox, so it sees what you see.
- **Made for agents.** Results are JSON, and the repo ships an agent skill for Claude Code, Codex, Gemini CLI and others.
- **Covers what a bot can't see.** Your unreads, the threads you follow and your Later list.
- **One static binary.** No Node.js, no runtime dependencies. macOS, Linux and Windows, on amd64 and arm64.

If you are building an app that other people install, use Slack's official SDKs and a bot token instead. With an imported session, slackctl acts as **you**: messages it sends come from your account. Some commands also rely on endpoints Slack does not document, which can change without notice.

## Quick start

**1 · Install.**

```bash
# macOS / Linux
brew tap cluas/tap
brew install slackctl
```

```powershell
# Windows
scoop bucket add cluas https://github.com/cluas/scoop-bucket
scoop install slackctl
```

<details>
<summary>Other ways: prebuilt binaries, Go, from source</summary>

<br>

- **Prebuilt binaries**: download the archive for your OS and architecture from the [releases page](https://github.com/Cluas/slackctl/releases), extract it, and put `slackctl` (`slackctl.exe` on Windows) on your `PATH`.
- **Go**: `go install github.com/cluas/slackctl/cmd/slackctl@latest`
- **From source**:

  ```bash
  git clone https://github.com/cluas/slackctl.git
  cd slackctl
  make build            # binary for the current platform
  make cross            # every platform, into dist/
  ```

</details>

**2 · Import your login.** Pick the app where you are signed in to Slack:

```bash
slackctl auth import-desktop      # or import-chrome, import-brave, import-firefox
slackctl auth test
```

**3 · Try it.**

```bash
slackctl message unread --fetch
slackctl message list general --limit 20
```

## Use it from an AI agent

```bash
npx skills add cluas/slackctl -g
```

Restart your agent session, then ask for things like:

> - Summarize this Slack thread: `<url>`
> - What did I miss in Slack today?
> - Tell me when someone replies in this thread

<details>
<summary>Install the skill without npx</summary>

<br>

```bash
git clone https://github.com/cluas/slackctl.git
bash slackctl/scripts/install-skill.sh
```

This copies the skill to `~/.claude/skills/` and `~/.agents/skills/`.

</details>

## What it does

| | |
| :-- | :-- |
| **`message`** | Get, list, send (including Block Kit), edit and delete messages; add and remove reactions |
| **`message unread`** | Channels with unread messages, with their content if you add `--fetch` |
| **`message threads`** | Threads you follow, newest activity first |
| **`message saved`** | Your saved-for-later list |
| **`search`** | Search messages and files |
| **`listen`** | Stream new messages, mentions and DMs in real time, as JSON Lines |
| **`file`** | Upload (from stdin too), download, list, inspect and delete files |
| **`channel`** | List, create, invite, mark as read |
| **`user`** | List users, or look one up by ID or handle |
| **`canvas`** | Fetch a canvas as Markdown |
| **`emoji`** | List the workspace's custom emoji |
| **`auth`** | Import or add credentials, test them, switch workspaces |

### Read

```bash
slackctl message get "https://myteam.slack.com/archives/C0123ABCD/p1700000000000100"
slackctl message list general --thread-ts 1700000000.000100
slackctl search messages "deploy failed" --limit 50
```

Bots often put the real content in attachments or blocks. Add `--attachments` to include it.

### Write

```bash
slackctl message send general "deploy finished"
slackctl message send U0123ABCD "hello via DM"
slackctl message send general "on it" --thread-ts 1700000000.000100
slackctl message react add general 1700000000.000100 eyes
cat build.log | slackctl file upload - general --filename build.log
```

### Watch

```bash
slackctl listen --mentions-or-dms
```

`listen` keeps a websocket open, reconnects by itself, and never writes to Slack. It does not work with Enterprise Grid org-level sessions. Filters, event fields and how to run it long-term are in [docs/listen.md](docs/listen.md).

### Several workspaces

```bash
slackctl message list general --workspace myteam
slackctl auth set-default https://myteam.slack.com
```

`--workspace` takes the full URL or any unique part of it.

## Authentication

Imports work on macOS, Linux and Windows. Cookies are decrypted with the macOS Keychain, the Linux Secret Service or Windows DPAPI; Firefox needs no decryption.

You can also add credentials by hand, including a standard `xoxb-` or `xoxp-` token:

```bash
slackctl auth add --workspace-url https://myteam.slack.com --xoxc xoxc-... --xoxd xoxd-...
slackctl auth add --workspace-url https://myteam.slack.com --token xoxb-...
```

`message unread`, `message threads` and `message saved` need a browser login (`xoxc` + `xoxd`), not a standard token.

Environment variables take precedence over stored credentials:

| Variable | Description |
| :-- | :-- |
| `SLACK_TOKEN` | Slack token (`xoxb-`, `xoxp-` or `xoxc-`) |
| `SLACK_COOKIE_D` | The `d` cookie, required with an `xoxc-` token |
| `SLACK_WORKSPACE_URL` | Workspace URL, required with an `xoxc-` token |

## Privacy

slackctl talks only to Slack: there is no server in between and no telemetry. Credentials are stored **unencrypted** in `~/.config/agent-slack/credentials.json`, readable only by your user on macOS and Linux. They give full access to your Slack account, so treat that file like a password. `auth whoami` redacts them.

When an agent runs slackctl, the messages it reads go to that agent's model provider.

## Documentation

| | |
| :-- | :-- |
| **[Commands](skills/slackctl/references/commands.md)** | Every command and flag |
| **[Output shapes](skills/slackctl/references/output.md)** | The JSON each command prints |
| **[Targets](skills/slackctl/references/targets.md)** | Message URLs, channel names and IDs |
| **[listen](docs/listen.md)** | Real-time events in detail |
| **[Contributing](CONTRIBUTING.md)** | Build, test and send a pull request |

## Contributing

[Issues](https://github.com/Cluas/slackctl/issues) and pull requests are welcome.

If slackctl is useful to you, **a ⭐ helps others find it.**

## Acknowledgements

slackctl is a Go rewrite of [agent-slack](https://github.com/stablyai/agent-slack) by [stablyai](https://github.com/stablyai), and shares its credentials file. Thanks to the original authors for a design that made the port straightforward.

## License

[MIT](LICENSE)
