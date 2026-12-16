# Contributing

Thanks for your interest in AViSha PIO Agent.

## Before contributing
- Read ARCHITECTURE.md and docs/TECHNICAL_SPEC.md.
- Keep deterministic PlatformIO actions independent of AI availability.
- Do not add unrestricted shell execution or let model output bypass the command registry.
- Do not silently overwrite project files or existing Python/PlatformIO installations.

## Development checks
Use the Go version declared in go.mod. Before submitting changes:
```bash
gofmt -w .
go vet ./...
go test ./...
go build ./...
```

## Pull requests
- Keep changes focused and explain user-visible behavior.
- Add tests for parser rules, safety decisions, and execution.
- Include Windows considerations for process handling and serial ports.
- Update docs when architecture, configuration, or behavior changes.
- Never commit API keys, credentials, private project files, or logs containing secrets.

The repository is under early development. Interfaces may change and planned features are not necessarily implemented.