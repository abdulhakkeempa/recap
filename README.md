<img width="700" height="300" alt="image" src="https://github.com/user-attachments/assets/0dab2969-c370-43c8-9e32-9a574c617d28" />


# recap

> Record terminal sessions. Export them as documentation.

---



## The problem

You fix a tricky deployment, debug a production incident, or walk through an onboarding setup — and an hour later, all that context lives only in your head or a scattered Slack thread. There's no easy way to capture *what you ran*, *in what order*, and *why*.

## How it works

recap hooks into your shell (zsh or bash) and silently records every command you run during a session. When you're done, you export the session as Markdown, HTML, or plain text — a clean, structured document of exactly what happened.

No PTY wrapper. No background daemon. Just a shell hook and an append-only log.

---

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/abdulhakkeempa/recap/main/install.sh | sh
```

Or with Go:

```sh
go install github.com/abdulhakkeempa/recap/cmd/recap@latest
```

Then add shell integration to your `~/.zshrc`:

```sh
eval "$(recap init zsh)"
```

Or for bash (`~/.bashrc`):

```sh
source <(recap init bash)
```

---

## Usage

```sh
# Start recording a session
recap start prod-deploy

# ... do your work, every command is captured automatically ...

# Add a note inline
recap note "had to scale replicas to 0 first"

# Stop recording
recap stop

# Export to Markdown (or html, txt)
recap export prod-deploy --format markdown
```

---

## Example output

Given a session like this:

```
$ kubectl apply -f deploy.yaml
deployment.apps/api configured

$ kubectl rollout status deployment/api
deployment "api" successfully rolled out
```

The Markdown export looks like:

```markdown
# prod-deploy

**Started:** 2025-01-15 09:00:00 UTC
**Stopped:** 2025-01-15 09:10:00 UTC
**Duration:** 10m 0s
**Shell:** zsh
**Working directory:** /app

---

> 📝 Had to scale replicas to 0 first

### `kubectl apply -f deploy.yaml`

_`09:01:00` — exit `0` — 312ms_

```
deployment.apps/api configured
```

### `kubectl rollout status deployment/api`

_`09:03:00` — exit `0` — 4210ms_

```
deployment "api" successfully rolled out
```
```

---

## Commands

| Command | Description |
|---|---|
| `recap start <project>` | Start a new recording session |
| `recap stop` | Stop the active session |
| `recap note "<message>"` | Attach a note to the session |
| `recap export [project]` | Export session to a document |
| `recap init zsh\|bash` | Print shell integration hooks |

`recap note` supports `--before` and `--after` flags to control where the note appears relative to commands in the export.

---

## Data

Everything is stored locally in `~/.recap/`. Nothing leaves your machine.

```
~/.recap/
├── sessions/<project>/
│   ├── session.json
│   └── events.jsonl
└── exports/
    └── prod-deploy-2025-01-15.md
```

---

## License

MIT
