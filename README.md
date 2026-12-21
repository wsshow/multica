# Multica

English · [简体中文](README.zh.md) · [日本語](README.ja.md) · [Português](README.pt-BR.md)

This customized edition of Multica is a self-hosted workspace for assigning issues to AI coding agents, tracking progress, and reviewing results.

![Multica workspace board](apps/docs/public/images/docs/workspace-overview.webp)

## One-command deployment

With Docker running, make sure you have Docker Compose 2.30+, Bash, and curl. The installer uses Chinese prompts and installs the latest stable release.

```bash
curl -fsSLo multica-personal.sh https://raw.githubusercontent.com/wsshow/multica/main/scripts/install-personal.sh && bash multica-personal.sh
```

Open the address shown in the terminal (default `http://localhost:8080`) and use the one-time setup code to create the owner account.

Use the [standalone CLI wizard](CLI_INSTALL.md#install-and-connect-with-the-wizard) to install, sign in, and start a runtime from a terminal.

[Deployment guide](docs/integrated-image.md) · [Upstream source history](docs/version-mapping.md) · [License](LICENSE) · [Notices](NOTICE)

## Supported agent CLIs (31)

The daemon detects the [supported agent CLIs](#supported-agent-clis-31) you have installed and authenticated — 31 of them in this release.

| Provider | CLI | Provider | CLI |
| --- | --- | --- | --- |
| Claude Code | `claude` | OpenAI Codex | `codex` |
| Cursor Agent | `cursor-agent` | GitHub Copilot CLI | `copilot` |
| OpenCode | `opencode` | OpenClaw | `openclaw` |
| Hermes | `hermes` | Pi | `pi` |
| Antigravity | `agy` | CodeBuddy | `codebuddy` |
| DevEco Code | `deveco` | Grok | `grok` |
| Kimi | `kimi` | Kiro CLI | `kiro-cli` |
| Qoder CLI | `qodercli` | Qoder CN | `qoderclicn` |
| Qwen Code | `qwen` | QwenPaw | `qwenpaw` |
| Reasonix | `reasonix` | Trae CLI | `traecli` |
| DeepSeek Harness | `dsh` | Oh-My-Pi | `omp` |
| MiniMax Code | `mcode` | Dim | `dim` |
| Huawei Cloud CodeArts | `codearts` | ZeroClaw | `zeroclaw` |
| Muse Code | `muse` | Devin CLI | `devin` |
| Amp | `amp` | Factory Droid | `droid` |
| ZCode | `zcode` / ZCode Desktop | | |

- **[Steer a running agent](apps/docs/content/docs/providers.mdx#steer-a-running-run) →** Choose **Add to current run** on a comment or **Steer** in Chat to send guidance while the agent works. Claude Code, Codex, Cursor Agent, Grok, Hermes, Kiro, MiniMax Code, OpenCode, Pi, and Antigravity today.
