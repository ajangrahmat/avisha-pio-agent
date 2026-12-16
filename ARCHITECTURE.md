# Architecture

## Product model
AViSha PIO Agent is a local-first, chat-oriented terminal environment specialized for PlatformIO and embedded development. It is not a general-purpose shell or a generic coding-agent clone.

Two execution paths:
1. **Local intelligence:** deterministic parsing and typed registered handlers for known operations; no LLM request.
2. **AI assistance:** provider-backed reasoning for coding, debugging, and explanation. AI cannot bypass local safety policy.

## System flow
```text
User input
  -> normalization and tokenization
  -> intent parser and ambiguity evaluator
  -> typed execution plan
  -> safety policy and argument validation
  -> registered handler
  -> process manager / PlatformIO adapter
  -> streamed output and structured result

Complex coding or diagnostic request
  -> project/context selector
  -> AI provider
  -> validated tool proposal or diff
  -> approval gate
  -> registered handler / controlled file writer
```

## Package boundaries
- cmd/avisha-pio-agent: entry point and command-line flags.
- internal/app: lifecycle and dependency wiring.
- internal/tui: Bubble Tea interface; no business logic.
- internal/intelligence: normalization, dictionaries, fuzzy matching, parser, planner.
- internal/executor: registry, policy, validation, process lifecycle.
- internal/platformio: PlatformIO-specific adapters and typed operations.
- internal/runtime: Python/PlatformIO detection and managed runtime.
- internal/project: project discovery and metadata parsing.
- internal/context: relevant-file selection, ignore rules, and context budgets.
- internal/ai: provider abstraction, API client, agent orchestration.
- internal/memory: SQLite persistence and migrations.
- internal/config: configuration and secret references.
- internal/diagnostics: doctor, error analysis, and environment checks.

## Dependency direction
UI depends on application interfaces. Intelligence produces typed plans and does not execute processes. Executor depends on handler interfaces and policy. PlatformIO adapters implement handler interfaces. AI can propose actions but must call the same planner/registry/policy path. Lower-level packages must not import the TUI.

## Intent model
Natural language is converted to typed intent data, never directly to shell text. Matching order: exact phrase, registered alias, bounded fuzzy suggestion, contextual evaluation, then clarification/AI fallback.

Examples:
| Input | Intent |
|---|---|
| build / compile / bikin firmware | platformio.build |
| upload / flash / unggah | platformio.upload |
| monitor / serial monitor | platformio.monitor |
| devices / lihat port | platformio.devices |
| kenapa upload gagal? | diagnostic request |

Fuzzy similarity alone must never authorize an action. Validate environment, arguments, risk, target, and prerequisites.

## Multi-step planning
Represent each step with action ID, validated arguments, dependency IDs, and policy decision. Execute in order. A dependent step runs only when prerequisites succeed. For example, upload then monitor must be two distinct steps; do not assume multiple PlatformIO targets can safely be combined into one invocation.

## Execution safety
- Only registered actions can execute.
- Use executable plus argument arrays; avoid shell invocation and interpolation.
- Validate paths, ports, environments, baud rates, and flags.
- Clarify ambiguous upload target before flashing.
- Require explicit scoped approval for destructive changes and file writes.
- Stream output, preserve exit codes, and support cancellation/timeouts.
- Redact credentials from output and logs.

## Context and AI efficiency
- AI is optional for deterministic commands.
- Inspect project metadata before source files.
- Scan incrementally and cache content hashes.
- Exclude secrets, ignored files, generated output, and oversized files by default.
- Select files by task relevance and dependency relationships.
- Enforce explicit context budgets and report measured versus estimated usage.

## Persistence
SQLite stores conversation metadata, project preferences, cache metadata, and usage records. Use migrations and transactions. Secrets must be stored through an OS-appropriate secure mechanism, not plaintext SQLite.

## Terminal UI
Bubble Tea is the planned TUI framework. Keep its model/update/view loop responsive by running process and provider work asynchronously and returning events to the UI. Do not write debug logs to the interactive terminal output.

## Platform support
- First: Windows 10/11 x86_64.
- Next: Linux x86_64.
- Later: macOS.

## Current implementation status
The repository currently contains a minimal Go entry point and project documentation. The interactive TUI, parser, executor, project scanner, AI integration, and PlatformIO handlers are not implemented.