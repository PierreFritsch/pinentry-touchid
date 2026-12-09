# Repository Guidelines

Local addition (2026-12-08): This file is new in this fork. It provides repository guidelines and the license and modification notice policy below.

## Build, Test, and Development Commands

Develop on macOS with cgo enabled and Xcode Command Line Tools installed. The module and CI target Go 1.16; releases target Intel and Apple Silicon.

- `go mod download`: fetch root module dependencies.
- `CGO_ENABLED=1 go build -o pinentry-touchid .`: build the local executable.
- `go test ./...`: run root module tests, matching CI.
- `(cd go-assuan && go test ./...)`: test the nested module separately; root tests do not enumerate it.
- `./pinentry-touchid -check`: verify the installed fallback pinentry configuration. Install GnuPG and `pinentry-mac` for local integration checks.
- The installed binary at `pinentry-touchid` is owned by `root:wheel` (mode `755`) to prevent tampering. Rebuild and re-protect after updating: `CGO_ENABLED=1 go build -o pinentry-touchid . && sudo chown root:wheel pinentry-touchid`.

## Coding Style & Naming Conventions

Preserve macOS/cgo build constraints and copyright headers. Keep Objective-C changes within the existing cgo bridge style. No dedicated lint configuration is checked in.

## Testing Guidelines

Root tests create and delete Keychain entries; use a dedicated test Keychain, as CI does. Reuse injected authentication and prompt functions to exercise success, cancellation, and fallback behavior. Add regression coverage for behavior changes.

## License & Modification Notices

This is a fork of an Apache 2.0 licensed project. Preserve all existing copyright, patent, trademark, attribution, and license notices. The commit workflow in [commands/commit.md](commands/commit.md) contains the per-commit checklist for maintaining NOTICE and file-level modification notices.

## AI Transparency

Every commit produced with AI assistance must include trailers recording AI involvement. This enables blast-radius assessment if a model version is later found to have a vulnerability or systematic failure mode.

Required trailers (omit `AI-assisted` entirely for commits with no AI involvement):

```
AI-assisted: true
AI-assistant: <tool>/<model-id>   # e.g. claude-code/claude-sonnet-4-6, codex/o3
AI-role: <role>
```

Roles:

| Role | When to use |
| --- | --- |
| `generation` | Model wrote the implementation from scratch |
| `refactoring` | Model restructured existing code without changing behavior |
| `test-writing` | Model wrote tests for existing code |
| `debugging` | Model identified and fixed a bug |
| `review` | Model reviewed a diff and suggested changes you applied |
| `documentation` | Model wrote comments, docstrings, READMEs, or inline docs |
| `assistance` | Model helped but the human wrote the code (suggestions, pair-style) |

Use the actual model ID you are running on at commit time — do not hardcode a version. If multiple roles apply, use the dominant one.

## Commit & Pull Request Guidelines

All coding agents must follow [the commit workflow](commands/commit.md) before committing. Configure this repository to use <PierreFritsch@users.noreply.github.com> and sign commits with GPG key 83EC4B38DC62477F221A6DB4874B362F5DBE7083. Verify the stored author and committer emails and the presence of a gpgsig header after every commit. These settings apply only to this repository; do not change global Git settings.

History mixes short imperative subjects with prefixes such as `feat:`, `docs:`, and `ci:`. Use a concise subject describing the change and keep commits focused. Pull requests should explain the problem, resulting behavior, relevant issues, and validation performed. For platform issues, include macOS version, architecture, and GPG version; attach screenshots when dialog behavior changes. Redact passphrases and sensitive identifiers from logs.
