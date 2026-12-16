# Technical Specification

## Product boundary
AViSha PIO Agent is a local-first, chat-oriented development environment for PlatformIO and embedded projects. It is independent and is not affiliated with PlatformIO. It is not a general-purpose shell.

## Supported operating model
- Initial release: Windows 10/11 x86_64; Linux x86_64 next; macOS later.
- Go application ships as a standalone executable.
- PlatformIO Core uses a detected installation or an app-managed Python virtual environment.
- Existing user installations must be detected and preserved.

## Core subsystems

### Terminal interface
Use Bubble Tea for a stateful terminal chat interface. Keep UI state separate from intent parsing and process execution. Long-running work must not block rendering or input.

### Local intelligence
Pipeline: normalize Unicode/whitespace/punctuation; tokenize; match exact phrases; match registered aliases; apply bounded typo-tolerant matching; parse typed intents; evaluate confidence, required arguments, context, and risk; clarify when ambiguous.
Fuzzy matching is suggestion only, never authorization. Low-confidence matches must not trigger actions.

### Command registry and policy
Each registered action declares a stable ID, typed arguments, validation, risk level, confirmation policy, preconditions, postconditions, timeout, cancellation, and result format. Only registered handlers execute. Never pass model-generated command strings to a shell. Invoke PlatformIO as an executable plus validated argument array without shell interpolation.

### Process manager
- Stream stdout and stderr to the UI while preserving exit status.
- Support cancellation, bounded timeouts, and process-tree termination where supported.
- Redact secrets from logs.
- Keep serial monitor lifecycle independent from short-lived build/upload processes.

### Project and context engine
- Discover project root and platformio.ini; parse environments, board, framework, monitor settings, and dependencies.
- Respect ignore rules; exclude generated/vendor directories by default.
- Cache metadata and content hashes; invalidate incrementally.
- Enforce per-file and total context budgets.
- Exclude secrets, private keys, tokens, and ignored files from AI context by default.
- Make selected context inspectable before sending when practical.

### AI provider and agent
- Provider-neutral OpenAI-compatible HTTP interface; AViSha is default, not mandatory.
- Keep API keys out of source, project files, command history, and logs.
- Apply request timeouts and bounded retries; never blindly retry non-idempotent actions.
- Treat provider output as untrusted. Local registry validates every proposed tool action.
- Show edits as diffs and require explicit approval before writing.

### Persistence and observability
SQLite stores conversation metadata, project preferences, cache metadata, and usage records. Use migrations and transactions. Allow clearing local history/cache. Never store API secrets in plaintext. Distinguish provider-reported token usage from estimates.

## Intent and execution model
An intent is typed data, not a command string. A plan contains ordered steps, validated arguments, dependencies, and policy decisions.
- upload lalu buka serial monitor => upload, then monitor only if upload succeeds.
- clean lalu build => clean, then build only if clean succeeds.
- kenapa upload gagal? => diagnostic request, not a new upload command.
Show plans before execution when ambiguous, risky, or multi-step. Stop dependent steps when prerequisites fail.

## Initial action registry
| Action ID | Purpose | Initial policy |
|---|---|---|
| platformio.build | Compile selected environment | Validate environment |
| platformio.upload | Flash firmware | Clarify ambiguous target/port |
| platformio.clean | Remove generated build artifacts | Explain scope; confirm unclear scope |
| platformio.devices | List serial devices | Read-only |
| platformio.monitor | Open serial monitor | Validate port/baud; cancellable |
| platformio.test | Run tests | Validate environment |
| project.inspect | Inspect project metadata | Read-only |
| project.doctor | Diagnose toolchain | Read-only unless repair approved |

Do not expose arbitrary run/exec/shell actions.

## Safety levels
- Read-only: inspect files, list devices, show configuration.
- Reversible local: build, test, create cache.
- Device-impacting: upload/flash; require clear target selection.
- Destructive: remove files, reset configuration, overwrite files; require explicit scoped confirmation.
- External side effect: provider/network requests; disclose context sent.
Never infer consent to destructive changes from vague natural language.

## Performance and token efficiency
- Known local commands work with AI disabled and consume zero provider tokens.
- Use project metadata before reading source files.
- Select relevant files by task and dependency graph; cache stable analysis by hashes.
- Apply configurable context budgets.
- Report usage as estimated unless provider usage is returned.

## Quality gates
Every subsystem needs unit tests. Parser tests cover Indonesian, English, mixed language, typos, ambiguity, and diagnostic-vs-command distinctions. Executor tests use fake handlers and do not require hardware. Hardware integration tests are opt-in.
Required checks: gofmt, go vet ./..., go test ./..., go build ./....

## MVP definition of done
1. Interactive terminal session works.
2. Deterministic local commands run without AI requests.
3. Build, upload, clean, devices, test, and monitor work with PlatformIO.
4. Multi-step plans run in order and stop on failed prerequisites.
5. Ambiguous upload targets are clarified.
6. Processes stream output and can be cancelled.
7. Parser, policy, planner, and executor have tests.
8. Windows CI passes and reproducible build steps are documented.
9. README distinguishes implemented features from planned features.