# PicoClaw Privacy Fork

This is a privacy-hardened fork of [PicoClaw](https://github.com/sipeed/picoclaw).

## Changes from upstream

### Cloud providers removed
- All cloud LLM API entries stripped from `defaults.go` (OpenAI, Anthropic, Google, DeepSeek, Groq, etc.)
- Only local providers remain: **Ollama** (default) and **VLLM**

### External calls disabled
- `pkg/auth/anthropic_usage.go` — Anthropic OAuth usage fetch stubbed out (no calls to `api.anthropic.com`)
- `pkg/auth/oauth.go` — OpenAI and Google Antigravity OAuth configs stubbed out (no calls to `auth.openai.com` or `accounts.google.com`)
- `pkg/config/defaults.go` — ClawHub skills registry disabled (no calls to `clawhub.ai`)

### DNS hardcoding removed
- `cmd/picoclaw/dns_noresolv.go` — Removed Google (8.8.8.8) and Cloudflare (1.1.1.1) DNS fallback defaults
  - Previously: would use Google/Cloudflare DNS if `/etc/resolv.conf` missing
  - Now: exits silently if no `PICOCLAW_DNS_SERVER` env var set (relies on system resolver)

## What still works
- All Ollama local models
- DuckDuckGo search (no API key needed, minimal privacy footprint)
- All local tools (exec, file read/write, cron, etc.)
- Heartbeat / scheduled tasks (reads local `HEARTBEAT.md`)
- MCP support
- All channel integrations (Telegram, Discord, etc.) — still opt-in via config

## Workspace
Configured to use `/home/k/jarvis-brain/` as shared vault with Riko and OpenClaw.
