# `slackctl` command map (reference)

Run `slackctl --help` (or `slackctl <command> --help`) for the full option list.

## Auth

- `slackctl auth whoami` — show configured workspaces + token sources (secrets redacted)
- `slackctl auth test [--workspace <url-or-unique-substring>]` — verify credentials (`auth.test`)
- `slackctl auth import-desktop` — import browser-style creds from Slack Desktop (macOS/Linux/Windows)
- `slackctl auth import-chrome` — import creds from Chrome (macOS/Linux/Windows)
- `slackctl auth import-brave` — import creds from Brave (macOS/Linux/Windows)
- `slackctl auth import-firefox` — import creds from Firefox profile storage (macOS/Linux/Windows)
- `slackctl auth parse-curl` — read a copied Slack cURL command from stdin and save creds
- `slackctl auth add --workspace-url <url> [--token <xoxb/xoxp> | --xoxc <xoxc> --xoxd <xoxd>]`
- `slackctl auth set-default <workspace-url>`
- `slackctl auth remove <workspace-url>`

## Messages / threads

- `slackctl message get <url-or-channel> [timestamp]`
  - Fetch a single message by URL or channel + ts.

- `slackctl message list <url-or-channel> [timestamp]`
  - Lists recent channel messages (channel history), or fetches thread replies.
  - Options:
    - `--thread-ts <seconds>.<micros>` (switches to thread mode; fetches replies)
    - `--limit <n>` (default `20`)
    - `--attachments` (global; include attachment title and text)

- `slackctl message unread`
  - Lists channels with unread messages using `client.counts` API.
  - Options:
    - `--limit <n>` (default `50`)
    - `--fetch` (also retrieve unread message content)
    - `--max-per-channel <n>` (default `10`, with `--fetch`)

- `slackctl message saved`
  - Lists saved-for-later messages (Slack's "Later" list). On Enterprise Grid the
    enterprise workspace is used automatically when needed.
  - Options:
    - `--limit <n>` (default `50`)
    - `--filter <saved|completed|archived>` (`saved` = in progress; default all)
    - `--fetch` (also retrieve message content)

- `slackctl message threads`
  - Lists threads you replied in, were mentioned in, or follow, newest activity first
    (the Slack client's Threads view). Uses the undocumented
    `subscriptions.thread.getTimestamps` endpoint, so it needs browser auth.
  - Options:
    - `--limit <n>` (default `50`)
    - `--unread` (only threads with unread replies)
    - `--fetch` (also retrieve the root message and the newest replies; for a thread with
      unread replies, only the unread ones)
    - `--max-per-thread <n>` (default `10`, root included, with `--fetch`)

- `slackctl message send <channel-or-url> <text>`
  - Posts a message. If target is a user ID (`U...`), opens a DM automatically.
  - Options:
    - `--thread-ts <seconds>.<micros>` (reply in thread)
    - `--blocks <json|@file|->` (Block Kit blocks as a JSON array, validated before any API call; `<text>` is what notifications and `message list` show, so write the full plain-text version there, not a placeholder)

- `slackctl message edit <url-or-channel> <timestamp> <text>`
  - Edit a message's text.

- `slackctl message delete <url-or-channel> [timestamp]`
  - Delete a message.

- `slackctl message react add <url-or-channel> <timestamp> <emoji>`
- `slackctl message react remove <url-or-channel> <timestamp> <emoji>`

## Channels

- `slackctl channel list [--limit <n>] [--types <types>]`
  - Default types: `public_channel,private_channel`
- `slackctl channel new <name> [--private]`
- `slackctl channel invite <channel> <user1,user2,...>`
- `slackctl channel mark <channel> <timestamp>` — mark as read

## Files

- `slackctl file upload <file-or-dash> <channel>`
  - Upload a file to a channel or thread. Use `-` to read from stdin.
  - If target is a user ID (`U...`), opens a DM automatically.
  - Options:
    - `--thread-ts <seconds>.<micros>` (reply in thread)
    - `--title <text>` (file title)
    - `--message <text>` (initial comment posted with the file)
    - `--filename <name>` (override filename; required when reading from stdin)

- `slackctl file download <file-id>`
  - Download a file to local disk, or show its URL.
  - Options:
    - `--output <path>` (destination file path; default: current dir with original filename)
    - `--url-only` (output file info JSON with URL instead of downloading)

- `slackctl file list`
  - List files accessible to the authenticated user.
  - Options:
    - `--channel <id-or-name>` (filter by channel)
    - `--user <user-id>` (filter by user)
    - `--types <types>` (comma-separated: images, pdfs, snippets, gdocs, zips, etc.)
    - `--limit <n>` (default `20`)

- `slackctl file info <file-id>` — get detailed file metadata
- `slackctl file delete <file-id>` — delete a file

## Search

- `slackctl search messages <query> [--limit <n>]`
- `slackctl search files <query> [--limit <n>]`

`--limit` above 100 is fetched as several pages of 100 (Slack's per-page maximum).

Query tips (Slack search behavior, not slackctl):
- A bare keyword also matches channel names, so a keyword that is part of a channel's name
  returns most messages of that channel. Quote the phrase (`'"keyword"'`) or exclude the
  channel with `-in:channel`.
- Unquoted CJK or multi-word queries are split into words. Quote exact phrases.
- `after:` / `before:` / `on:` take a date only (`after:2026-01-31`) and are exclusive.
  A time such as `after:2026-01-31T10:00` returns no results. Filter on `ts` for finer ranges.

## Canvas

- `slackctl canvas get <canvas-url-or-id> [--max-chars <n>]`
  - Fetches a Slack canvas and converts HTML to Markdown.
  - Default `--max-chars 20000`, use `-1` for unlimited.

## Users

- `slackctl user list [--limit <n>] [--include-bots]`
- `slackctl user get <U...|@handle|handle>`

## Emoji

- `slackctl emoji list` — workspace custom emoji as a JSON array of `{name, url, alias_of?}`, sorted by name. Aliases are resolved to the target's image URL; an alias of a standard (Unicode) emoji has an empty `url` and `alias_of` set. Read-only.

## Listen

- `slackctl listen` — stream real-time events as JSON Lines over the RTM websocket; runs until interrupted (exit 0), auth fails (`_auth_error`, non-zero exit), Slack refuses the connection for good (`_connect_error`, non-zero exit; Enterprise Grid org-level sessions are not supported), or writing stdout fails (non-zero exit). Read-only.
  - Options:
    - `--types <t1,t2>` (default `message`; empty string = every event type; non-message types print the raw Slack payload)
    - `--mentions-or-dms` (only DMs, group DMs, or exact `<@your-id>` mentions; applies to `message` events)
    - `--include-bots` (default `true`; `false` drops messages with a `bot_id` or subtype `bot_message`)
    - `--all-subtypes` (also emit `message_changed`, `message_deleted`, joins, ...; default keeps plain, `bot_message`, `thread_broadcast`, `file_share`, `me_message`)
  - No channel/thread flag: filter by `channel` / `thread_ts` with `jq --arg`.

## Global flags

- `--workspace <url-or-unique-substring>` — select workspace (needed when multiple workspaces configured and using channel names)
- `--attachments` — include message attachment `title` and `text` (off by default; applies to `message get`, `message list`, `message unread --fetch`, and `search messages`)
