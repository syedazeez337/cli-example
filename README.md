# CLIXRay Demo CLI

A tiny, **showcase** CLI app demonstrating production-grade CLI UX patterns required by the Knative `func` and Harbor CLI mentorships:

- Clear command structure (`context`, `doctor`, `func`, `harbor`)
- High-quality help with runnable examples
- **Machine-readable output**: `--output json|table`
- **Non-interactive/CI** flags: `--no-input`, `--yes`, `--quiet`, `--no-color`
- **Exit-code taxonomy** for automation
- A `doctor` command with remediation-first messaging
- Config profiles (`context`) persisted to `~/.clixray/config.yaml`
- Shell completions: `clixray completion bash|zsh|fish|powershell`

> This is a *dummy* CLI — commands simulate behavior (no real cluster/Harbor calls). It’s designed to prove UX competence quickly.

## Quick start

```bash
git clone <this repo>
cd clixray-demo
go mod tidy
go run ./cmd/clixray --help
go run ./cmd/clixray doctor --output json
go run ./cmd/clixray context create prod --endpoint https://harbor.example --set-default
go run ./cmd/clixray context list --output table
go run ./cmd/clixray func status --output json
go run ./cmd/clixray harbor projects list --output table
```

## Exit codes (subset)
- 30: auth failure
- 31: permission denied
- 40: validation error (bad flags/inputs)
- 50: network error
- 90: unknown/internal

See `internal/exitcodes/exitcodes.go`.

## Notes
- Config file: `~/.clixray/config.yaml`
- Table output defaults when attached to a TTY; JSON when piped.

