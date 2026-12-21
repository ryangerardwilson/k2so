## ADDED Requirements

### Requirement: k2so injects bounded l337 memory index at session start

When `l337` is installed and `K2SO_NO_MEMORY` is not `"1"`, `k2so` SHALL run `l337 index --cwd <dir>` against the operator's local `l337` mirror (`<home>/.local/share/l337`) with a bounded timeout and append any non-empty output to the startup prompt passed through `PromptArgs` for both confined and super sessions. When `l337` is missing, returns empty output, or fails, `k2so` SHALL pass the base startup prompt unchanged.

#### Scenario: Non-empty l337 index is appended to startup prompt

- **GIVEN** `l337` is present in `<home>/.local/bin/l337` and returns a Markdown memory index for `<dir>`
- **WHEN** `promptWithMemory(base, dir)` runs
- **THEN** the returned prompt MUST start with `base`
- **AND** MUST include the `l337` memory index

#### Scenario: K2SO_NO_MEMORY=1 disables injection

- **GIVEN** `K2SO_NO_MEMORY=1` is set
- **WHEN** `promptWithMemory(base, dir)` runs
- **THEN** it MUST return `base` unchanged without invoking `l337`
