# Output shapes (reference)

## Output format

All commands print JSON to stdout.

- `auth whoami` redacts secrets in its output.
- Empty/null values may be omitted via `omitempty`.
- With no results, `message list` (including `--thread-ts`), `channel list` and
  `user list` return `[]`. For `file list`, the `files` field is `[]`; likewise
  `items` for `message saved` and `workspaces` for `auth whoami`.

## Message shapes

- `message get` returns a single message object:

```json
{
  "channel_id": "C123",
  "ts": "1700000000.000000",
  "user": "U123",
  "text": "hello",
  "reply_count": 3,
  "reactions": [{"name": "eyes", "count": 2}],
  "files": [{"id": "F123", "name": "report.pdf"}]
}
```

Bot messages have no `user`. They name their author in `user_name` instead.
Some messages put their body in attachments while `text` holds only a short
line. Attachment bodies are opt-in via `--attachments`:

```json
{
  "channel_id": "C123",
  "ts": "1700000000.000000",
  "user_name": "deploy-bot",
  "text": "deploy finished",
  "attachments": [
    {"title": "Status", "text": "all checks passed"},
    {"title": "Next", "text": "promote to staging"}
  ]
}
```

The `attachments` field is only present when `--attachments` is used. It
projects only the `title` and `text` of each attachment; attachments with
neither (such as link unfurls, which render through `blocks`) are omitted.

Bots and apps often send a one-line `text` for notifications and put the real
body in Block Kit `blocks`. With `--attachments`, that body is added as
`blocks_text` (header, section text and fields, and context, one per line):

```json
{
  "channel_id": "C123",
  "ts": "1700000000.000000",
  "user_name": "ci-bot",
  "text": "Build failed · linux",
  "blocks_text": "Build failed\n*Version*\n1.2.3\n*OS*\nlinux"
}
```

`blocks_text` is left out when the blocks only repeat `text`, that is, when
they contain no word that `text` lacks. When `text` is empty, the rendered blocks go into `text`
instead, as before.

Slack's `text` fallback leaves out table blocks. When a message contains a
`table` block, `text` is rebuilt from its blocks instead: rich text as mrkdwn
and each table as a Markdown table (first row as header):

```text
*Summary*
| Keyword | Result |
| --- | --- |
| `FOO_BAR` | not found |
```

If the message also has a block or element `slackctl` cannot render, the original
`text` is kept and the tables are appended after it.

- `message list` returns an array of message objects:

```json
[
  {"channel_id": "C123", "ts": "...", "user": "U123", "text": "..."},
  {"channel_id": "C123", "ts": "...", "user": "U456", "text": "..."}
]
```

- `message threads` returns an array of thread subscriptions, newest activity first:

```json
[
  {
    "channel_id": "C123",
    "channel_name": "general",
    "thread_ts": "1700000000.000100",
    "latest": "1700000500.000200",
    "last_read": "1700000300.000000",
    "unread": true,
    "messages": [
      {"channel_id": "C123", "ts": "1700000000.000100", "user": "U123", "text": "..."}
    ]
  }
]
```

`thread_ts` is the root message; pass it to `message list <channel> --thread-ts`. `unread` is
`latest > last_read`. `priority` appears when Slack marks the thread as priority. `messages`
is only present with `--fetch`: the root, then the newest replies in time order (only unread
ones when `unread` is true); if fetching a thread fails, that thread has an
`error` string instead.

- `message unread` returns an array of channels with unread info:

```json
[
  {
    "channel_id": "C123",
    "channel_name": "general",
    "unread_count": 3,
    "messages": [
      {"channel_id": "C123", "ts": "...", "user": "U123", "text": "..."}
    ]
  }
]
```

The `messages` field is only present when `--fetch` is used. With `--fetch`, it is `[]` when
the channel has nothing new. If fetching a channel fails, that channel has an `error` string
(for example `"Slack API error: not_in_channel"`) instead of `messages`. With no unread
channels, the output is `[]`.

## Search shapes

- `search messages` returns:

```json
{
  "messages": [{"channel_id": "C123", "ts": "...", "text": "..."}],
  "total": 42
}
```

- `search files` returns:

```json
{
  "files": [{"id": "F123", "name": "report.pdf", "filetype": "pdf"}],
  "total": 5
}
```

