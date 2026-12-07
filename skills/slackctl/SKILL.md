---
name: slackctl
description: Read, search, and act on Slack via the slackctl CLI — messages, threads, unreads, saved/Later, channels, users, files, canvases, real-time listen, and sending/editing/reacting. Use for any Slack URL or request to read, search, reply on, or watch Slack.
---

# Slack via `slackctl`

`slackctl` is on `$PATH` and prints JSON (`listen`: JSON Lines). If it's missing
or auth fails, see [references/setup.md](references/setup.md).

## Command rules (keep commands auto-allowed)

1. No `#` anywhere: use `general`, not `#general`.
2. No empty quotes (`''` or `""`).
3. Filter only with `| jq '...'` (single-quoted, no `"` inside). No python, no redirects (`>`, `>>`).
4. No `&&`, `||` or `;` chains: one slackctl command per Bash call.

## Ask before writing

Read commands run freely. Before anything that changes Slack or disk — `message send/edit/delete`,
`react add/remove`, `channel new/invite/mark`, `file upload/delete/download`, `user dm-open`,
`auth import/add/remove` — show the user the exact target and text and wait for a yes.
Never mark things as read unless asked.

## Targets

Prefer a message URL (`https://x.slack.com/archives/C123/p1700000000000000`). Otherwise:
channel name (`general`), channel id (`C…/G…/D…`), or user id (`U…`, opens a DM).
Details: [references/targets.md](references/targets.md).

## Read

```bash
slackctl message get "<url>"                          # one message
slackctl message list "<url>" --thread-ts <ts>        # full thread
slackctl message list general --limit 20              # history; add --attachments if text is empty
slackctl message unread --fetch --max-per-channel 5   # what did I miss
slackctl message saved --fetch                        # Later list (--filter saved|completed|archived)
slackctl search messages "deploy failed" --limit 10   # also: search files
slackctl canvas get "<canvas-url-or-id>"              # canvas as markdown
slackctl channel list --limit 50
slackctl user get @alice                              # also: user list
slackctl file list --channel general --limit 10       # also: file info <F…>
```

## Write (after confirmation)

```bash
slackctl message send general "text" [--thread-ts <ts>] [--blocks '<json>']   # --blocks still needs plain <text>
slackctl message edit general <ts> "new text"
slackctl message delete general <ts>
slackctl message react add general <ts> eyes
slackctl file upload ./report.pdf general [--thread-ts <ts>] [--message "..."]
slackctl file download <F…> --output ./file.png      # or --url-only
slackctl channel mark general <ts>
```

## More

- Multiple workspaces: add `--workspace <name-or-url>`; Enterprise Grid unreads need the enterprise workspace.
- Real-time watching (`slackctl listen`, background task): [references/listen.md](references/listen.md)
- All commands and flags: [references/commands.md](references/commands.md)
- JSON shapes: [references/output.md](references/output.md)
