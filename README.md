# AViSha PIO Agent

**AI-powered PlatformIO development environment, built with Go.**

AViSha PIO Agent is an interactive terminal environment for embedded development. It combines local command intelligence with optional AI assistance so routine PlatformIO operations do not need an LLM request.

> Developed by [AViSha](https://avisha.id). This is an independent project and is not affiliated with or endorsed by PlatformIO.

## Project goals

- Interactive chat-style terminal experience.
- Understand Indonesian and English commands, including mixed-language input and common typos.
- Execute known PlatformIO operations locally with zero AI API tokens.
- Use AI on demand for code generation, editing, debugging, and explanations.
- Minimize context and token usage by selecting only relevant project files.
- Support AViSha AI by default while remaining compatible with OpenAI-compatible providers.
- Make embedded workflows safer through an allowlisted command registry and explicit approval for risky actions.

## Planned capabilities

- PlatformIO project and board detection.
- Build, upload, clean, test, device listing, and serial monitor workflows.
- Multi-intent parsing and ordered command execution.
- Project scanning, dependency awareness, and incremental context caching.
- AI-assisted code changes with reviewable diffs.
- Embedded diagnostics for build errors, GPIO usage, memory, and serial output.
- Environment setup and diagnostics for Windows first, followed by Linux.

## Status

**Early development — foundation scaffold created.** The interactive terminal, local intent engine, and PlatformIO handlers are not implemented yet. Interfaces and implementation details may change.

See [PLAN.md](PLAN.md) for milestones and [ARCHITECTURE.md](ARCHITECTURE.md) for the initial design.

## Initial development environment

- Go 1.23 or newer
- PlatformIO Core, installed in an isolated Python environment for the eventual runtime
- Git
- Windows 10/11 for the first release; Linux is planned

The Go application is intended to ship as a standalone executable. End users should not need to install the Go toolchain.

## Build

```bash
go build ./...
```

Run the initial version command:

```bash
go run ./cmd/avisha-pio-agent version
```

## Safety principles

- Never pass arbitrary model-generated shell commands directly to an operating-system shell.
- Route local actions through registered handlers with validated arguments.
- Ask for confirmation before destructive or otherwise high-impact operations.
- Do not modify project files without showing proposed changes and obtaining approval.
- Do not silently replace or remove existing Python, PlatformIO, or system tools.

## License

License has not been selected yet. Until a license is added, all rights are reserved by the copyright holder.