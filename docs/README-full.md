<div align="center">

# Winston

### Scheduled AI agents that *act*, not just think — running on your machine, driven from Slack.

[![CI](https://github.com/codephilip/winston-mvp/actions/workflows/ci.yml/badge.svg)](https://github.com/codephilip/winston-mvp/actions/workflows/ci.yml)
[![Go 1.25](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Next.js 15](https://img.shields.io/badge/Next.js-15-000000?logo=next.js&logoColor=white)](https://nextjs.org)
[![License: MIT](https://img.shields.io/badge/License-MIT-22c55e.svg)](LICENSE)
[![Test Coverage](https://img.shields.io/badge/coverage-%E2%89%A560%25-22c55e.svg)](#repo-quality)

**You write an agent as a Markdown file. Winston turns it into a Slack command, a REST endpoint, a web chat, and a cron job — all at once.**

![Winston dashboard](docs/img/dashboard.webp)

</div>

---

## The pitch in 30 seconds

Every cloud AI platform runs in a sandbox. It can't use your CLI tools, read your local files, SSH into your servers, hit your internal APIs, or run the scripts you've spent years building. You're forever copying context in and results out.

**Winston inverts that.** Your agents run *on your machine* as real Claude CLI processes. They inherit your entire environment — shell, `PATH`, SSH keys, databases, browser, API tokens, everything. Slack is just the remote control. A flat-rate [Claude Max subscription](https://claude.ai) means no per-token billing.

The headline feature is **scheduling**: a cron entry that runs a full agent — with all your tools — and posts the result to Slack. Not "summarise this URL every morning" text generation. An agent that can *do things*: scrape live data, run a scan, push a file, hit an API, generate an image, and report back while you sleep.

> 🧩 This README ships with two companion branches you can browse as worked examples:
> - **[`feat/jobs-pipeline-showcase`](../../tree/feat/jobs-pipeline-showcase)** — the Apify multi-marketplace job pipeline (the flagship use case below)
> - **`docs/repo-showcase`** — the docs/quality pass you're reading right now

---

## Table of contents

- [Why scheduling is the whole point](#why-scheduling-is-the-whole-point)
- [Flagship use case: the Apify jobs pipeline](#flagship-use-case-the-apify-jobs-pipeline)
- [Run it locally in 5 minutes (Docker)](#run-it-locally-in-5-minutes-docker)
- [Connect Slack (the only fiddly part, made painless)](#connect-slack-the-only-fiddly-part-made-painless)
- [Write your first agent](#write-your-first-agent)
- [Native install (no Docker)](#native-install-no-docker)
- [Using Winston](#using-winston)
- [Architecture](#architecture)
- [Repo quality](#repo-quality)
- [Security](#security)
- [Troubleshooting](#troubleshooting)

---

## Why scheduling is the whole point

![Schedule manager](docs/img/schedules.webp)

Claude Code has a built-in `/schedule` that creates **cloud** cron jobs on Anthropic's infra. Winston deliberately runs its own **local** scheduler instead — and that difference *is* the product.

| | **Winston** (local cron) | Claude `/schedule` (cloud) |
|---|---|---|
| Tool access | Full — SSH, browser, filesystem, internal APIs, your whole machine | None — isolated sandbox |
| Environment | Your `.env`, credentials, MCP servers, every skill | Clean room, no secrets |
| What it can do | `ssh kali`, scrape sites, call APIs, run scripts, generate images | Text generation only |
| Slack posting | Direct, via your bot token | Requires connector setup |
| Debugging | `tail -f` the router log | Black box |

A scheduled **pentester** actually SSHes into Kali and runs the scan. A scheduled **jobs** agent actually scrapes LinkedIn through Apify and writes 800 rows to SQLite. A scheduled **social** agent actually generates campaign images with Google's Nano Banana / Gemini image models and drafts the posts. Cloud `/schedule` can do none of that — it has no machine, no creds, no tools.

Create one from the dashboard, the API, or Slack:

```bash
curl -X POST -u "$USER:$PASS" http://localhost:49710/api/schedules \
  -H 'Content-Type: application/json' \
  -d '{
    "agent_id": "jobs-weekly",
    "cron": "0 8 * * 1",
    "prompt": "Run the weekly jobs pipeline: scrape, score, package.",
    "slack_channel": "#jobs"
  }'
```

That's the screenshot above — real schedules running a YouTube pipeline, a jobs scrape, and a status check on a cron. **Agents that act, not just think.**

---

## Flagship use case: the Apify jobs pipeline

This is the showcase for *what a scheduled actor can actually do*. The full feature lives on the **[`feat/jobs-pipeline-showcase`](../../tree/feat/jobs-pipeline-showcase)** branch so `main` stays lean — check it out to see the entire flow.

<table>
<tr>
<td width="55%"><img src="docs/img/jobs.webp" alt="Jobs board with scored listings"></td>
<td width="45%"><img src="docs/img/jobs-wizard.webp" alt="Multi-marketplace scrape wizard"></td>
</tr>
</table>

A search wizard fans out one query across **LinkedIn, Indeed, Glassdoor, Upwork, and Google Jobs** in parallel — each marketplace is an [Apify](https://apify.com) actor (`apify-linkedin-jobs.js`, `apify-indeed-jobs.js`, …). The pipeline then:

1. **Scrapes** every source concurrently and salvages partial datasets if an actor hits a plan limit.
2. **Dedupes & scores** ~800 listings against the candidate's resume (the `score` column you see on the left).
3. **Imports** into a local SQLite DB and renders the searchable, filterable board above.
4. **Packages** the top matches — tailored resume variant per role — and can **auto-apply** via a stealth Playwright agent (`myteam-jobs-apply`).
5. **Re-attaches**: the scrape runs server-side in a goroutine, so a status pill follows it across page navigation and reloads.

Now wire it to a schedule and it runs itself: **`cron: "0 8 * * 1"` → fresh scored job board in Slack every Monday at 8am, no human in the loop.** That is the entire thesis of Winston in one feature.

> The same pattern powers the **social/marketing** agents: a scheduled actor researches competitor trends, generates campaign visuals with **Google Nano Banana / Gemini 3 Pro Image** (`nanobanana` / `ai-image-generation` skills), and drafts the posts — images and all — into your queue.

---

## Run it locally in 5 minutes (Docker)

The easiest path. You get the **web** UI and the **worker** (router + Slack loop) as two containers, both bound to loopback only.

### Prerequisites

| Tool | Why |
|------|-----|
| **Docker + Compose** | Runs both services |
| **Claude CLI**, authenticated once (`npm i -g @anthropic-ai/claude-code && claude`) | The AI runtime — agents are Claude processes using your Max subscription |

### Steps

```bash
git clone https://github.com/codephilip/winston-mvp.git
cd winston-mvp
cp .env.example .env          # fill in POLYMR_USER / POLYMR_PASS now; Slack tokens later

mkdir -p ~/.claude/agents     # your agents live here (mounted into the container)
cat > ~/.claude/agents/winston.md <<'EOF'
---
name: winston
description: Personal assistant and orchestrator
model: sonnet
---
You are Winston, a personal AI assistant with full access to this machine.
Be concise and practical.
EOF

docker compose up -d --build
curl http://localhost:49710/health        # {"status":"ok", ...}
open http://localhost:49710               # dashboard (Basic Auth: your POLYMR_USER/PASS)
```

`docker-compose.yml` mounts `~/.claude/agents` read-through, persists config/logs in named volumes, and publishes **only** `127.0.0.1:49710`. Your machine exposes no public port — [Slack reaches it over an outbound websocket](#architecture), nothing inbound.

**That's a working Winston.** The next section connects Slack so you can drive it from your phone.

---

## Connect Slack (the only fiddly part, made painless)

Slack setup is ~5 minutes of clicking. Do it once. With **Socket Mode** there are *no* request URLs to host, no ngrok, no public endpoint — the router dials out to Slack.

<details>
<summary><strong>Step-by-step (click to expand)</strong></summary>

1. **[api.slack.com/apps](https://api.slack.com/apps) → Create New App → From scratch.** Name it `Winston`, pick your workspace.
2. **Basic Information → App Credentials** → copy **Signing Secret** → `.env` `SLACK_SIGNING_SECRET=`.
3. **Socket Mode → enable.** Generate an App-Level Token with `connections:write` → `.env` `SLACK_APP_TOKEN=xapp-…`.
4. **App Home** → set Display Name `Winston`, username `winston`.
5. **OAuth & Permissions → Bot Token Scopes** → add: `chat:write`, `chat:write.customize`, `commands`, `app_mentions:read`, `channels:history`, `groups:history`, `im:history`.
6. **Install to Workspace** → copy **Bot User OAuth Token** → `.env` `SLACK_BOT_TOKEN=xoxb-…`.
7. **Slash Commands** → create `/winston` (and one per agent). No Request URL needed.
8. **Event Subscriptions → enable** → subscribe to `app_mention`, `message.channels`, `message.groups`, `message.im`. No Request URL needed.
9. **Interactivity & Shortcuts → enable.** No Request URL needed.

</details>

Then restart the worker so it picks up the tokens:

```bash
docker compose up -d --force-recreate router
docker compose logs -f router | grep slack/socket   # expect: [slack/socket] connected
```

Test it from any channel the app is in:

```
/winston hello
```

You'll get a `_thinking…_` placeholder, then a threaded reply. **Reply in the thread to continue the conversation** — Winston resumes the same Claude session, so context carries.

---

## Write your first agent

An agent is a Markdown file in `~/.claude/agents/`. Frontmatter on top, system prompt below. The filename is irrelevant — the `name` is the Slack command.

```markdown
---
name: researcher          # → becomes /researcher in Slack
description: Deep research on any topic
model: opus               # opus | sonnet | haiku  (default: sonnet)
---

You are a research agent. Given a topic, research it thoroughly with web
search, synthesize findings, and present a clear summary with sources.
```

Drop the file, restart the worker (`docker compose restart router`), add a `/researcher` slash command in Slack, done. The agent is instantly live across Slack, the REST API, the web chat, **and** the scheduler. Adding an agent takes ~2 minutes and zero code.

---

## Native install (no Docker)

<details>
<summary><strong>Build & run from source (click to expand)</strong></summary>

```bash
# Prereqs: Go 1.25+, Node 20+, Claude CLI (authenticated)
make deps                          # go mod tidy + npm install
make build                         # builds bin/polymr
cd web && npm run build && cd ..

# Two tabs:
make run                           # tab 1 — Go router :49710
cd web && npm start                # tab 2 — Next.js :49711
```

To keep it running forever, install it as a service:

```bash
make install-services              # macOS launchd / Linux systemd, auto-restart
./scripts/restart.sh               # rebuild + bounce everything
```

Off-host access to the web UI (Slack already works from anywhere via Socket Mode):

```bash
tailscale serve --bg --https=443 http://127.0.0.1:49710
```

Full ops reference: [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md).

</details>

---

## Using Winston

| Surface | How |
|---|---|
| **Slack** | `/marketing analyze competitor Acme` — every agent is a slash command. Reply in-thread to continue. |
| **Model override** | `/winston opus: write a detailed architecture proposal` — switch model per prompt. |
| **@mention** | `@Winston /youtube what's trending in tech?` in any channel the bot is in. |
| **Web dashboard** | `http://localhost:49710` — agent cards, chat, voice, schedules, the jobs board. |
| **REST API** | `POST /api/agents/{name}/run`, `GET/POST/DELETE /api/schedules` — all Basic-Auth'd. |
| **Voice** | Talk to agents, hear replies (needs `ELEVENLABS_API_KEY`). |

```bash
# Run an agent over HTTP
curl -X POST -u "$USER:$PASS" http://localhost:49710/api/agents/winston/run \
  -H 'Content-Type: application/json' -d '{"prompt": "what changed in my project this week?"}'
```

---

## Architecture

```
Your phone
  → Slack: "/jobs-weekly run the pipeline"
    → Slack servers
      → outbound websocket (Socket Mode) into your machine   ← no inbound port
        → Go router on 127.0.0.1:49710
          → rate-limit → Slack verify / Basic Auth → input sanitization
            → claude --print --model … (subprocess, your full environment)
              → Apify scrape · SQLite · image gen · SSH · APIs …
                → result streamed back into the Slack thread
```

The machine exposes **no public port**. Slack works because the router holds an outbound Socket Mode websocket. The web UI is loopback-only; reach it remotely via Tailscale Serve (identity check + Basic Auth = defence in depth).

```
cmd/polymr/main.go            Entry point — HTTP server + Socket Mode loop
internal/
  agents/manager.go           Agent registry, sessions, local scheduler, Claude exec
  router/                     HTTP routing, Next.js proxy, auth, audit log, rate limit
  router/jobs_handlers.go     Apify multi-source scrape + scoring + DB import
  scheduler/scheduler.go      Cron-driven scheduled agent runs
  slack/                      Socket Mode, slash commands, events, interactive
  sanitize/                   Input validation + prompt-injection defence
  voice/                      ElevenLabs TTS/STT
web/src/app/                  Next.js dashboard — agents, chat, voice, schedules, jobs
```

Deeper dives: [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) · [docs/OVERVIEW.md](docs/OVERVIEW.md) · [docs/AGENTS.md](docs/AGENTS.md).

---

## Repo quality

This repo is meant to be a reference for how we build and ship.

- **CI on every PR** ([`.github/workflows/ci.yml`](.github/workflows/ci.yml)) — Go unit tests with `-race`, **≥60% coverage gate**, build verification, security checks (hardcoded-secret scan, dangerous-pattern audit), `golangci-lint`, and a full frontend type-check + lint + build.
- **Tested** — `make test` runs the suite with the race detector; `make test-security` runs the security-specific tests; `make test-cover` produces an HTML coverage report.
- **Documented** — every subsystem has a doc in [`docs/`](docs/) (see the [docs index](docs/README.md)), and a [threat model](docs/SECURITY.md).
- **Branch hygiene** — feature work lives on branches with focused PRs; `main` stays releasable. This effort is itself split into a docs branch and a [jobs-feature branch](../../tree/feat/jobs-pipeline-showcase).
- **Contributing** — conventions and local checks in [CONTRIBUTING.md](CONTRIBUTING.md).

```bash
make test          # race-enabled unit tests
make test-cover    # coverage report
make lint          # go vet + golangci-lint
```

---

## Security

| Layer | What it does |
|---|---|
| **Loopback-only bind** | Router & frontend listen on `127.0.0.1`. No public ports. Slack is an outbound websocket. |
| **Basic Auth** | Every `/api/*` and dashboard request needs user + password. |
| **Rate limiting** | 100 req/min API, 10 req/min auth, per IP. |
| **Input sanitization** | Input truncated to 4k chars; known prompt-injection patterns stripped. |
| **Audit log** | Every authenticated request logged as JSON (IP, user, path, status). |
| **Security headers** | CSP, `X-Frame-Options: DENY`, nosniff, referrer policy. |

**You must:** pick a strong `POLYMR_PASS`, never commit `.env` (git-ignored), keep the Claude CLI updated, and scope each agent's system prompt deliberately — agents run with your user permissions. Full threat model & hardening checklist: [docs/SECURITY.md](docs/SECURITY.md).

---

## Troubleshooting

| Symptom | Fix |
|---|---|
| `command not found: claude` | `npm i -g @anthropic-ai/claude-code`; ensure npm global bin is on `PATH`. |
| Slack bot silent | `SLACK_APP_TOKEN` set & `xapp-`? Router log shows `[slack/socket] connected`? Regenerate the App-Level Token if stuck. |
| Connects but ignores events | Re-check OAuth scopes & Event Subscriptions, then reinstall the app. |
| Old bot name shown | App Home display name + `chat:write.customize` scope, then reinstall. |
| Empty agent list | `ls ~/.claude/agents/` — each `.md` needs valid frontmatter with `name:`. |
| Empty/error agent reply | Test directly: `claude --print --model sonnet "hello"`. If that fails, re-auth the CLI. |
| 502 Bad Gateway | Router crashed — `docker compose logs router` (or `/tmp/winston-router.err.log`). |

---

## License

[MIT](LICENSE) © Winston contributors
