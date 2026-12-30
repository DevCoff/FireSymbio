# FireSymbio

[Português (Brasil)](README.pt-BR.md)

Human creativity. Artificial intelligence. Shared evolution.

FireSymbio is an open-source, offline-first CLI that helps developers preserve project decisions, select only the decisions relevant to a given task, and detect broken or unsafe file references before sharing context with an AI assistant.

## Problem It Solves

Switching between conversations or AI tools often means re-explaining architectural rules or pasting large notes full of outdated or unrelated details. FireSymbio stores decisions locally outside your repository, filters only active relevant rules deterministically, and checks whether referenced paths still exist safely inside the project root.

## Current Experimental Status

FireSymbio is in an **early experimental stage** (no public release or global installer yet).

- **Primary implementation:** Go (`go.mod`, zero external dependencies, `ADR-0001`).
- **Temporary functional reference:** Node.js prototype (`firesymbio.mjs`), preserved solely for equivalence testing during this stage.
- Follow the roadmap through the existing GitHub Milestones and Issues.

## Platform Support

- **Official (natively tested in CI):** Windows (`windows/amd64`) and Linux (`linux/amd64`, including `go test -race`).
- **Experimental (compile-only verification):** Linux ARM64 (`linux/arm64`).
- **Future (deferred native validation):** macOS (`darwin/amd64` and `darwin/arm64` are cross-compiled in CI without claiming native validation yet; tracked in Issue `#72`).

## Local Build and Usage

Requires **Go** (tested with Go 1.27; no external packages or API keys needed):

```bash
git clone https://github.com/DevCoff/FireSymbio.git
cd FireSymbio
go build -o dist/firesymbio ./cmd/firesymbio   # use dist/firesymbio.exe on Windows
```

Run an isolated local workflow (works without Git; `FIRESYMBIO_HOME` keeps storage isolated):

```bash
export FIRESYMBIO_HOME=/tmp/firesymbio-demo
mkdir -p /tmp/demo-shop/src
touch /tmp/demo-shop/src/cart.js

./dist/firesymbio init shop /tmp/demo-shop
./dist/firesymbio decide shop "Deduct only confirmed cart items" \
  --why "Preserve later cart additions" \
  --tags "cart,checkout" \
  --ref "src/cart.js"
./dist/firesymbio alias shop cart "basket,carrinho"
./dist/firesymbio context shop "Fix basket confirmation" --max-chars 600
./dist/firesymbio check shop
```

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

## Documentation and Tests

- [Core Principles](docs/principles.md)
- [ADR-0001: Go Implementation Language](docs/adr/0001-implementation-language-go.md)
- [ADR-0002: MPL-2.0 License](docs/adr/0002-license-mpl-2.0.md)
- [Go Maintainer Starter Guide](docs/go-guide.md)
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
