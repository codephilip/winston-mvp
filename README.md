# Winston — talk to your local dev machine from Slack

Winston is a tiny Go service you run **on your own machine**. You DM a Slack bot,
it runs a [Claude Code](https://claude.com/claude-code) agent locally — with your
shell, your files, your tools — and posts the answer back in Slack.

The interesting part is the transport. Winston uses **Slack Socket Mode**: your
machine opens an *outbound* WebSocket to Slack and listens on it. There is

- **no inbound port**,
- **no public URL**,
- **no tunnel** (no ngrok / Cloudflare / Tailscale required).

Slack is the only way in, and you only ever dial *out*. See
[Security](#security) for why that matters.

> This is the minimal, self-hostable MVP. Optional extras (a web dashboard,
> scheduled agents, voice, a pentester agent) exist but are off by default —
> see [What's optional](#whats-optional). The full original docs are in
> [`docs/README-full.md`](docs/README-full.md).

---

## How it works

```
You (Slack)  ──DM / @mention──▶  Slack
                                   │  outbound WebSocket (Socket Mode)
                                   ▼
                        Winston (Go, on your machine)
                                   │  spawns `claude` CLI
                                   ▼
                          Claude Code agent
                     (your shell, files, tools)
                                   │
                                   ▼
                         result ──▶ Slack ──▶ You
```

---

## Quickstart (about 10 minutes)

### 0. Prerequisites

- **Go 1.25+** — `go version`
- **Claude Code CLI**, installed and logged in once:
  ```bash
  npm install -g @anthropic-ai/claude-code
  claude            # then run /login  (Claude Pro/Max or API key)
  ```
  Verify: `claude --version`
- A Slack workspace where you can create an app.

### 1. Create a Slack app with Socket Mode

1. Go to <https://api.slack.com/apps> → **Create New App** → **From scratch**.
   Name it (e.g. "Winston") and pick your workspace.
2. **Socket Mode** (left sidebar) → toggle **Enable Socket Mode** on.
   When prompted, create an **App-Level Token** with the `connections:write`
   scope. Copy it — this is your `SLACK_APP_TOKEN` (starts with `xapp-`).
3. **OAuth & Permissions** → **Bot Token Scopes**, add:
   - `app_mentions:read` — see when you @mention the bot
   - `chat:write` — post replies
   - `im:history` — read DMs sent to the bot
   - `im:read`, `im:write` — open/use DMs
   - `commands` — (only if you want slash commands)
   - `channels:join`, `channels:history` — (only if you'll use it in channels)
4. **Event Subscriptions** → toggle **Enable Events** on, then under
   **Subscribe to bot events** add:
   - `app_mention`
   - `message.im`
   - `message.channels` — (only if you'll use it in channels)

   With Socket Mode on you do **not** set a Request URL — events arrive over the
   WebSocket.
5. **Install App** (or **OAuth & Permissions → Install to Workspace**). Copy the
   **Bot User OAuth Token** — this is your `SLACK_BOT_TOKEN` (starts with `xoxb-`).
6. Find **your** Slack user ID: click your profile → **⋮ → Copy member ID**
   (looks like `U0123ABCD`). You'll allowlist it next.

### 2. Configure and run

```bash
git clone https://github.com/codephilip/winston-mvp.git
cd winston-mvp

make setup        # creates .env from the template + installs the demo agent
```

Edit `.env` and fill in the four values:

```ini
SLACK_BOT_TOKEN=xoxb-...        # from step 1.5
SLACK_APP_TOKEN=xapp-...        # from step 1.2
SLACK_ALLOWED_USERS=U0123ABCD   # YOUR user ID from step 1.6
SLACK_OWNER_ID=U0123ABCD        # same ID
```

Then:

```bash
make run
```

You should see:

```
[agents] loaded demo (model=sonnet)
[slack/access] allowlist active: 1 user(s) permitted
[slack/socket] connected
```

### 3. Talk to it

DM your bot (or @mention it in a channel it's in):

> **you:** what's the git status of this repo? cd into ~/projects/winston first
>
> **Winston:** _…runs `git status` on your machine and replies with the output._

That's the whole loop: Slack message → Winston → Claude Code on your machine →
reply in Slack.

---

## Writing your own agent

Agents are Markdown files with YAML frontmatter, stored in
`~/.claude/agents/`. The filename (and `name:`) becomes the command. Copy the
demo and edit:

```bash
cp agents/demo.md ~/.claude/agents/myagent.md
```

```markdown
---
name: myagent
description: What this agent does.
model: sonnet        # opus | sonnet | haiku
timeout: 300         # seconds
max_turns: 25
---

# My Agent
You are ...
```

Restart Winston (`make run`) and `@mention` it: `@Winston myagent do the thing`.
You can also DM the bot and it'll route to the demo agent by default.

---

## Security

This is the whole thesis, so it's worth being precise.

**Outbound-only transport.** Winston connects to Slack with Socket Mode — an
outbound WebSocket. It opens no listening socket for Slack, exposes no public
URL, and needs no tunnel. There is nothing on the internet pointing at your
machine to attack. (The legacy inbound HTTP Events API path still exists in
`internal/slack/verify.go` but is **not wired in**; it's clearly marked legacy.)

**The real exposure is command execution.** An allowed Slack user can make the
agent run commands on your machine with *your* privileges — the agent runs
`claude --dangerously-skip-permissions`. Treat anyone you allowlist as having a
shell on your box. Guards in place:

- **Sender allowlist** (`internal/slack/access.go`) — only Slack user IDs in
  `SLACK_ALLOWED_USERS` (or `SLACK_OWNER_ID`) can drive the bot. Everyone else
  is denied and logged. If both are empty the bot runs **open** and logs a loud
  warning on every message — never do that on a real machine.
- **Input sanitization** (`internal/sanitize/sanitize.go`) — truncates input and
  strips common prompt-injection patterns before it reaches the agent.
- **Audit log** (`internal/router/audit.go`) — every HTTP request to the local
  API/dashboard is logged as JSON (default `~/Library/Logs/polymr-audit.log`),
  including failed auth attempts.
- **Rate limiting** (`internal/router/ratelimit.go`) — per-IP limits on the
  local HTTP API to blunt brute force.
- **Basic auth** (`internal/router/auth.go`) — protects the optional web
  dashboard; constant-time credential comparison. The HTTP server binds to
  `127.0.0.1` only.

**Hardening tips:** run Winston as a low-privilege user, point your demo agents
at a scratch directory, and keep `SLACK_ALLOWED_USERS` to just yourself.

---

## What's optional

The core path is: **Slack message → router → Claude Code agent → reply.**
Everything below is off by default and not needed to run the demo:

| Optional feature | How it's gated | Notes |
|---|---|---|
| Web dashboard (`web/`, Next.js) | Only runs if you start it (`make frontend`); API needs `POLYMR_USER`/`POLYMR_PASS` | Not required for Slack ↔ agent |
| Scheduled agents (cron) | No schedules exist until you create them | `internal/scheduler`, `internal/agents` |
| Voice (ElevenLabs) | Endpoints return 503 unless `ELEVENLABS_API_KEY` is set | `internal/voice` |
| Pentester / Kali agent | Inactive unless `KALI_VM_*` set | `internal/kali` |
| Ops notifications | Off unless `SLACK_NOTIFY_CHANNEL` set | `internal/notify` |
| Legacy inbound Slack transport | Not wired in; `verify.go` marked legacy | Use Socket Mode instead |

---

## Make targets

```
make setup   # create .env + install the demo agent  (run once)
make run     # build and run Winston (loads .env)
make build   # build to bin/polymr
make test    # run the Go test suite
make lint    # go vet (+ golangci-lint if installed)
```

## License

MIT — see [LICENSE](LICENSE).
