# AViSha PIO Agent

**AI-powered PlatformIO development environment, built with Go.**

AViSha PIO Agent is a local-first, chat-oriented terminal environment for PlatformIO and embedded development. It combines deterministic local command intelligence with optional AI assistance, so routine development operations do not need an LLM request.

> Developed by [AViSha](https://avisha.id). This is an independent project and is not affiliated with or endorsed by PlatformIO.

## Product principles
- Chat-first interaction: describe the task naturally instead of memorizing command syntax.
- Local-first: known PlatformIO commands work without an AI provider.
- Token-efficient: send only task-relevant project context to AI.
- Safe by design: typed action registry, validated arguments, explicit approval for risky operations.
- Provider-neutral: AViSha is the default provider, with support planned for OpenAI-compatible endpoints.
- Embedded-aware: understand boards, frameworks, dependencies, serial devices, and firmware diagnostics.

## Planned capabilities
- Indonesian, English, mixed-language, and typo-tolerant command understanding.
- Multi-step plans such as upload followed by serial monitor.
- Build, upload, clean, test, device listing, and serial monitor.
- Incremental project scanning and context selection.
- AI code explanation, generation, debugging, and reviewable diffs.
- Embedded diagnostics for build errors, GPIO, RAM/Flash, dependencies, and serial output.
- Environment doctor and isolated PlatformIO runtime management.

## Current status

**Early development — documentation and foundation scaffold only.** The interactive terminal, local intent engine, executor, AI integration, and PlatformIO handlers are not implemented yet. The MVP is not ready for daily use.

See [PLAN.md](PLAN.md), [ARCHITECTURE.md](ARCHITECTURE.md), and [docs/TECHNICAL_SPEC.md](docs/TECHNICAL_SPEC.md) for the implementation contract.

## Initial development environment
- Go version declared in go.mod.
- Git.
- PlatformIO Core for integration testing; the future application will detect or manage an isolated installation.
- Windows 10/11 is the first target; Linux follows.

## Build scaffold
```bash
go build ./...
go run ./cmd/avisha-pio-agent version
```

## Engineering checks
```bash
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

GitHub Actions runs formatting, vet, tests, and build on Windows and Linux.

## Safety
- Never execute arbitrary model-generated shell commands.
- Route local operations through registered handlers with validated arguments.
- Clarify ambiguous upload targets and require approval for destructive changes.
- Show proposed file changes as diffs and obtain approval before writing.
- Do not silently replace or remove existing Python, PlatformIO, or system tools.
- Keep API secrets out of source, project files, history, and logs.

## Contributing
See [CONTRIBUTING.md](CONTRIBUTING.md).

## License
License has not been selected yet. Until a license is added, all rights are reserved by the copyright holder.