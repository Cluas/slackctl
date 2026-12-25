# Setup: installation + auth (reference)

Only needed when `slackctl` is missing from `$PATH` or auth fails
(`invalid_auth`, `not_authed`, `_auth_error`, no workspaces in `auth whoami`).

## Install

Single static binary, no runtime deps (macOS/Linux/Windows, amd64 + arm64).

- macOS/Linux: `brew tap cluas/tap && brew install slackctl`
- Windows: `scoop bucket add cluas https://github.com/cluas/scoop-bucket` then `scoop install slackctl`
- With Go: `go install github.com/cluas/slackctl/cmd/slackctl@latest`
- Manual: download the archive for your OS/arch from https://github.com/cluas/slackctl/releases and put `slackctl` on `PATH`.

Ask the user before installing anything.

## Auth

Credentials are read from local apps. All four `auth import-*` commands work on
macOS, Linux and Windows.
Cookie decryption: macOS Keychain, Linux Secret Service (`secret-tool` from
`libsecret-tools` / `libsecret`, falls back to the `peanuts` password), Windows DPAPI. Firefox cookies are plaintext.

Use one import command, then check it. `whoami` lists the configured workspaces
with secrets redacted:

```bash
slackctl auth import-desktop
slackctl auth import-chrome
slackctl auth import-brave
slackctl auth import-firefox
slackctl auth test
slackctl auth whoami
```

Manual alternatives:

```bash
export SLACK_TOKEN="xoxc-..."  SLACK_COOKIE_D="xoxd-..."  SLACK_WORKSPACE_URL="https://myteam.slack.com"
slackctl auth add --workspace-url https://myteam.slack.com --xoxc xoxc-... --xoxd xoxd-...
```

Never print, log or paste tokens/cookies into chat. Don't run `auth import-*`,
`auth add` or `auth remove` unless the user asks.
