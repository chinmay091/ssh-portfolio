# ssh-portfolio

My portfolio, served over SSH. No account, password or key needed.

```text
$ ssh <host>

CHINMAY SHINDE
Backend Software Engineer · Mumbai, India · Open to work

  about             Who I am, education, activities, hobbies
  projects [name]   What I've built, with measured results
  experience        Where I've worked
  skills            Languages, databases, cloud, tools
  resume            All of it on one page
  contact           Email, LinkedIn, GitHub
  help              This list
  exit              Leave (or Ctrl+D)

visitor@chinmay:~$
```

Every command also works without the prompt, as plain text you can pipe:

```bash
ssh <host> projects viaggio
ssh <host> resume | less
```

Tab completes, the up arrow recalls, Ctrl+L clears, and short forms such as `exp` work.

## Run it locally

Needs Go 1.26 (an older Go 1.21+ downloads it by itself).

```bash
go run ./cmd/server
ssh -p 2222 localhost
go test ./...
```

## Change the content

Everything visitors see is in [`data/profile.json`](data/profile.json). Edit it and save: the next
visitor gets the new version, with no rebuild or restart.

To add a job or a project, copy the block of an existing one, paste it at the top of its list and
change the words. No code or test needs to change. The tests check this file and name any entry that
has a gap, a double `slug` or a line too wide for the terminal. The website reads the same file: its
README says how to publish it there right away.

| Field | Effect |
| --- | --- |
| `meta.ssh_host` | The host name shown in `help`. Set it once the server has a domain |
| `profile.resume` | Path of the resume PDF below `meta.site_url`. While empty, no PDF link is shown |
| `projects[].slug` | What visitors type to open the project: lowercase, words joined by `-` |
| `projects[].metrics` | Results. The first one also appears in `resume` |
| `hobbies[].url` | Optional link, e.g. to trek photos. Shown below the hobbies in `about` |
| `projects[].live_url`, `education[].cgpa` | Optional, shown when present |

## How it works

```text
ssh client → Wish (Go SSH server) → session handler → command table → text
                                         │
                                         └ data/profile.json, or PROFILE_URL with the file as fallback
```

| Path | Contents |
| --- | --- |
| `cmd/server` | Startup and graceful shutdown |
| `internal/sshserver` | SSH server, session limit, prompt or single command |
| `internal/terminal` | The commands, their pages and the prompt |
| `internal/profile` | Loading, checking and sanitizing the JSON |
| `internal/config`, `health`, `logging` | Environment settings, `/healthz`, logs |
| `tests` | Tests that connect with a real SSH client |

To add a command, write its page function in `internal/terminal/pages.go` and add one line to the
table in `commands.go`. Help and Tab completion follow from the table.

## Security

The server is open to everyone, so there is nothing behind it to reach:

- **No shell.** Input is only compared with the command table and the project names. Anything else,
  such as `ssh <host> id`, gets exit status 127. No process is ever started.
- **No files or tunnels.** SFTP, SCP, port forwarding and agent forwarding are refused.
- **No escape sequences** from the profile data or from a visitor's input are printed back.
- **Limits** on concurrent sessions, idle time and total time (see [`.env.example`](.env.example)).
- **Logs** hold the user name, address and duration of a session, not what was typed.

## Deploy

Every push to `main` is tested and published as `ghcr.io/chinmay091/ssh-portfolio:latest` by
[CI](.github/workflows/ci.yml), and rebuilt weekly for security fixes. Two free ways to run it:

| | Railway | Oracle Cloud |
| --- | --- | --- |
| Card needed at sign-up | No | Yes |
| Address | `ssh -p <port> <host>` | `ssh <host>` |

### Railway

Create a service from the image above, and set:

| Setting | Value |
| --- | --- |
| Region | The closest one, before adding the volume |
| Volume | Mounted at `/app/keys`, so the host key survives updates |
| TCP proxy | Port `2222`. Railway answers with the public host and port |
| Source → Auto updates | Any time |

| Variable | Value | Why |
| --- | --- | --- |
| `SSH_PORT` | `2222` | The port behind the TCP proxy |
| `RAILWAY_RUN_UID` | `0` | Railway's volumes are only writable by root |
| `PROFILE_URL` | `https://raw.githubusercontent.com/chinmay091/ssh-portfolio/main/data/profile.json` | Content follows `main` without a restart |
| `PROFILE_REFRESH` | `4m` | On the free plan, a service that is quiet for 5 minutes is suspended and drops its next visitor |

A new account starts with a 30-day trial. When it ends, the service stops once: choose the Free plan
on Railway's Plans page and redeploy.

### Oracle Cloud

[`deployments/cloud-init.yaml`](deployments/cloud-init.yaml) turns a new Ubuntu server into the
portfolio without logging in. It is written for Oracle Cloud's Always Free tier, but works with any
provider that accepts cloud-init user data.

In the Oracle console, choose **Compute → Instances → Create instance**, and set:

| Setting | Value |
| --- | --- |
| Image | Ubuntu 24.04 |
| Shape | Ampere, `VM.Standard.A1.Flex`, 1 OCPU and **1 GB** memory |
| Network | A public subnet, with a public IPv4 address assigned |
| SSH keys | Generate a pair and save the private key somewhere safe |
| Advanced options → Management → cloud-init script | The contents of `deployments/cloud-init.yaml` |

`ssh <public IP>` works a few minutes later. Keep the memory at 1 GB: Oracle may take back servers
whose CPU, network and memory use are all below 20%, and on 1 GB Ubuntu itself should stay above that.

The server then needs no upkeep:

| What | How it stays current |
| --- | --- |
| Content | Read from `data/profile.json` on the `main` branch, a few minutes after a push |
| Program | The server fetches new images daily |
| Ubuntu | Daily security updates, with a reboot at 22:00 UTC when one is needed |
| Failures | Restarted when it stops or no longer answers its health check |

To log in to the server itself, open port 2200 in the subnet's security list, then
`ssh -p 2200 -i <private key> ubuntu@<public IP>`.

The host key lives on the server. A replacement server gets a new one, and returning visitors then
see a warning that the identity changed.

### With Docker instead

```bash
SSH_PORT=2222 docker compose up -d --build
```
