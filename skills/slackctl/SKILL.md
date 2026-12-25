---
name: slackctl
description: |
  Read, search, and act on Slack via the slackctl CLI: messages, threads, unreads, saved/Later, channels, users, files, canvases, custom emoji, real-time listen, and sending/editing/reacting. Use for any Slack URL or request to read, search, reply on, or watch Slack.
  Triggers: "slack message", "slack thread", "slack URL", "read slack", "reply on slack", "search slack", "channel history", "unread messages", "what did I miss", "threads I follow", "saved for later", "mark as read", "slack file", "watch slack", "wait for a reply", "notify me when"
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

Read commands run freely. For commands that change Slack:

- If the user already gave the target and the content ("send X to general"), just do it.
- Otherwise show the exact target and text, and wait for a yes.
- Always ask before `message delete` and `file delete`.
- Never mark things as read unless asked.

## Targets

Prefer a message URL (`https://x.slack.com/archives/C123/p1700000000000000`). Otherwise:
channel name (`general`), channel id (`C…/G…/D…`), or user id (`U…`, opens a DM when sending).
Details: [references/targets.md](references/targets.md).

## Read

One message, a full thread, channel history:

```bash
slackctl message get "<url>"
slackctl message list "<url>" --thread-ts <ts>
slackctl message list general --limit 20
```

Bot cards often keep only a one-line `text`. Add `--attachments` to get the body
(`attachments`, `blocks_text`).

Unread channels, threads you follow, the Later list:

```bash
slackctl message unread --fetch --max-per-channel 5
slackctl message threads --unread --fetch
slackctl message saved --filter saved --fetch
```

Search, canvases, channels, users, files, custom emoji:

```bash
slackctl search messages "deploy failed" --limit 10
slackctl search files "report" --limit 5
slackctl canvas get "<canvas-url-or-id>"
slackctl channel list --limit 50
slackctl user get @alice
slackctl user list --limit 100
slackctl file list --channel general --limit 10
slackctl file info <file-id>
slackctl file download <file-id> --output ./file.png
slackctl emoji list
```

## Write

```bash
slackctl message send general "text"
slackctl message send general "threaded reply" --thread-ts <ts>
slackctl message send U01AAAA "hello via DM"
slackctl message send general "full plain-text version" --blocks '<json-array>'
slackctl message edit general <ts> "new text"
slackctl message delete general <ts>
slackctl message react add general <ts> eyes
slackctl message react remove general <ts> eyes
slackctl file upload ./report.pdf general --message "Weekly report"
slackctl file delete <file-id>
slackctl channel new incident-war-room --private
slackctl channel invite incident-war-room "U01AAAA,U02BBBB"
slackctl channel mark general <ts>
```

With `--blocks`, `<text>` is still required and is what notifications show, so
put the full plain-text version there, not a placeholder.

## More

- Multiple workspaces: add `--workspace <url-or-unique-substring>`. For Enterprise Grid
  unreads, pass the enterprise workspace.
- Real-time watching (`slackctl listen`, background task): [references/listen.md](references/listen.md)
- All commands and flags: [references/commands.md](references/commands.md)
- JSON shapes: [references/output.md](references/output.md)
