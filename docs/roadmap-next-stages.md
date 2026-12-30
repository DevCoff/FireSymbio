# FireSymbio · Next-Stages Design Proposal (No Implementation Yet)

[Português (Brasil)](roadmap-next-stages.pt-BR.md)

This lean proposal maps upcoming capabilities to **existing GitHub Issues** without creating duplicate tasks or expanding project scope. Nothing below is implemented in Stage 01D.

## 1. Global Installation & Clean Uninstall (`#20`, `#23`, `#72`, `#73`)

- Distribute a single static Go binary per OS/architecture (`windows/amd64`, `linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`) with published SHA-256 checksums (`#76`).
- User-scoped installation by default (no admin/root required): e.g., `%LOCALAPPDATA%\Programs\FireSymbio` on Windows, `~/.local/bin` on Linux/macOS.
- Clean uninstall removes only the binary and optional PATH entry, explicitly asking before touching user data (`~/.firesymbio`).

## 2. Automatic Project Identification by Folder (`#11`, `#26`, `#38`)

- Keep explicit `<id>` as the primary, unambiguous mode.
- Add optional resolution from the current working directory (`cwd`) by matching canonical `rootPath` (or nearest parent registered in `projects/*.json`), without writing any file inside the repository.
- If multiple IDs match or none match, fail cleanly and ask the user to pass `<id>` explicitly.

## 3. Short Terminal Alias with Conflict Checks (`#19`, `#20`, `#71`)

- Keep `firesymbio` as the canonical binary name.
- Any short alias must be **opt-in** and checked against existing commands on `PATH` before creation:
  - Avoid `fs` by default (common conflict with shell aliases, OpenAFS, Node/tooling scripts).
  - Evaluate low-conflict opt-in candidates (e.g., `fsb` or user-chosen shell alias) documented for PowerShell, Bash, and Zsh.

## 4. Global, Personal, and Project Knowledge (`#11`, `#30`, `#39`)

- Maintain strict three-tier directory separation under `FIRESYMBIO_HOME`:
  - `personal/` — user-private defaults (never exported automatically).
  - `projects/<id>.json` — project-specific decisions and aliases.
  - `shared/` — opt-in reusable practices/packs reviewed by the human before activation.
- Never write into analyzed project directories unless a future command is explicitly invoked with user confirmation.

## 5. Reusable Technical Vocabularies (`#31`, `#32`, `#33`, `#34`)

- Allow optional, small, static vocabulary/alias files per technology (e.g., `web-pt-en`, `go-cli`) that projects can opt into by name, avoiding a single bloated global dictionary.
- Project-local aliases (`alias <id> ...`) remain lightweight and self-contained.

## 6. Precedence and Conflict Detection (`#10`, `#44`)

- Deterministic precedence order (highest to lowest): explicit CLI flags → project active decisions → personal defaults → shared/technology guidelines.
- Flag contradictory active decisions or overlapping rules (e.g., same reference/tags with opposing directives) as warnings for human resolution — never silently auto-merge or overwrite.

## 7. Reviewed, Optional Community Packages (`#35`, `#56`, `#63`)

- Treat all external/community bundles as **untrusted static data** (versioned JSON/Markdown only; never executable code or hooks).
- Require explicit human opt-in, schema validation, integrity checksum, and compatibility with security sanitization before loading.
