# Multica

[English](README.md) · [简体中文](README.zh.md) · [日本語](README.ja.md) · Português

Esta edição personalizada do Multica permite atribuir tarefas a agentes de programação, acompanhar o andamento e revisar os resultados no seu próprio servidor.

![Quadro do Multica](apps/docs/public/images/docs/workspace-overview.webp)

## Instalação pessoal

Com Docker Compose 2.30 ou posterior, Bash e curl, execute o instalador da versão estável. As instruções no terminal estão em chinês.

```bash
curl -fsSLo multica-personal.sh https://raw.githubusercontent.com/wsshow/multica/main/scripts/install-personal.sh && bash multica-personal.sh
```

Abra o endereço exibido no terminal (por padrão, `http://localhost:8080`) e use o código de configuração para criar sua conta. No computador onde os agentes serão executados, conecte o [Desktop](apps/docs/content/docs/desktop-app.pt-BR.mdx) ou a [CLI](apps/docs/content/docs/cli.pt-BR.mdx) e escolha uma das [ferramentas compatíveis](#clis-de-agentes-suportadas-31).

[Implantação](apps/docs/content/docs/self-host-quickstart.pt-BR.mdx) · [Histórico de versões](docs/version-mapping.md) · [Licença](LICENSE) · [Avisos](NOTICE)

## CLIs de agentes suportadas (31)

O daemon detecta as ferramentas instaladas e autenticadas — 31 delas nesta versão.

| Provedor | CLI | Provedor | CLI |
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

- **[Direcione um agente em execução](apps/docs/content/docs/providers.pt-BR.mdx#direcionar-uma-execução-em-andamento-steer-a-running-run) →** Escolha **Adicionar à execução atual** no comentário da tarefa ou **Guiar** no chat para enviar instruções enquanto o agente trabalha. Hoje com suporte a Claude Code, Codex, Cursor Agent, Grok, Hermes, Kiro, MiniMax Code, OpenCode, Pi e Antigravity.
