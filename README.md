# ssh-portfolio — `ssh chinmay.dev`

A public, read-only **interactive terminal portfolio**. Visitors connect with
a plain SSH command and browse a polished Bubble Tea UI — no accounts, no
passwords, no shell.

```text
$ ssh chinmay.dev

Welcome to the interactive terminal portfolio.
Explore with the arrow keys; press q to quit.

  ╭──────────────────────────────────────────────╮
  │  CHINMAY SHINDE                              │
  │  Backend Engineer | AI Engineer              │
  │  Mumbai, India                               │
  │                                              │
  │  ► About Me                                  │
  │    Professional Experience                   │
  │    Projects                                  │
  │    Technical Skills                          │
  │    Education                                 │
  │    Resume                                    │
  │    Contact                                   │
  │    Exit                                      │
  ╰──────────────────────────────────────────────╯
  ↑/↓ move   enter select   1-8 shortcuts
  b back     q quit
```

## What this is (and is not)

- **Is** a standalone Go SSH server (Charmbracelet Wish) that serves an
  interactive terminal app (Bubble Tea + Lip Gloss) driven by structured
  profile JSON.
- **Is not** a website pretending to be a terminal, and **not** an ordinary
  SSH server: visitors can never get a shell, run a command, browse files,
  or forward ports. The portfolio UI is the *only* session path.

## Architecture

```text
Visitor's terminal
   │  ssh chinmay.dev
   ▼
SSH listener (Go + Wish) ──── guest access (noClientAuth, any username)
   │  exec / subsystem / port-forward → rejected
   │  interactive pty-req + shell    → portfolio
   ▼
Session handler
   ├── limiter          (max concurrent sessions)
   ├── profile source   (HTTP live  → local file fallback, short cache)
   └── Bubble Tea UI    (per-session, sanitized data, resize-aware)
```

```
cmd/server          entrypoint: config → health → ssh → graceful shutdown
internal/config     environment-based configuration
internal/logging    structured slog setup
internal/profile    data model, parsing, sanitizing, file/HTTP sources
internal/terminal   Bubble Tea UI (model / update / view / styles / text)
internal/sshserver  wish server, guest policy, session handler, limiter
internal/health     loopback-only /healthz endpoint
data/profile.json   single source of truth (shared with the website)
tests/              SSH integration tests (guest access, security, limits)
deployments/        Dockerfile + systemd unit
```

## Local development

Prerequisites: Go 1.25+, Docker (optional), an SSH client.

```bash
# 1. Run the server (listens on :2222, generates data/host_key on first run)
go run ./cmd/server

# 2. Connect from another terminal (any username works)
ssh -p 2222 visitor@127.0.0.1

# 3. Run the test suite (unit + SSH integration)
go test ./...
```

The first connection asks to trust the host key — expected; the key at
`data/host_key` is persistent and is never regenerated on restart.

## Configuration

Everything is configured through environment variables (see
[`.env.example`](.env.example)). All variables are optional.

| Variable              | Default              | Purpose                                                        |
| --------------------- | -------------------- | -------------------------------------------------------------- |
| `SSH_PORT`            | `2222`               | SSH listen port (use `22` in production).                       |
| `SSH_HOST_KEY`        | `data/host_key`      | Persistent host key; auto-generated (Ed25519) if missing.       |
| `PROFILE_URL`         | *(empty)*            | Live profile URL; when empty the local file is used.            |
| `PROFILE_FILE`        | `data/profile.json`  | Local profile file (also the HTTP fallback).                    |
| `PROFILE_TIMEOUT`     | `10s`                | Timeout for a single profile fetch.                             |
| `PROFILE_CACHE_TTL`   | `5m`                 | Cache lifetime for successful HTTP fetches.                     |
| `MAX_SESSIONS`        | `10`                 | Concurrent interactive sessions; extras are politely refused.   |
| `IDLE_TIMEOUT`        | `15m`                | Drop connections with no SSH protocol activity.                 |
| `MAX_SESSION_TIMEOUT` | `2h`                 | Absolute maximum connection lifetime.                           |
| `HEALTH_ADDR`         | `127.0.0.1:8081`     | Loopback health endpoint. Keep it on 127.0.0.1.                 |
| `LOG_LEVEL`           | `info`               | `debug`, `info`, `warn`, `error`.                               |
| `LOG_FORMAT`          | `pretty`             | `pretty` or `json`.                                             |

## Profile data — single source of truth

`data/profile.json` is the **only place** professional information lives.
The Go binary contains no personal data: it renders whatever the source
provides.

### Updating information

1. Edit `data/profile.json` (the same file the website uses).
2. Done. New SSH sessions pick up the change — no rebuild, no redeploy:
   - local/file mode: the file is re-read for every session;
   - live/HTTP mode: fetched per session (5 min cache).

