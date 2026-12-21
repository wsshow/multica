# Multica

[English](README.md) · 简体中文 · [日本語](README.ja.md) · [Português](README.pt-BR.md)

Multica 定制版是一个可自托管的协作工作区。你可以将任务分配给 AI 编码智能体，跟踪进度并审阅结果。

![Multica 工作区看板](apps/docs/public/images/docs/workspace-overview.webp)

## 一键部署

启动 Docker，准备 Docker Compose 2.30 或更高版本、Bash 和 curl。运行下面的命令安装最新稳定版。

```bash
curl -fsSLo multica-personal.sh https://raw.githubusercontent.com/wsshow/multica/main/scripts/install-personal.sh && bash multica-personal.sh
```

打开终端显示的地址（默认 `http://localhost:8080`），使用一次性初始化码创建所有者账号。

在终端使用或接入另一台电脑，可通过[独立 CLI 向导](CLI_INSTALL.md#install-and-connect-with-the-wizard)完成安装、登录和运行时启动。

[部署指南](docs/integrated-image.zh.md) · [上游版本记录](docs/version-mapping.md) · [许可协议](LICENSE) · [署名信息](NOTICE)

## 支持的智能体 CLI

守护进程自动检测本机已安装并登录的智能体 CLI，一共支持 31 种。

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
| 华为云 CodeArts | `codearts` | ZeroClaw | `zeroclaw` |
| Muse Code | `muse` | Devin CLI | `devin` |
| Amp | `amp` | Factory Droid | `droid` |
| ZCode | `zcode` / ZCode Desktop | | |

- **[运行中插话](apps/docs/content/docs/providers.zh.mdx#插话支持) →** 在任务评论里选**插话到当前运行**，或在对话里选**插话**，就能在智能体工作时补充指令。目前支持 Claude Code、Codex、Cursor Agent、Grok、Hermes、Kiro、MiniMax Code、OpenCode、Pi 和 Antigravity。
