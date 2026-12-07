# Listen for events in real time (reference)

`slackctl listen` keeps a websocket open and prints one JSON object per line.
It never exits by itself, so run it as a **background** task
(Claude Code: Bash with `run_in_background: true`) with the narrowest flags:

- Pings or DMs to you: `slackctl listen --mentions-or-dms`
- Replies in one thread (match with `jq --arg`, keeps the command free of double quotes):

```bash
slackctl listen | jq -c --unbuffered --arg ts 1700000000.000100 'select(.thread_ts==$ts)'
```

Lifecycle:

1. Ready when the first line is `{"type":"_connected",...}`; `self.id` is your user id.
2. Control lines:
   - `_reconnected`: the gap is not replayed. Backfill with `message list` (`--thread-ts`) or `message unread --fetch`.
   - `_auth_error`: process exited. Re-auth (see [setup.md](setup.md)), then restart.
   - `_connect_error`: process exited; retrying won't help (Enterprise Grid org-level sessions unsupported). Poll with `message list` / `message unread` instead.
3. Your own messages carry `"from_self": true`; skip them when waiting for someone else.
4. Filters run locally: they cut output, not traffic.
5. Stop the background task when the awaited event arrived or the user stops watching.

Flags: [commands.md](commands.md#listen). Line shapes: [output.md](output.md#listen-shapes).
