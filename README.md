# AViSha PIO Agent

**AI-powered PlatformIO development environment, built with Go.**

AViSha PIO Agent is a local-first, chat-oriented terminal environment for PlatformIO and embedded development. It combines deterministic local command intelligence with optional AI assistance, so routine development operations do not need an LLM request.

> Developed by [AViSha](https://avisha.id). This is an independent project and is not affiliated with or endorsed by PlatformIO.

## Current implementation

**Prototype v0.2.0-dev.** The repository now includes:
- Interactive terminal REPL with project-directory switching.
- Local Indonesian/English command aliases and typo-tolerant matching.
- Multi-step local command plans.
- PlatformIO handlers for build, upload, clean, devices, test, and serial monitor.
- Upload confirmation and sequential execution that stops after a failed step.
- OpenAI-compatible chat-completions fallback for unrecognized/diagnostic requests.
- Parser unit tests.

This is an early prototype, not a production-ready release. The terminal UI is currently a simple standard-library REPL, not yet a full Bubble Tea interface. AI currently provides text assistance only; it cannot edit files or execute tools.

## Quick start

Requirements:
- Go 1.23 or newer to build from source.
- PlatformIO Core available as `pio` on PATH for PlatformIO actions.

Build:

```bash
go test ./...
go build -o avisha-pio-agent ./cmd/avisha-pio-agent
```

On Windows PowerShell:

```powershell
go test ./...
go build -o avisha-pio-agent.exe ./cmd/avisha-pio-agent
.\avisha-pio-agent.exe
```

## Local commands

The following commands are interpreted locally and do not call an AI provider:

| Input examples | Action |
|---|---|
| `build`, `compile`, `bikin firmware`, `buld` | Build |
| `upload`, `flash`, `unggah firmware`, `uplod` | Upload (asks confirmation) |
| `clean`, `bersihkan build` | Clean build artifacts |
| `devices`, `lihat port` | List serial devices |
| `test`, `jalankan test` | Run PlatformIO tests |
| `monitor`, `buka serial monitor`, `monitr` | Open serial monitor |
| `upload lalu buka serial monitor` | Upload, then monitor if upload succeeds |

Application commands: `/help`, `/pwd`, `/cd <folder>`, `/version`, and `/exit`.

Run the application from a PlatformIO project directory, or use `/cd` to switch directories. The PlatformIO executable can be overridden with `AVISHA_PIO_EXECUTABLE`.

## Optional AI configuration

The AI fallback uses an OpenAI-compatible `/chat/completions` endpoint. Set these environment variables:

PowerShell:

```powershell
$env:AVISHA_AI_BASE_URL = "https://your-provider.example/v1"
$env:AVISHA_AI_API_KEY = "your-api-key"
$env:AVISHA_AI_MODEL = "your-model"
.\avisha-pio-agent.exe
```

Linux/macOS:

```bash
export AVISHA_AI_BASE_URL="https://your-provider.example/v1"
export AVISHA_AI_API_KEY="your-api-key"
export AVISHA_AI_MODEL="your-model"
./avisha-pio-agent
```

Do not commit API keys or paste them into project files. The current AI integration sends the user's prompt to the configured provider and returns text. It does not send a project scan, call local tools, or modify files.

## Safety and current limitations

- Local actions are selected from a fixed action set; arbitrary shell commands are not exposed.
- Upload always asks for confirmation.
- Multi-step execution stops if an earlier step fails.
- AI output is displayed as text and is never executed.
- The current prototype does not yet provide interactive port selection, a full TUI, project-aware context selection, AI file editing, or a dedicated in-app cancellation control.
- PlatformIO must already be installed; automatic runtime installation is not implemented.

## Development checks

```bash
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

GitHub Actions is configured to run formatting, vet, tests, and build on Windows and Linux.

## Project documentation

- [Development roadmap](PLAN.md)
- [Architecture](ARCHITECTURE.md)
- [Technical specification](docs/TECHNICAL_SPEC.md)
- [Contributing](CONTRIBUTING.md)

## License

License has not been selected yet. Until a license is added, all rights are reserved by the copyright holder.