### Going live (HTTP mode)

Serve the same JSON from your website (e.g.
`https://chinmay.dev/data/profile.json` — GitHub Pages serves it as-is) and
set:

```bash
PROFILE_URL=https://chinmay.dev/data/profile.json
```

The provider is a clean interface
(`profile.Source.Load(ctx) (*Profile, error)`), so swapping in a real REST
API later needs only a new source implementation — the terminal UI is
untouched. If the HTTP source is down or returns malformed JSON, the server
logs a warning and falls back to the local file so visitors always get a
portfolio.

### Schema highlights

Optional fields the terminal supports (ignored if absent):
`education[].cgpa`, `projects[].live_url`, `metrics`, `extracurriculars`.
The Resume section shows the in-terminal text resume plus a direct PDF link
built from `meta.site_url` + `profile.resume` (e.g.
`https://chinmay.dev/resume/chinmay-shinde.pdf`).

Every string in the document is sanitized at parse time: ANSI/OSC escape
sequences and control characters are stripped before rendering, so a
compromised or malformed data source cannot inject terminal commands into
the UI.


## Security model

This service is public by design. The rules are enforced in code, not by
trust:

| Threat | Mitigation |
| ------ | ---------- |
| Shell / command execution | No shell is ever spawned. `ssh host "cmd"` arrives as an `exec` request, detected via `sess.RawCommand()` and **rejected with exit 1**. Visitor input is never interpolated into a command line — it only drives UI navigation. |
| File access / upload / download | No subsystem handlers are registered, so `sftp`, `scp`, etc. fail at the protocol level. The only "download" is the public resume URL shown as a link. |
| Port forwarding | No local/reverse port-forwarding callbacks are registered; requests are refused by the SSH layer. |
| Agent forwarding / X11 | No request handlers registered; refused. |
| Accounts / credential guessing | The server advertises `noClientAuth` (no auth handler registered): any username is accepted, nothing to guess, nothing to leak. |
| Resource exhaustion | Bounded concurrent sessions (`MAX_SESSIONS`), protocol idle timeout (`IDLE_TIMEOUT`), absolute connection cap (`MAX_SESSION_TIMEOUT`), bounded profile fetch (`PROFILE_TIMEOUT`), 1 MiB cap on profile payloads. |
| Malicious profile data | All profile strings are sanitized (ANSI/OSC escapes + control characters stripped) before rendering. |
| Host key compromise | Persistent Ed25519 key kept out of source control (`.gitignore`); fingerprint published over HTTPS for visitors to verify. |
| Misbehavior under load | Each connection is handled in its own goroutine with a `context` cancelled on disconnect; graceful shutdown on SIGTERM drains cleanly. |

### Verifying the host key

After the first connection, a visitor can verify the server is genuinely
yours by comparing the fingerprint you publish on your HTTPS portfolio:

```bash
ssh-keygen -lf data/host_key.pub
# e.g. 256 SHA256:abcd...EF  chinmay.dev (ED25519)
```

Publish the `SHA256:...` value on `https://chinmay.dev` (a small
"Connect over SSH" section is enough) and visitors can confirm the
`The authenticity of host 'chinmay.dev' can't be established.` warning
shows a fingerprint that matches before they say yes.


## Deployment

Target: a small VPS. Two supported paths — **Docker Compose** (recommended)
or **systemd**. Both use the same `.env`-style configuration and the same
persistent host key in `data/`.

> DNS and VPS access are **not** assumed to be pre-configured. If you don't
> yet point `chinmay.dev` at the VPS, the app still works — just use the
> server's IP and a port, e.g. `ssh -p 2222 you@<vps-ip>`.

### A. Docker Compose

```bash
cp .env.example .env                 # set SSH_PORT=22 for production
docker compose up -d --build

docker compose logs -f ssh-portfolio # watch startup
curl -s http://127.0.0.1:8081/healthz
```

- The container binds `22`; Compose maps it to the host's `SSH_PORT`.
- `./data` is mounted so the host key and `profile.json` survive
  image rebuilds. First boot generates `data/host_key`.
- The healthcheck queries the loopback `/healthz` endpoint.

### B. systemd (bare metal)

```bash
sudo useradd -r -s /usr/sbin/nologin chinmay   # or reuse an existing service user
sudo mkdir -p /opt/ssh-portfolio/data /etc/ssh-portfolio
CGO_ENABLED=0 go build -o /opt/ssh-portfolio/ssh-portfolio ./cmd/server
sudo cp data/profile.json /opt/ssh-portfolio/data/
sudo cp .env.example /etc/ssh-portfolio/ssh-portfolio.env   # set SSH_PORT=22
sudo cp deployments/ssh-portfolio.service /etc/systemd/system/
sudo chown -R chinmay:chinmay /opt/ssh-portfolio
sudo systemctl daemon-reload
sudo systemctl enable --now ssh-portfolio
```

