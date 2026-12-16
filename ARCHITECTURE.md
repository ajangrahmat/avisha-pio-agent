# Initial Architecture

## Product model

AViSha PIO Agent is a chat-oriented terminal application specialized for PlatformIO and embedded development. It is not intended to be a general-purpose shell or a generic coding-agent clone.

The application has two execution paths:

1. **Local intelligence:** deterministic parsing and registered handlers for known development commands. These actions do not call an LLM.
2. **AI assistance:** provider-backed reasoning for coding, debugging, explanation, and requests that cannot be safely resolved by local rules.

## High-level flow

```text
User input
   |
   v
Normalization and language-aware tokenization
   |
   v
Intent detection and confidence evaluation
   |
   +---- Known and safe intent ----> Validated command registry
   |                                      |
   |                                      v
   |                               PlatformIO adapter
   |
   +---- Complex or ambiguous ----> Clarification / AI router
                                          |
                                          v
                                   Project context selector
                                          |
                                          v
                                   AI provider interface
```

## Proposed package boundaries

- `cmd/avisha-pio-agent`: application entry point.
- `internal/tui`: interactive terminal presentation and input.
- `internal/intelligence`: normalization, dictionaries, fuzzy matching, and intent parsing.
- `internal/executor`: command registry, argument validation, process execution, cancellation, and safety policy.
- `internal/platformio`: PlatformIO-specific operations.
- `internal/project`: project scanning and board/framework detection.
- `internal/context`: relevant-file selection and context budgeting.
- `internal/ai`: provider abstraction, API client, and agent orchestration.
- `internal/memory`: local history and project metadata persistence.
- `internal/config`: configuration loading and validation.

## Local command interpretation

Matching order:

1. Exact command and phrase matches.
2. Registered aliases and synonyms.
3. Typo-tolerant matching.
4. Contextual intent evaluation.
5. Clarification or AI fallback when confidence is insufficient.

Fuzzy similarity alone must never authorize a high-impact operation. Safety classification, argument validation, target selection, and ambiguity checks are also required.

Examples:

| User input | Intended local action |
|---|---|
| `build`, `compile`, `bikin firmware` | PlatformIO build |
| `upload`, `flash`, `unggah` | Upload firmware |
| `monitor`, `serial monitor` | Open serial monitor |
| `devices`, `lihat port` | List connected devices |
| `clean`, `bersihkan build` | Clean build artifacts |

A question such as “why did my upload fail?” is a diagnostic request, not an instruction to upload again.

## Execution safety

- Only registered actions can be invoked by the local executor.
- Each action owns its argument schema and validation.
- No arbitrary command string is accepted from model output.
- Destructive actions and ambiguous upload targets require confirmation.
- Multi-step requests execute as an ordered plan; later steps run only when their prerequisites succeed.
- Child processes should expose output, exit status, cancellation, and timeouts.

## AI and context efficiency

- AI is optional for deterministic local commands.
- Scan projects incrementally and cache file metadata/hashes.
- Select relevant files instead of sending the entire workspace.
- Apply explicit context budgets.
- Show token usage and request statistics when provider data is available.
- Present proposed edits as diffs and require approval before writing.

## PlatformIO integration

The initial target is PlatformIO Core invoked through a managed runtime. The exact installation and process strategy will be validated during implementation. The application should detect existing installations before proposing any setup and must not silently replace them.

## Platform support

- First target: Windows 10/11.
- Next target: Linux.
- macOS: future consideration.

## Decisions still open

- Terminal UI details and keyboard interaction.
- Minimum supported Go version.
- Configuration format and secret storage.
- SQLite schema and migration strategy.
- Exact PlatformIO monitor lifecycle and port selection behavior.
- License and contribution policy.