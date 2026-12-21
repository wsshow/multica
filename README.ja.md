# Multica

[English](README.md) · [简体中文](README.zh.md) · 日本語 · [Português](README.pt-BR.md)

Multica のカスタマイズ版は、AI コーディングエージェントにタスクを割り当て、進捗の確認や成果のレビューができるセルフホスト型のワークスペースです。

![Multica のワークスペースのボード](apps/docs/public/images/docs/workspace-overview.webp)

## コマンドひとつでデプロイ

Docker を起動し、Docker Compose 2.30 以上、Bash、curl を用意してください。インストーラーの案内は中国語で、最新の安定版がインストールされます。

```bash
curl -fsSLo multica-personal.sh https://raw.githubusercontent.com/wsshow/multica/main/scripts/install-personal.sh && bash multica-personal.sh
```

ターミナルに表示されたアドレス（既定値は `http://localhost:8080`）を開き、初回セットアップコードでオーナーアカウントを作成してください。

[スタンドアロン CLI のセットアップ](CLI_INSTALL.md#install-and-connect-with-the-wizard)では、ターミナルからインストール、ログイン、ランタイムの起動まで行えます。

[デプロイガイド（英語）](docs/integrated-image.md) · [上流バージョンの履歴](docs/version-mapping.md) · [ライセンス](LICENSE) · [著作権表示](NOTICE)

## 対応するエージェント CLI

デーモンはインストール済みでログイン済みの CLI を自動検出します。31 種類に対応しています。

| プロバイダー | CLI | プロバイダー | CLI |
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

- **[実行中のエージェントに指示を出す](apps/docs/content/docs/providers.ja.mdx#割り込みへの対応) →** タスクのコメントで **現在の実行に追加**、またはチャットで **割り込み** を選ぶと、作業中のエージェントに指示を送れます。現在は Claude Code、Codex、Cursor Agent、Grok、Hermes、Kiro、MiniMax Code、OpenCode、Pi、Antigravity に対応しています。
