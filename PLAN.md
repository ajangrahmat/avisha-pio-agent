# Development Roadmap

This roadmap records intended work. A checked item means completed and verified, not merely designed.

## Phase 0 — Foundation and engineering
- [x] Create repository and Go module.
- [x] Document product goals and initial safety principles.
- [x] Add technical specification and contribution guide.
- [x] Add Windows/Linux CI for formatting, vet, tests, and build.
- [ ] Select and document project license.
- [ ] Add baseline unit tests and release conventions.

## Phase 1 — Interactive terminal and local intelligence MVP
- [ ] Bubble Tea chat interface with responsive input/output and history view.
- [ ] Input normalization and tokenization.
- [ ] Indonesian/English dictionaries, aliases, and mixed-language phrases.
- [ ] Bounded typo-tolerant matching and ambiguity handling.
- [ ] Typed intent and execution-plan model.
- [ ] Risk policy and allowlisted command registry.
- [ ] Process manager: streaming output, cancellation, timeout, exit status.
- [ ] PlatformIO handlers: build, upload, clean, devices, test, monitor.
- [ ] Sequential multi-step execution with dependency checks.
- [ ] Parser and executor tests using fake handlers.

**Acceptance:** local commands work with AI disabled; uncertain commands clarify; upload target ambiguity is resolved before flashing; dependent steps stop after failure; processes can be cancelled.

## Phase 2 — Project understanding and runtime
- [ ] Project root and platformio.ini discovery.
- [ ] Board/framework/environment/dependency inspection.
- [ ] Incremental file scanner with ignore rules and hash cache.
- [ ] Windows PlatformIO runtime doctor.
- [ ] Detect existing Python, Git, and PlatformIO installations.
- [ ] Optional isolated Python virtual environment installation.
- [ ] Runtime diagnostics and repair only with explicit approval.

## Phase 3 — AI coding agent
- [ ] OpenAI-compatible provider interface and AViSha defaults.
- [ ] Secure configuration and secret handling.
- [ ] Task-aware context selection and context budgets.
- [ ] Code explanation, generation, and debugging.
- [ ] Tool-call validation through local registry.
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

## Non-negotiable engineering constraints
- No arbitrary shell execution from user or model text.
- Keep deterministic local interpretation independent of AI availability.
- Never silently overwrite user files or modify global Python/pip installations.
- Validate executable paths and arguments; do not interpolate user text into shell commands.
- Treat provider output and project files as untrusted input.
- Keep hardware integration tests opt-in and separate from unit tests.
- Document implemented versus planned capabilities honestly.