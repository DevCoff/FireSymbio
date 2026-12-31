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

## Getting started

Save a shopping cart rule and retrieve its rationale for another conversation. Already installed FireSymbio? Skip to [Your first decision](#your-first-decision).

### Install once

Use Go 1.27 and a regular terminal. No administrator privileges or API key are required. Check with `go version`. If you have the source, open the folder containing `go.mod`. To get the source with Git, run:

```sh
git clone https://github.com/DevCoff/FireSymbio.git
cd FireSymbio
```

Choose **only your platform**. The installer builds the program and refuses to overwrite unknown executables.

**Windows x64 (PowerShell)**

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts/install.ps1
```

Open a new PowerShell window to load the updated PATH.

**Linux x64 (Bash)**

```bash
sh scripts/install.sh
export PATH="$HOME/.local/bin:$PATH"
```

The second line applies to this terminal. Repeat it in new terminals if needed. The installer leaves your shell profile untouched.

### Your first decision

Use a dedicated terminal for the example. Verify the installation with `firesymbio --help`. Choose one block below to create a temporary folder and isolate the demo data from your projects. If setup fails, stop here.

**Windows (PowerShell)**

```powershell
$demo = Join-Path $env:TEMP ([guid]::NewGuid().ToString())
$env:FIRESYMBIO_HOME = Join-Path $demo 'store'
New-Item -ItemType Directory -Path "$demo/shop" -ErrorAction Stop | Out-Null
Set-Location -LiteralPath "$demo/shop"
```

**Linux (Bash)**

```bash
demo=$(mktemp -d) && mkdir "$demo/shop" && cd "$demo/shop" && export FIRESYMBIO_HOME="$demo/store"
```

In the same window, register the current folder (`.`), save a rule with its rationale and look it up. After registration, you can omit the `shop` ID inside this folder or a subdirectory.

```sh
firesymbio init shop .
firesymbio decide "Deduct only confirmed cart items" --why "Preserve later additions"
firesymbio context "Fix cart"
```

Look for these two lines in the output:

```text
DEC-001 [ACTIVE] Deduct only confirmed cart items
  Why: Preserve later additions
```

Review the rule and rationale, remove sensitive data and paste the relevant excerpt into your AI chat. Try asking **“How can I fix the cart without losing products added after confirmation?”** FireSymbio sends nothing to the AI.

### After the first search

In the same demo, add a second rule tagged `cart` and link `basket` to that tag. Look for `DEC-002` in the output. Use `list` and `show` to inspect the record and `--ids` or `--tag` to select context explicitly.

```sh
firesymbio decide "Reserve stock for ten minutes" --why "Release abandoned reservations" --tags cart
firesymbio alias cart "basket,carrinho"
firesymbio context "Review basket"
firesymbio list --tag cart
firesymbio show DEC-002
firesymbio context "Review stock" --ids DEC-002 --compact
firesymbio context "Review stock" --tag cart --compact
firesymbio check
```

In a real project, add `--ref` to `decide` with an existing relative path. Use `check` to validate references. **Close the demo terminal before working on your own projects** to stop using the temporary store. The test folder remains in your system's temporary directory.

### When context is empty

Use `--lang pt-BR` for guidance in Brazilian Portuguese. In scripts, check `status` and `omittedIds` with `--format json`. Language settings do not change the JSON. Both cases below can return exit code zero.

| Status | What to do |
|---|---|
| `no_match` | No active decisions matched. Try different terms or check tags with `firesymbio list`. If there are no active decisions, use `firesymbio list --all` to inspect the history. |
| `omitted_by_budget` | Decisions matched but none fit. Increase `--max-chars` and repeat the query. |

If only some decisions fit (`partial`), the notice may show just the omitted count.

See `firesymbio context --help` for all options. For a local build without installation, run `go build -o dist/firesymbio ./cmd/firesymbio` from the source folder (use `dist/firesymbio.exe` on Windows). Call the binary by its absolute path instead of `firesymbio` after changing folders.

### Uninstall only if needed

Run the command for your system from the source folder. Your saved decisions are preserved.

**Windows**

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts/uninstall.ps1
```

**Linux**

```bash
sh scripts/uninstall.sh
```

## Privacy, Security, and Limitations

- **Offline and zero-cost:** No external AI APIs, no cloud sync, no telemetry.
- **Read-only project inspection:** Never modifies analyzed folders, never executes project scripts/hooks, and never reads referenced file contents.
- **Path protection:** Blocks absolute paths, `..` traversal, escaping symlinks/junctions, `.env*`, private keys, and credential filenames.
- **Honest limitations:** Matching is lexical (terms, tags, and optional per-project aliases); `check` verifies file existence, not semantic correctness; text sanitization and injection alerts do **not** guarantee absolute protection against prompt injection — human review remains required.

## Documentation and Tests

- [Core Principles](docs/principles.md)
- [ADR-0001: Go Implementation Language](docs/adr/0001-implementation-language-go.md)
- [ADR-0002: MPL-2.0 License](docs/adr/0002-license-mpl-2.0.md)
- [Go Maintainer Starter Guide](docs/go-guide.md)
- [Safe Manual Testing Guide](docs/manual-testing.md)
- [Experiment FS-001: Context Selection and Reduction](docs/experiments/FS-001-context-selection.md)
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