`messages` / `files` is `[]` when nothing matches.

## File shapes

- `file upload` returns the uploaded file info:

```json
{
  "id": "F123",
  "name": "report.pdf",
  "title": "Weekly Report",
  "filetype": "pdf",
  "mimetype": "application/pdf",
  "size": 12345,
  "user": "U123",
  "created": 1700000000,
  "url_private": "https://files.slack.com/files-pri/T1/report.pdf",
  "url_private_download": "https://files.slack.com/files-pri/T1/download/report.pdf",
  "permalink": "https://team.slack.com/files/U1/F1/report.pdf"
}
```

- `file download` returns (when downloading):

```json
{
  "file_id": "F123",
  "path": "./report.pdf"
}
```

- `file download --url-only` returns the full file info (same shape as `file info`).

- `file list` returns:

```json
{
  "files": [
    {"id": "F123", "name": "report.pdf", "filetype": "pdf", "size": 12345}
  ],
  "total": 42
}
```

- `file info` returns the full file info object (same shape as `file upload` output).

## Channel shapes

- `channel list` returns an array:

```json
[
  {"id": "C123", "name": "general", "num_members": 50},
  {"id": "C456", "name": "random", "num_members": 30}
]
```

## User shapes

- `user get` returns:

```json
{
  "id": "U123",
  "name": "alice",
  "real_name": "Alice Smith",
  "display_name": "alice",
  "email": "alice@example.com",
  "title": "Engineer",
  "tz": "America/New_York",
  "status_text": "On vacation until Tuesday",
  "status_emoji": ":palm_tree:",
  "status_expiration": 1794931200
}
```

- `status_text` / `status_emoji` are the user's custom status; `status_expiration` is the Unix time (seconds) it clears. Each is omitted when unset, so a user with no status has none of the three.
- `user list` returns an array of user objects, with the same status fields.

## Canvas shapes

- `canvas get` returns:

```json
{
  "canvas": {
    "id": "F123",
    "title": "My Canvas",
    "markdown": "# Heading\n\nContent here..."
  }
}
```

## Listen shapes

`listen` prints one JSON object per line (JSON Lines), not an array.

- Message event (`text` capped at 2000 chars; `attachments` / `blocks` passed through raw when present; for `message_changed` the content fields come from the edited message; for `message_deleted` they come from `previous_message`, and `ts` / `deleted_ts` are the removed message's timestamp):

```json
{"type":"message","channel":"C123","ts":"1700000000.000200","thread_ts":"1700000000.000100","user":"U456","text":"looks good <@U123>","from_self":false,"is_mention":true,"is_dm":false,"event_ts":"1700000000.000200"}
```

- Other event types (e.g. `reaction_added` via `--types`) are printed as the original Slack payload, unchanged:

```json
{"type":"reaction_added","user":"U456","reaction":"eyes","item_user":"U123","item":{"type":"message","channel":"C123","ts":"1700000000.000100"},"event_ts":"1700000001.000000"}
```
- Control lines:

```json
{"type":"_connected","self":{"id":"U123","name":"alice","team_id":"T123","team_name":"My Team"},"via":"rtm.connect","at":"2026-01-01T00:00:00Z"}
{"type":"_reconnected","self":{"id":"U123","name":"alice","team_id":"T123","team_name":"My Team"},"via":"rtm.connect","attempts":2,"at":"2026-01-01T00:05:00Z"}
{"type":"_auth_error","error":"Slack API error: invalid_auth","at":"2026-01-01T00:00:00Z"}
{"type":"_connect_error","error":"Slack API error: enterprise_is_restricted","at":"2026-01-01T00:00:00Z"}
```

## Auth shapes

- `auth test` returns the raw Slack `auth.test` response:

```json
{
  "ok": true,
  "url": "https://myteam.slack.com/",
  "team": "My Team",
  "user": "alice",
  "user_id": "U123",
  "team_id": "T123"
}
```

- `auth whoami` returns:

```json
{
  "default": "https://myteam.slack.com",
  "workspaces": [
    {
      "workspace_url": "https://myteam.slack.com",
      "workspace_name": "My Team",
      "auth_type": "browser",
      "token": "xoxc-9…abcd"
    }
  ]
}
```
