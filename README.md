# FireSymbio

[Português (Brasil)](README.pt-BR.md)

Human creativity. Artificial intelligence. Shared evolution.

FireSymbio is an open-source, offline-first CLI that helps developers preserve project decisions, select only the decisions relevant to a given task, and detect broken or unsafe file references before sharing context with an AI assistant.

## Problem It Solves

Switching between conversations or AI tools often means re-explaining architectural rules or pasting large notes full of outdated or unrelated details. FireSymbio stores decisions locally outside your repository, filters only active relevant rules deterministically, and checks whether referenced paths still exist safely inside the project root.

## Current Experimental Status

FireSymbio is in an **experimental stage** ready for daily local CLI use on Windows and Linux.

- **Primary implementation:** Go (`go.mod`, zero external dependencies, `ADR-0001`).
- **Temporary functional reference:** Node.js prototype (`firesymbio.mjs`), preserved solely for equivalence testing during this stage.
- **Economic accessibility:** FireSymbio should enable effective human–AI collaboration regardless of the user's financial resources — local, offline, no mandatory subscription, manual copy-paste workflow, and configurable context budgets.
- Follow the roadmap through the existing GitHub Milestones and Issues.

## Platform Support

- **Official (natively tested in CI):** Windows (`windows/amd64`) and Linux (`linux/amd64`, including `go test -race`).
- **Experimental (compile-only verification):** Linux ARM64 (`linux/arm64`).
- **Future (deferred native validation):** macOS (`darwin/amd64` and `darwin/arm64` are cross-compiled in CI without claiming native validation yet; tracked in Issue `#72`).

## Local Build, User Install, and Daily Usage

Requires **Go** (tested with Go 1.27; no external packages, admin privileges, or API keys needed):

```bash
git clone https://github.com/DevCoff/FireSymbio.git
cd FireSymbio
go build -o dist/firesymbio ./cmd/firesymbio   # use dist/firesymbio.exe on Windows
```

Optional reversible user-level installation (never overwrites unknown binaries; uninstall preserves `FIRESYMBIO_HOME`):

- **Windows x64 (PowerShell, no admin):**
  ```powershell
  powershell -NoProfile -ExecutionPolicy Bypass -File scripts/install.ps1
  # Uninstall cleanly later:
  powershell -NoProfile -ExecutionPolicy Bypass -File scripts/uninstall.ps1
  ```
- **Linux x64 (`~/.local/bin`, never edits shell profiles silently):**
  ```bash
  sh scripts/install.sh
  # Uninstall cleanly later:
  sh scripts/uninstall.sh
  ```

Run an isolated local workflow (works without Git; inside a registered folder or subdirectory you can omit `<id>`):

```bash
export FIRESYMBIO_HOME=/tmp/firesymbio-demo
mkdir -p /tmp/demo-shop/src
touch /tmp/demo-shop/src/cart.js

firesymbio init shop /tmp/demo-shop
cd /tmp/demo-shop
firesymbio decide "Deduct only confirmed cart items" \
  --why "Preserve later cart additions" \
  --tags "cart,checkout" \
  --ref "src/cart.js"
firesymbio alias cart "basket,carrinho"
firesymbio list --tag cart
firesymbio show DEC-001
firesymbio context "Fix basket confirmation" --max-chars 600
firesymbio context "Audit checkout rules" --ids DEC-001 --compact
firesymbio context "Audit checkout rules" --tag cart --compact
firesymbio check
```

### When context is empty

Use `--lang pt-BR` for guidance in Brazilian Portuguese. In scripts, check `status` and `omittedIds` with `--format json`. Language settings do not change the JSON. Both cases below can return exit code zero.

| Status | What to do |
|---|---|
| `no_match` | No active decisions matched. Try different terms or check tags with `firesymbio list`. If there are no active decisions, use `firesymbio list --all` to inspect the history. |
| `omitted_by_budget` | Decisions matched but none fit. Increase `--max-chars` and repeat the query. |

If only some decisions fit (`partial`), the notice may show just the omitted count.

Help is available globally and per command in English (default) or Brazilian Portuguese:

```bash
./dist/firesymbio --help
./dist/firesymbio context --help --lang pt-BR
```

