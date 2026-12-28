<div align="center">

<img src="docs/logo.svg" width="112" alt="slackctl logo">

# slackctl

### 让 AI Agent 用上 Slack，直接用你现有的登录。

给 AI Agent 和人用的 Slack 命令行工具，只有一个可执行文件。<br>
读线程、看未读、搜索、发消息、等回复，结果都是 JSON。

[![Release](https://img.shields.io/github/v/release/Cluas/slackctl?label=release&color=4A154B)](https://github.com/Cluas/slackctl/releases/latest) [![CI](https://img.shields.io/github/actions/workflow/status/Cluas/slackctl/ci.yml?branch=main&label=CI)](https://github.com/Cluas/slackctl/actions/workflows/ci.yml) [![Stars](https://img.shields.io/github/stars/Cluas/slackctl?style=flat&color=4A154B)](https://github.com/Cluas/slackctl/stargazers) [![License](https://img.shields.io/badge/license-MIT-4A154B)](LICENSE)<br>
![macOS](https://img.shields.io/badge/macOS-000000?logo=apple&logoColor=white) ![Windows](https://img.shields.io/badge/Windows-0078D4) ![Linux](https://img.shields.io/badge/Linux-FCC624?logo=linux&logoColor=black)

**[官网（英文）](https://blog.cluas.eu.org/slackctl/)** &nbsp;·&nbsp; **[下载](https://github.com/Cluas/slackctl/releases/latest)** &nbsp;·&nbsp; **[命令（英文）](skills/slackctl/references/commands.md)** &nbsp;·&nbsp; **[输出格式（英文）](skills/slackctl/references/output.md)** &nbsp;·&nbsp; [English](README.md) · **简体中文**

</div>

<br>

```console
$ slackctl message threads --unread --fetch | jq -c '.[] | [.channel_name, .messages[].text]'
["release","Shipping 2.4 today?","Yes, after the migration"]
["incidents","API latency is up","Rolled back, back to normal"]
```

## slackctl 适合你吗？

- **不用装 Slack 应用，也不用申请 bot token。** slackctl 从 Slack 桌面版、Chrome、Brave 或 Firefox 导入登录信息，你能看到的它都能看到。
- **为 Agent 设计。** 结果都是 JSON，仓库自带 skill，支持 Claude Code、Codex、Gemini CLI 等。
- **能看到 bot 看不到的内容。** 包括你的未读消息、关注的线程和稍后处理列表。
- **只有一个可执行文件。** 不需要 Node.js，没有运行时依赖，支持 macOS、Linux 和 Windows（amd64、arm64）。

如果你要开发给别人安装的 Slack 应用，请用 Slack 官方 SDK 和 bot token。用导入的登录时，slackctl 的操作都以**你本人**的身份进行，发出的消息也显示为你发的。另外，部分命令用的是 Slack 没有公开文档的接口，可能随时变化。

## 快速开始

**1 · 安装**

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
<summary>其他方式：预编译文件、Go、源码编译</summary>

<br>

- **预编译文件**：从 [releases 页面](https://github.com/Cluas/slackctl/releases)下载对应系统和架构的压缩包，解压后把 `slackctl`（Windows 上是 `slackctl.exe`）放进 `PATH`。
- **Go**：`go install github.com/cluas/slackctl/cmd/slackctl@latest`
- **源码编译**：

  ```bash
  git clone https://github.com/cluas/slackctl.git
  cd slackctl
  make build            # 编译当前平台
  make cross            # 编译所有平台，输出到 dist/
  ```

</details>

**2 · 导入登录信息**。你在哪个应用里登录了 Slack，就从哪个导入：

```bash
slackctl auth import-desktop      # 或 import-chrome、import-brave、import-firefox
slackctl auth test
```

**3 · 试一下**

```bash
slackctl message unread --fetch
slackctl message list general --limit 20
```

## 在 AI Agent 里使用

```bash
npx skills add cluas/slackctl -g
```

重开 Agent 会话，然后就可以这样说：

> - 总结一下这个 Slack 线程：`<url>`
> - 今天 Slack 上我错过了什么？
> - 这个线程有人回复时告诉我

<details>
<summary>不用 npx 安装 skill</summary>

<br>

```bash
git clone https://github.com/cluas/slackctl.git
bash slackctl/scripts/install-skill.sh
```

skill 会复制到 `~/.claude/skills/` 和 `~/.agents/skills/`。

</details>

## 能做什么

| | |
| :-- | :-- |
| **`message`** | 查看、列出、发送（支持 Block Kit）、编辑和删除消息，添加和移除表情回应 |
| **`message unread`** | 有未读消息的频道，加 `--fetch` 连内容一起取 |
| **`message threads`** | 你关注的线程，最近有动静的排在前面 |
| **`message saved`** | 你的稍后处理列表 |
| **`search`** | 搜索消息和文件 |
| **`listen`** | 实时输出新消息、@ 你的消息和私信，每行一个 JSON |
| **`file`** | 上传（支持 stdin）、下载、列出、查看和删除文件 |
| **`channel`** | 列出、创建频道，邀请成员，标记已读 |
| **`user`** | 列出用户，或按 ID、用户名查找 |
| **`canvas`** | 把 canvas 取成 Markdown |
| **`emoji`** | 列出 workspace 的自定义表情 |
| **`auth`** | 导入或添加登录信息，验证，切换 workspace |

### 读

```bash
slackctl message get "https://myteam.slack.com/archives/C0123ABCD/p1700000000000100"
slackctl message list general --thread-ts 1700000000.000100
slackctl search messages "deploy failed" --limit 50
```

机器人常把正文放在 attachments 或 blocks 里，加上 `--attachments` 就能一起取到。

### 写

```bash
slackctl message send general "deploy finished"
slackctl message send U0123ABCD "hello via DM"
slackctl message send general "on it" --thread-ts 1700000000.000100
slackctl message react add general 1700000000.000100 eyes
cat build.log | slackctl file upload - general --filename build.log
```

### 实时监听

```bash
slackctl listen --mentions-or-dms
```

`listen` 会保持一个 websocket 连接，断线自动重连，不会往 Slack 写任何东西。它不支持 Enterprise Grid 的组织级登录。过滤选项、事件字段和长期运行的方法见 [docs/listen.md](docs/listen.md)（英文）。

### 多个 workspace

```bash
slackctl message list general --workspace myteam
slackctl auth set-default https://myteam.slack.com
```

`--workspace` 可以填完整 URL，也可以只填其中能唯一匹配的一段。

## 登录方式

macOS、Linux 和 Windows 都支持导入。解密 cookie 时分别用 macOS 钥匙串、Linux Secret Service 和 Windows DPAPI；Firefox 不需要解密。

也可以手动添加，包括标准的 `xoxb-`、`xoxp-` token：

```bash
slackctl auth add --workspace-url https://myteam.slack.com --xoxc xoxc-... --xoxd xoxd-...
slackctl auth add --workspace-url https://myteam.slack.com --token xoxb-...
```

`message unread`、`message threads` 和 `message saved` 需要浏览器登录信息（`xoxc` + `xoxd`），不能用标准 token。

环境变量优先于已保存的登录信息：

| 变量 | 说明 |
| :-- | :-- |
| `SLACK_TOKEN` | Slack token（`xoxb-`、`xoxp-` 或 `xoxc-`） |
| `SLACK_COOKIE_D` | 名为 `d` 的 cookie，用 `xoxc-` token 时必填 |
| `SLACK_WORKSPACE_URL` | workspace URL，用 `xoxc-` token 时必填 |

## 隐私

slackctl 只和 Slack 通信，没有中间服务器，也不收集使用数据。登录信息**未加密**，保存在 `~/.config/agent-slack/credentials.json`，在 macOS 和 Linux 上只有你的系统用户能读。拿到它就能完全访问你的 Slack 账号，请像密码一样保管。`auth whoami` 的输出会隐去这些信息。

通过 Agent 使用 slackctl 时，它读到的消息会发给该 Agent 的模型服务商。

## 文档

以下文档目前只有英文。

| | |
| :-- | :-- |
| **[命令](skills/slackctl/references/commands.md)** | 所有命令和参数 |
| **[输出格式](skills/slackctl/references/output.md)** | 每个命令输出的 JSON |
| **[目标写法](skills/slackctl/references/targets.md)** | 消息 URL、频道名和 ID |
| **[listen](docs/listen.md)** | 实时事件的详细说明 |
| **[参与贡献](CONTRIBUTING.md)** | 编译、测试和提交 PR |

## 参与贡献

欢迎提 [issue](https://github.com/Cluas/slackctl/issues) 和 PR。

如果 slackctl 对你有用，**点个 ⭐ 能让更多人看到它。**

## 致谢

slackctl 是 [stablyai](https://github.com/stablyai) 的 [agent-slack](https://github.com/stablyai/agent-slack) 的 Go 重写版，两者共用同一个登录信息文件。感谢原作者的优秀设计，让移植变得很顺利。

## 许可证

[MIT](LICENSE)