The unit applies sandboxing (`NoNewPrivileges`, `ProtectSystem=strict`,
`PrivateTmp`, etc.) and only allows writes to `/opt/ssh-portfolio/data`.
If your systemd is older and a hardening directive is unsupported, drop
that single line.

### DNS

Point the apex domain at the VPS (create an `A` record):

```
chinmay.dev.   A   <vps-public-ip>
```

Optionally `www` is not needed. If you later want a subdomain like
`ssh.chinmay.dev`, add a second `A` record — the app doesn't care which
name resolves to it.

### Firewall

Only SSH (TCP/22) should be exposed. On Ubuntu/Debian (UFW):

```bash
sudo ufw allow OpenSSH      # if OpenSSH also runs (it can coexist)
# or, if this app owns port 22:
sudo ufw allow 22/tcp
sudo ufw enable
```

Or in cloud security groups: **Inbound TCP 22 → 0.0.0.0/0**. The health
endpoint stays on `127.0.0.1` and must **not** be opened.

> If the VPS already runs OpenSSH on port 22, either (a) stop OpenSSH and
> let this app own port 22, or (b) run this app on another port and forward.
> For `ssh chinmay.dev` to work with no explicit port, the app must own 22.

### Publishing the fingerprint over HTTPS

Add to your portfolio website a short section such as:

```
Connect over SSH
───────────────
$ ssh chinmay.dev
Host key (SHA256):  <paste output of: ssh-keygen -lf data/host_key.pub>
```

Visitors can then confirm the fingerprint matches the one their SSH client
reports before trusting it.


## Operations

- **Health check:** `curl -s http://127.0.0.1:8081/healthz` returns
  `{"status":"ok","active_sessions":N,"uptime_seconds":T}`. Wire it to your
  uptime monitor or the container/systemd healthcheck.
- **Logs:** structured `slog` to stdout. Each connection and disconnect is
  logged with user + source address + duration. No credentials, command
  lines, or profile contents are logged. Use `LOG_FORMAT=json` for
  machine-friendly output.
- **Updating data:** edit `data/profile.json` (and deploy/commit it). New
  sessions reflect the change immediately; nothing is rebuilt.
- **Rotating the host key:** back up `data/host_key*`, delete it, restart,
  then republish the new fingerprint. Visitors will be prompted to re-trust.
  Do this rarely and only deliberately.
- **Backups:** the only state is `data/` (host key + `profile.json`).
  Back up that directory.

## Testing

- **Unit tests** cover profile parsing + sanitization, data sources
  (file/HTTP/fallback/caching), and terminal navigation/scrolling/wrapping:
  `go test ./internal/...`
- **Integration tests** spin up a real SSH server on a random port and
  connect with a real SSH client to prove guest access works, that the UI
  renders, and that `exec`, port-forwarding, subsystem and forwarding
  requests are all rejected: `go test ./tests/`
- Run everything with `go test ./...`.

## Troubleshooting

| Symptom | Check |
| ------- | ----- |
| `Connection refused` | Is the server running? Is the port mapped/open? `curl http://127.0.0.1:8081/healthz` |
| `Permission denied (publickey...)` | You're hitting a real OpenSSH on 22, not this app. Make sure this app owns port 22. |
| First-time "host key" warning | Expected. Verify the SHA256 against your HTTPS page, then trust. |
| "All visitor slots are busy" | `MAX_SESSIONS` reached. Wait a moment or raise the limit. |
| Blank / no colors | Client terminal has no colors; the app auto-detects the color profile and degrades gracefully. |
| Profile not updating | In HTTP mode the fetch is cached for `PROFILE_CACHE_TTL`; in file mode confirm you edited the deployed `data/profile.json`. |
| "Profile data is temporarily unavailable" | Both HTTP and local sources failed. Check `PROFILE_URL` / `PROFILE_FILE` and the logs. |

## Design notes

- **Read-only by construction:** the process has no shell to hand out and
  registers no channel handlers it doesn't need, so the SSH layer refuses
  the dangerous request types before any application code runs.
- **Data/UI separation:** the terminal package knows nothing about HTTP or
  files; it only consumes a parsed `*profile.Profile`. Swapping the data
  backend never touches the UI.
- **Graceful degradation:** a dead HTTP source falls back to the local
  file; a missing color profile falls back to plain text; an over-limit or
  non-interactive client gets a clear message instead of a crash.