## Privacy, Security, and Limitations

- **Offline and zero-cost:** No external AI APIs, no cloud sync, no telemetry.
- **Read-only project inspection:** Never modifies analyzed folders, never executes project scripts/hooks, and never reads referenced file contents.
- **Path protection:** Blocks absolute paths, `..` traversal, escaping symlinks/junctions, `.env*`, private keys, and credential filenames.
- **Honest limitations:** Matching is lexical (terms, tags, and optional per-project aliases); `check` verifies file existence, not semantic correctness; text sanitization and injection alerts do **not** guarantee absolute protection against prompt injection — human review remains required.

## Registration and local aliases

For new registrations, `init` recognizes mixed-case guide names such as `Readme.md` and PHP via `composer.json`, a root PHP file or `public/index.php`. It checks metadata only. Existing records and legacy scans are unchanged.

A local alias can be a phrase such as `shopping bag`. The words must occur together in order. Spaces and hyphens separate words. Expansion uses one hop. Re-register phrases saved as a single joined word by older versions. Use `--no-aliases` to disable expansion.

## Resume work in another assistant

In a registered project with a `cart` tag, add an alias and generate a summary for review.

```bash
firesymbio alias cart "basket,carrinho,shopping bag"
firesymbio handoff "Resume checkout" --tag cart --pending "Test an empty cart"
firesymbio handoff "Review the shopping bag" --no-paths
firesymbio handoff "Review the shopping bag" --compact
```

The command writes plain text compatible with Markdown to stdout. Copy the reviewed text or redirect it to a new private file **outside the project**. The CLI never sends the packet, reads chat history or saves pending items. Shell history can retain your arguments.

- Selection works like `context`. Use the task alone for automatic matching, `--ids DEC-001,DEC-004` for explicit order or `--tag cart` for a single tag. Repeat `--pending` to include more open items.
- By default, each included decision has its rationale and any existing relative paths. Only path metadata is checked. Unverified paths are counted without exposing names. Confirm the decision is still valid and remove sensitive text before sharing.
- Use `--no-paths` to retain rationales and omit verified path lines. Reference checks and counts of unverified references remain active. Review free text, where manually entered paths remain visible. If you also pass `--compact`, the compact format takes precedence.
- `--compact` omits rationales and verified paths. It keeps IDs, decision text, pending items and warnings. Prefer the full version when reasoning or evidence matters.
- `--max-chars` defaults to 1500 Unicode code points excluding the final newline. The minimum accepted value is 120. The packet keeps whole decisions in order and reports omissions. If the task, pending items and required notices do not fit, increase the limit. No partial packet is printed on error.

This is a reviewable summary of a registered v2 project. It cannot restore a project or import decisions.

## Documentation and Tests

- [Core Principles](docs/principles.md)
- [ADR-0001: Go Implementation Language](docs/adr/0001-implementation-language-go.md)
- [ADR-0002: MPL-2.0 License](docs/adr/0002-license-mpl-2.0.md)
- [Go Maintainer Starter Guide](docs/go-guide.md)
- [Safe Manual Testing Guide](docs/manual-testing.md)
- [Experiment FS-001: Context Selection and Reduction](docs/experiments/FS-001-context-selection.md)
- [FS-002 context handoff pilot](docs/experiments/FS-002-handoff.md)
- [FS-003 local phrases and compact handoff](docs/experiments/FS-003-compact.md)
- [FS-004 rationales, paths and token usage](docs/experiments/FS-004-fields.md)
- [Independent Evaluation & Evidence Package](docs/evaluation.md)
- [Next-Stages Proposal](docs/roadmap-next-stages.md)
- [Agent & Contributor Rules](AGENTS.md)

Run the test suite locally:

```bash
go vet ./...
go test -v ./...
```

## Contributing

Ideas, bug reports, independent experiment replications, and constructive feedback are welcome via GitHub Issues and Discussions. See [AGENTS.md](AGENTS.md) for permanent coding, commit (`#15`), and size (`#13`) guidelines.

## License

FireSymbio source code is licensed under the **Mozilla Public License 2.0 (`MPL-2.0`)**. See [LICENSE](LICENSE) and [ADR-0002](docs/adr/0002-license-mpl-2.0.md).
