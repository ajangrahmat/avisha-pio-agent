# Development Roadmap

A checked item means code has been added to the repository. It does not mean the feature has passed runtime verification on every supported platform.

## Phase 0 — Foundation and engineering
- [x] Create repository and Go module.
- [x] Document product goals and safety principles.
- [x] Add technical specification and contribution guide.
- [x] Add Windows/Linux CI workflow.
- [ ] Confirm CI has passed on Windows and Linux.
- [ ] Select and document project license.
- [ ] Add release conventions.

## Phase 1 — Interactive terminal and local intelligence prototype
- [x] Basic interactive terminal REPL.
- [x] Input normalization.
- [x] Indonesian/English aliases and common typo variants.
- [x] Typed intent plan for supported actions.
- [x] Sequential multi-step parsing.
- [x] Fixed PlatformIO action set: build, upload, clean, devices, test, monitor.
- [x] Upload confirmation.
- [x] Stop subsequent steps when a step fails.
- [x] Initial parser unit tests.
- [ ] Full Bubble Tea interface, scrollback, and command history.
- [ ] Rich argument parsing for environment, port, and baud rate.
- [ ] Explicit port discovery and selection before upload when needed.
- [ ] In-app cancellation and process lifecycle controls.
- [ ] Executor tests using fake handlers and PlatformIO integration tests.

## Phase 2 — Project understanding and runtime
- [ ] Project root and platformio.ini inspection.
- [ ] Board/framework/environment/dependency detection.
- [ ] Incremental file scanner with ignore rules and hash cache.
- [ ] Windows PlatformIO runtime doctor.
- [ ] Detect existing Python, Git, and PlatformIO installations.
- [ ] Optional isolated Python virtual environment installation.
- [ ] Runtime diagnostics and repair only with explicit approval.

## Phase 3 — AI coding agent
- [x] Initial OpenAI-compatible chat-completions client.
- [x] Environment-variable configuration for endpoint, key, and model.
- [ ] Provider-specific compatibility tests and robust error handling.
- [ ] Task-aware context selection and context budgets.
- [ ] Code explanation, generation, and debugging with project context.
- [ ] Validated tool-call interface through local registry.
- [ ] Diff preview, approval, apply, and rollback strategy.
- [ ] Token, cost, latency, and cache usage reporting.

## Phase 4 — Embedded intelligence
- [ ] Build/upload error diagnosis.
- [ ] Serial monitor analysis.
- [ ] GPIO and peripheral usage inspection.
- [ ] RAM/Flash usage insights.
- [ ] Dependency and library compatibility checks.
- [ ] Hardware-aware suggestions for ESP32, ESP32-S3, ESP8266, STM32, and additional boards.

## Phase 5 — Distribution and release
- [ ] Windows standalone packaging and installer.
- [ ] Signed/checksummed release artifacts where feasible.
- [ ] Upgrade, rollback, and diagnostic logs.
- [ ] Linux packaging.
- [ ] Release documentation and support policy.

## Non-negotiable constraints
- No arbitrary shell execution from user or model text.
- Deterministic local commands work independently of AI availability.
- Never silently overwrite project files or modify global Python/pip installations.
- Validate executable paths and arguments; do not interpolate user text into shell commands.
- Treat provider output and project files as untrusted input.
- Keep hardware integration tests opt-in and separate from unit tests.
- Clearly distinguish implemented, tested, and planned capabilities.
